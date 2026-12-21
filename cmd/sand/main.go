package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"sand/internal/game"
	"sand/internal/render"
	"sand/internal/term"
)

const (
	frameInterval = time.Second / 60
)

func main() {
	t, err := term.Open()
	if err != nil {
		fmt.Fprintln(os.Stderr, "sand:", err)
		os.Exit(1)
	}
	if err := run(t, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "sand:", err)
		os.Exit(1)
	}
}

func run(t term.Terminal, out io.Writer) (err error) {
	defer func() {
		if closeErr := t.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("restore terminal: %w", closeErr)
		}
	}()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)

	w, h, err := t.Size()
	if err != nil {
		return err
	}
	gw, gh := canvasSize(w, h)
	g := game.New(gw, gh, time.Now().UnixNano())
	r := render.New(w, h)

	ticker := time.NewTicker(frameInterval)
	defer ticker.Stop()
	events := t.Events()
	for {
		select {
		case <-signals:
			return nil
		case ev, ok := <-events:
			if !ok {
				if readErr := t.Err(); readErr != nil {
					return fmt.Errorf("read input: %w", readErr)
				}
				return errors.New("terminal input closed unexpectedly")
			}
			if g.HandleEvent(ev) {
				return nil
			}
		case <-ticker.C:
			if err := tick(out, t, r, g); err != nil {
				return err
			}
		}
	}
}

func tick(out io.Writer, t term.Terminal, r *render.Renderer, g *game.Game) error {
	w, h, err := t.Size()
	if err != nil {
		return err
	}
	gw, gh := canvasSize(w, h)
	if gw != g.Grid().W || gh != g.Grid().H {
		g.Resize(gw, gh)
	}
	r.Resize(w, h)
	g.Step()
	cx, cy, show := g.Cursor()
	frame := r.Frame(g.Grid(), render.UIState{
		Selected:    g.Selected(),
		BrushRadius: g.BrushRadius(),
		Paused:      g.Paused(),
		CursorX:     cx,
		CursorY:     cy,
		ShowCursor:  show,
	})
	if len(frame) == 0 {
		return nil
	}
	if _, err := out.Write(frame); err != nil {
		return fmt.Errorf("write frame: %w", err)
	}
	return nil
}

// canvasSize maps terminal cells to canvas cells; row 0 belongs to the toolbar.
func canvasSize(w, h int) (int, int) {
	return max(1, w), max(1, h-1)
}
