package game

import (
	"testing"

	"sand/internal/sim"
	"sand/internal/term"
)

func TestSelectElementsAndBrushLimits(t *testing.T) {
	g := New(20, 10, 1)
	if g.Selected() != sim.Sand || g.BrushRadius() != defaultBrush {
		t.Fatalf("unexpected defaults: %s brush %d", g.Selected(), g.BrushRadius())
	}
	for r, want := range map[rune]sim.Element{
		'2': sim.Water, '3': sim.Wall, '4': sim.Empty, 'e': sim.Empty, 'E': sim.Empty,
		'5': sim.Fire, '6': sim.Gas, '7': sim.Gunpowder, '8': sim.Acid, '1': sim.Sand,
	} {
		g.HandleEvent(keyEvent(r))
		if g.Selected() != want {
			t.Fatalf("key %q: expected %s, got %s", r, want, g.Selected())
		}
	}
	for i := 0; i < 20; i++ {
		g.HandleEvent(keyEvent('+'))
	}
	if g.BrushRadius() != maxBrush {
		t.Fatalf("expected max brush %d, got %d", maxBrush, g.BrushRadius())
	}
	for i := 0; i < 20; i++ {
		g.HandleEvent(keyEvent('-'))
	}
	if g.BrushRadius() != minBrush {
		t.Fatalf("expected min brush %d, got %d", minBrush, g.BrushRadius())
	}
	g.HandleEvent(keyEvent('='))
	if g.BrushRadius() != minBrush+1 {
		t.Fatalf("expected '=' to grow brush to %d, got %d", minBrush+1, g.BrushRadius())
	}
	for _, r := range []rune{'[', ']'} {
		g.HandleEvent(keyEvent(r))
		if g.BrushRadius() != minBrush+1 {
			t.Fatalf("key %q should no longer change brush, got %d", r, g.BrushRadius())
		}
	}
}

func TestPaintSelectedElements(t *testing.T) {
	cases := []struct {
		key rune
		el  sim.Element
	}{
		{'1', sim.Sand}, {'2', sim.Water}, {'3', sim.Wall},
		{'5', sim.Fire}, {'6', sim.Gas}, {'7', sim.Gunpowder}, {'8', sim.Acid},
	}
	for _, c := range cases {
		g := New(6, 4, 1)
		g.brush = 0
		g.HandleEvent(keyEvent(c.key))
		g.HandleEvent(mouseEvent(term.EventMouseDown, term.ButtonLeft, 2, 1))
		if got := g.Grid().At(2, 0); got != c.el {
			t.Fatalf("key %q painted %s, want %s", c.key, got, c.el)
		}
	}
}

func TestCursorTracksHoverAndDrag(t *testing.T) {
	g := New(10, 5, 1)
	if _, _, ok := g.Cursor(); ok {
		t.Fatal("cursor should start hidden")
	}
	g.HandleEvent(mouseEvent(term.EventMouseMove, 0, 3, 2))
	if x, y, ok := g.Cursor(); x != 3 || y != 1 || !ok {
		t.Fatalf("hover cursor = (%d,%d,%v), want (3,1,true)", x, y, ok)
	}
	g.HandleEvent(mouseEvent(term.EventMouseMove, 0, 3, 0))
	if _, _, ok := g.Cursor(); ok {
		t.Fatal("toolbar hover should hide cursor")
	}
	g.HandleEvent(mouseEvent(term.EventMouseMove, 0, 10, 2))
	if _, _, ok := g.Cursor(); ok {
		t.Fatal("out-of-bounds hover should hide cursor")
	}
	g.brush = 0
	g.HandleEvent(mouseEvent(term.EventMouseDown, term.ButtonLeft, 4, 2))
	g.HandleEvent(mouseEvent(term.EventMouseDrag, term.ButtonLeft, 50, 50))
	if x, y, ok := g.Cursor(); x != 9 || y != 4 || !ok {
		t.Fatalf("drag cursor = (%d,%d,%v), want (9,4,true)", x, y, ok)
	}
	if got := g.Grid().At(9, 4); got != sim.Sand {
		t.Fatalf("clamped drag should paint corner, got %s", got)
	}
	g.HandleEvent(mouseEvent(term.EventMouseUp, term.ButtonLeft, 4, 2))
	if x, y, ok := g.Cursor(); x != 4 || y != 1 || !ok {
		t.Fatalf("mouse-up cursor = (%d,%d,%v), want (4,1,true)", x, y, ok)
	}
}

func TestResizeHidesCursorOutsideNewGrid(t *testing.T) {
	g := New(10, 10, 1)
	g.HandleEvent(mouseEvent(term.EventMouseMove, 0, 8, 9))
	if _, _, ok := g.Cursor(); !ok {
		t.Fatal("expected cursor inside canvas")
	}
	g.Resize(5, 5)
	if _, _, ok := g.Cursor(); ok {
		t.Fatal("resize should hide cursor that no longer fits")
	}
}
