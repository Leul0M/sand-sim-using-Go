package render

import (
	"strings"
	"testing"

	"sand/internal/sim"
)

func TestBrushOutlineRing(t *testing.T) {
	ui := UIState{ShowCursor: true, CursorX: 5, CursorY: 5, BrushRadius: 2}
	ring := 0
	for y := 0; y < 11; y++ {
		for x := 0; x < 11; x++ {
			if brushOutline(ui, x, y) {
				ring++
			}
		}
	}
	if ring != 8 {
		t.Fatalf("radius 2 outline should have 8 cells, got %d", ring)
	}
	if brushOutline(ui, 5, 5) {
		t.Fatal("brush center should not be outlined")
	}
	ui.BrushRadius = 0
	if !brushOutline(ui, 5, 5) || brushOutline(ui, 6, 5) {
		t.Fatal("radius 0 outline should be only the cursor cell")
	}
	ui.ShowCursor = false
	if brushOutline(ui, 5, 5) {
		t.Fatal("hidden cursor should not draw an outline")
	}
}

func TestBrushOutlineTintsElement(t *testing.T) {
	ui := UIState{ShowCursor: true, CursorX: 2, CursorY: 2, BrushRadius: 0}
	base := cellColor(sim.Wall, 2, 2)
	got := displayColor(sim.Wall, 2, 2, ui)
	if got != outlineColor(base) || got == base {
		t.Fatalf("overlay = %v, want tinted wall %v (not raw %v)", got, outlineColor(base), base)
	}
}

func TestBrushOutlineRedrawsOnHover(t *testing.T) {
	g := sim.NewGrid(10, 6, 1)
	r := New(10, 7)
	ui := testUI()
	ui.ShowCursor = true
	ui.CursorX, ui.CursorY = 5, 3
	outline := bgEscape(outlineColor(emptyColor))
	first := string(r.Frame(g, ui))
	if !strings.Contains(first, outline) {
		t.Fatalf("expected outline color on first frame: %q", first)
	}
	if got := r.Frame(g, ui); got != nil {
		t.Fatalf("expected nil for unchanged cursor frame, got %q", got)
	}
	ui.CursorX = 6
	moved := string(r.Frame(g, ui))
	if !strings.Contains(moved, outline) || !strings.Contains(moved, bgEscape(emptyColor)) {
		t.Fatalf("moving cursor should repaint old and new outline cells: %q", moved)
	}
	if !strings.Contains(moved, "\x1b[5;4H") {
		t.Fatalf("old outline cell (canvas 3,3) should be repainted: %q", moved)
	}
	if strings.Contains(moved, "\x1b[1;1H") {
		t.Fatalf("toolbar should not redraw when only cursor moves: %q", moved)
	}
	ui.ShowCursor = false
	hidden := string(r.Frame(g, ui))
	if strings.Contains(hidden, outline) {
		t.Fatalf("hidden cursor should clear outline: %q", hidden)
	}
	if got := r.Frame(g, ui); got != nil {
		t.Fatalf("expected nil after hiding cursor, got %q", got)
	}
}
