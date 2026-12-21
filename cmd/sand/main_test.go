package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"sand/internal/game"
	"sand/internal/render"
	"sand/internal/term"
)

type fakeTerminal struct {
	w, h     int
	sizeErr  error
	events   chan term.Event
	err      error
	closeErr error
	closed   bool
}

func (f *fakeTerminal) Size() (int, int, error)   { return f.w, f.h, f.sizeErr }
func (f *fakeTerminal) Events() <-chan term.Event { return f.events }
func (f *fakeTerminal) Err() error                { return f.err }
func (f *fakeTerminal) Close() error {
	f.closed = true
	return f.closeErr
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestCanvasSize(t *testing.T) {
	cases := []struct{ w, h, wantW, wantH int }{
		{80, 24, 80, 23},
		{0, 0, 1, 1},
		{80, 1, 80, 1},
	}
	for _, c := range cases {
		w, h := canvasSize(c.w, c.h)
		if w != c.wantW || h != c.wantH {
			t.Fatalf("canvasSize(%d,%d) = %d,%d; want %d,%d", c.w, c.h, w, h, c.wantW, c.wantH)
		}
	}
}

func TestTickResizesAndDrawsOnce(t *testing.T) {
	ft := &fakeTerminal{w: 20, h: 8}
	g := game.New(1, 1, 1)
	r := render.New(1, 1)
	var buf bytes.Buffer
	if err := tick(&buf, ft, r, g); err != nil {
		t.Fatalf("tick: %v", err)
	}
	if g.Grid().W != 20 || g.Grid().H != 7 {
		t.Fatalf("expected 20x7 grid, got %dx%d", g.Grid().W, g.Grid().H)
	}
	if buf.Len() == 0 {
		t.Fatal("expected first frame to be drawn")
	}
	buf.Reset()
	if err := tick(&buf, ft, r, g); err != nil {
		t.Fatalf("second tick: %v", err)
	}
	if buf.Len() != 0 {
		t.Fatalf("expected idle frame to write nothing, got %q", buf.String())
	}
}

func TestTickDrawsBrushCursorOnHover(t *testing.T) {
	ft := &fakeTerminal{w: 20, h: 8}
	g := game.New(1, 1, 1)
	r := render.New(1, 1)
	var buf bytes.Buffer
	if err := tick(&buf, ft, r, g); err != nil {
		t.Fatalf("first tick: %v", err)
	}
	buf.Reset()
	g.HandleEvent(term.Event{Type: term.EventMouseMove, X: 5, Y: 3})
	if err := tick(&buf, ft, r, g); err != nil {
		t.Fatalf("hover tick: %v", err)
	}
	if !strings.Contains(buf.String(), "\x1b[48;2;157;159;162m") {
		t.Fatalf("expected tinted brush outline on hover, got %q", buf.String())
	}
	buf.Reset()
	if err := tick(&buf, ft, r, g); err != nil {
		t.Fatalf("idle tick: %v", err)
	}
	if buf.Len() != 0 {
		t.Fatalf("expected no writes after hover settles, got %q", buf.String())
	}
}

func TestTickReportsSizeError(t *testing.T) {
	ft := &fakeTerminal{sizeErr: errors.New("no tty")}
	g := game.New(4, 4, 1)
	r := render.New(4, 4)
	if err := tick(&bytes.Buffer{}, ft, r, g); err == nil || !strings.Contains(err.Error(), "no tty") {
		t.Fatalf("expected size error, got %v", err)
	}
}

func TestTickReportsWriteError(t *testing.T) {
	ft := &fakeTerminal{w: 20, h: 8}
	g := game.New(1, 1, 1)
	r := render.New(1, 1)
	err := tick(failingWriter{}, ft, r, g)
	if err == nil || !strings.Contains(err.Error(), "disk full") {
		t.Fatalf("expected write error, got %v", err)
	}
}

func TestRunQuitsOnQ(t *testing.T) {
	ft := &fakeTerminal{w: 20, h: 8, events: make(chan term.Event, 1)}
	ft.events <- term.Event{Type: term.EventKey, Rune: 'q'}
	if err := run(ft, &bytes.Buffer{}); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !ft.closed {
		t.Fatal("expected terminal to be closed")
	}
}

func TestRunReportsReadError(t *testing.T) {
	ft := &fakeTerminal{w: 20, h: 8, events: make(chan term.Event), err: errors.New("boom")}
	close(ft.events)
	err := run(ft, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("expected read error, got %v", err)
	}
	if !ft.closed {
		t.Fatal("expected terminal to be closed")
	}
}

func TestRunReportsUnexpectedClose(t *testing.T) {
	ft := &fakeTerminal{w: 20, h: 8, events: make(chan term.Event)}
	close(ft.events)
	if err := run(ft, &bytes.Buffer{}); err == nil {
		t.Fatal("expected error for closed input")
	}
}

func TestRunReportsCloseError(t *testing.T) {
	ft := &fakeTerminal{w: 20, h: 8, events: make(chan term.Event, 1), closeErr: errors.New("restore failed")}
	ft.events <- term.Event{Type: term.EventKey, Rune: 'q'}
	err := run(ft, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "restore failed") {
		t.Fatalf("expected close error, got %v", err)
	}
}
