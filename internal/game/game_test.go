package game

import (
	"testing"

	"sand/internal/sim"
	"sand/internal/term"
)

func keyEvent(r rune) term.Event {
	return term.Event{Type: term.EventKey, Rune: r}
}

func mouseEvent(t term.EventType, b term.Button, x, y int) term.Event {
	return term.Event{Type: t, Button: b, X: x, Y: y}
}

func TestSelectElementsAndBrushLimits(t *testing.T) {
	g := New(20, 10, 1)
	if g.Selected() != sim.Sand || g.BrushRadius() != defaultBrush {
		t.Fatalf("unexpected defaults: %s brush %d", g.Selected(), g.BrushRadius())
	}
	for r, want := range map[rune]sim.Element{'2': sim.Water, '3': sim.Wall, '4': sim.Empty, 'e': sim.Empty, '1': sim.Sand} {
		g.HandleEvent(keyEvent(r))
		if g.Selected() != want {
			t.Fatalf("key %q: expected %s, got %s", r, want, g.Selected())
		}
	}
	for i := 0; i < 20; i++ {
		g.HandleEvent(keyEvent(']'))
	}
	if g.BrushRadius() != maxBrush {
		t.Fatalf("expected max brush %d, got %d", maxBrush, g.BrushRadius())
	}
	for i := 0; i < 20; i++ {
		g.HandleEvent(keyEvent('['))
	}
	if g.BrushRadius() != minBrush {
		t.Fatalf("expected min brush %d, got %d", minBrush, g.BrushRadius())
	}
}

func TestPauseStopsSimulation(t *testing.T) {
	g := New(5, 6, 1)
	g.brush = 0
	g.HandleEvent(mouseEvent(term.EventMouseDown, term.ButtonLeft, 2, 1))
	g.HandleEvent(keyEvent(' '))
	if !g.Paused() {
		t.Fatal("expected paused after space")
	}
	for i := 0; i < 5; i++ {
		g.Step()
	}
	if g.Grid().At(2, 0) != sim.Sand {
		t.Fatalf("paused sim moved sand: %s", g.Grid().At(2, 0))
	}
	g.HandleEvent(keyEvent('p'))
	g.Step()
	if got := g.Grid().At(2, 1); got != sim.Sand {
		t.Fatalf("expected sand at (2,1) after unpause, got %s", got)
	}
}

func TestClearEmptiesGrid(t *testing.T) {
	g := New(6, 6, 1)
	g.HandleEvent(mouseEvent(term.EventMouseDown, term.ButtonLeft, 2, 2))
	g.HandleEvent(keyEvent('c'))
	if got := g.Grid().Count(sim.Sand); got != 0 {
		t.Fatalf("expected empty grid, found %d sand", got)
	}
}

func TestQuitKeys(t *testing.T) {
	g := New(4, 4, 1)
	for _, r := range []rune{'q', 'Q', 3} {
		if !g.HandleEvent(keyEvent(r)) {
			t.Fatalf("expected quit for %q", r)
		}
	}
	for _, r := range []rune{'x', '1'} {
		if g.HandleEvent(keyEvent(r)) {
			t.Fatalf("did not expect quit for %q", r)
		}
	}
}

func TestPaintCircle(t *testing.T) {
	g := New(9, 9, 1)
	g.brush = 1
	g.paintCircle(4, 4, sim.Sand)
	if got := g.Grid().Count(sim.Sand); got != 5 {
		t.Fatalf("radius 1 should paint 5 cells, got %d", got)
	}
	if g.Grid().At(3, 3) != sim.Empty {
		t.Fatal("circle corner should stay empty")
	}
	g2 := New(9, 9, 1)
	g2.brush = 0
	g2.paintCircle(4, 4, sim.Water)
	if got := g2.Grid().Count(sim.Water); got != 1 {
		t.Fatalf("radius 0 should paint 1 cell, got %d", got)
	}
}

func TestPaintClampsAtEdges(t *testing.T) {
	g := New(5, 5, 1)
	g.brush = 2
	g.paintCircle(0, 0, sim.Wall)
	want := 0
	for y := 0; y < 5; y++ {
		for x := 0; x < 5; x++ {
			if x*x+y*y <= 4 {
				want++
			}
		}
	}
	if got := g.Grid().Count(sim.Wall); got != want {
		t.Fatalf("expected %d in-bounds cells painted, got %d", want, got)
	}
}

func TestMouseDownOnToolbarIgnored(t *testing.T) {
	g := New(10, 5, 1)
	g.HandleEvent(mouseEvent(term.EventMouseDown, term.ButtonLeft, 3, 0))
	if got := g.Grid().Count(sim.Sand); got != 0 {
		t.Fatalf("toolbar click painted %d cells", got)
	}
}

func TestMouseDownPaintsCanvasCell(t *testing.T) {
	g := New(10, 5, 1)
	g.brush = 0
	g.HandleEvent(mouseEvent(term.EventMouseDown, term.ButtonLeft, 2, 1))
	if got := g.Grid().At(2, 0); got != sim.Sand {
		t.Fatalf("expected sand at (2,0), got %s", got)
	}
	if got := g.Grid().Count(sim.Sand); got != 1 {
		t.Fatalf("expected single painted cell, got %d", got)
	}
}

func TestMouseDragInterpolatesLine(t *testing.T) {
	g := New(12, 8, 1)
	g.brush = 0
	g.HandleEvent(mouseEvent(term.EventMouseDown, term.ButtonLeft, 2, 2))
	g.HandleEvent(mouseEvent(term.EventMouseDrag, term.ButtonLeft, 8, 4))
	for x := 2; x <= 8; x++ {
		found := false
		for y := 0; y < 8; y++ {
			if g.Grid().At(x, y) == sim.Sand {
				found = true
			}
		}
		if !found {
			t.Fatalf("drag line missing column %d", x)
		}
	}
	g.HandleEvent(mouseEvent(term.EventMouseUp, term.ButtonLeft, 8, 4))
	g.HandleEvent(mouseEvent(term.EventMouseDrag, term.ButtonLeft, 10, 4))
	if g.Grid().At(9, 3) != sim.Empty {
		t.Fatal("drag after mouse up should be ignored")
	}
}

func TestRightButtonErases(t *testing.T) {
	g := New(8, 8, 1)
	g.brush = 0
	g.HandleEvent(mouseEvent(term.EventMouseDown, term.ButtonLeft, 4, 4))
	g.HandleEvent(mouseEvent(term.EventMouseUp, term.ButtonLeft, 4, 4))
	if g.Grid().At(4, 3) != sim.Sand {
		t.Fatalf("expected sand at (4,3), got %s", g.Grid().At(4, 3))
	}
	g.HandleEvent(mouseEvent(term.EventMouseDown, term.ButtonRight, 4, 4))
	if g.Grid().At(4, 3) != sim.Empty {
		t.Fatal("right button should erase")
	}
}

func TestResizeKeepsBottomLeft(t *testing.T) {
	g := New(4, 4, 1)
	g.Grid().Set(0, 0, sim.Sand)
	g.Resize(6, 6)
	if got := g.Grid().At(0, 2); got != sim.Sand {
		t.Fatalf("expected sand at (0,2), got %s", got)
	}
}
