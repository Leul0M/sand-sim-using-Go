package render

import (
	"fmt"
	"strings"
	"testing"

	"sand/internal/sim"
)

func testUI() UIState {
	return UIState{Selected: sim.Sand, BrushRadius: 2}
}

func bgEscape(c rgb) string {
	return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", c.r, c.g, c.b)
}

func TestFirstFrameDrawsToolbarAndAllCells(t *testing.T) {
	g := sim.NewGrid(4, 2, 1)
	r := New(110, 3)
	frame := string(r.Frame(g, testUI()))
	for _, want := range []string{
		"\x1b[2J", "\x1b[1;1H", "1∴Sand", "8▽Acid", "brush 5 - +",
		"space pause", "c clear", "q quit",
		"\x1b[2;1H", "\x1b[3;1H", bgEscape(emptyColor),
	} {
		if !strings.Contains(frame, want) {
			t.Fatalf("first frame missing %q:\n%q", want, frame)
		}
	}
	if !strings.HasSuffix(frame, "\x1b[0m") {
		t.Fatalf("frame must end resetting style: %q", frame)
	}
}

func TestUnchangedFrameIsEmpty(t *testing.T) {
	g := sim.NewGrid(4, 2, 1)
	r := New(4, 3)
	if len(r.Frame(g, testUI())) == 0 {
		t.Fatal("expected initial frame")
	}
	if got := r.Frame(g, testUI()); got != nil {
		t.Fatalf("expected nil for unchanged frame, got %q", got)
	}
}

func TestChangedCellRedrawsOnlyThatCell(t *testing.T) {
	g := sim.NewGrid(6, 3, 1)
	r := New(6, 4)
	ui := testUI()
	r.Frame(g, ui)
	g.Set(2, 1, sim.Sand)
	frame := string(r.Frame(g, ui))
	if !strings.Contains(frame, "\x1b[3;3H") {
		t.Fatalf("expected cursor at changed cell (row 3, col 3): %q", frame)
	}
	if !strings.Contains(frame, bgEscape(cellColor(sim.Sand, 2, 1))) {
		t.Fatalf("expected sand color in frame: %q", frame)
	}
	if strings.Contains(frame, "\x1b[1;1H") {
		t.Fatalf("toolbar should not redraw when unchanged: %q", frame)
	}
	if strings.Contains(frame, "\x1b[2;1H") || strings.Contains(frame, "\x1b[4;1H") {
		t.Fatalf("unchanged rows should not redraw: %q", frame)
	}
	if got := r.Frame(g, ui); got != nil {
		t.Fatalf("expected nil on third frame, got %q", got)
	}
}

func TestToolbarChangeRedrawsOnlyToolbar(t *testing.T) {
	g := sim.NewGrid(80, 4, 1)
	r := New(120, 5)
	ui := testUI()
	running := string(r.Frame(g, ui))
	if !strings.Contains(running, "q quit") || !strings.Contains(running, "c clear") {
		t.Fatalf("running toolbar truncated: %q", running)
	}
	ui.Paused = true
	paused := string(r.Frame(g, ui))
	for _, want := range []string{"\x1b[1;1H", "PAUSED", "space resume", "q quit"} {
		if !strings.Contains(paused, want) {
			t.Fatalf("paused toolbar missing %q: %q", want, paused)
		}
	}
	if strings.Contains(paused, "\x1b[2;1H") {
		t.Fatalf("canvas should not redraw for toolbar change: %q", paused)
	}
}

func TestResizeForcesFullRedraw(t *testing.T) {
	g := sim.NewGrid(4, 2, 1)
	r := New(4, 3)
	r.Frame(g, testUI())
	r.Resize(6, 4)
	g.Resize(6, 3)
	frame := string(r.Frame(g, testUI()))
	if !strings.Contains(frame, "\x1b[2J") || !strings.Contains(frame, "\x1b[4;1H") {
		t.Fatalf("expected full redraw at new size: %q", frame)
	}
}

func TestPaletteTextureIsDeterministic(t *testing.T) {
	if cellColor(sim.Empty, 3, 4) != emptyColor {
		t.Fatal("empty cells should use emptyColor")
	}
	elements := []sim.Element{sim.Sand, sim.Water, sim.Wall, sim.Fire, sim.Gas, sim.Gunpowder, sim.Acid}
	for _, e := range elements {
		seen := map[rgb]bool{}
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				c := cellColor(e, x, y)
				seen[c] = true
				if c != cellColor(e, x, y) {
					t.Fatalf("color for %s at (%d,%d) is unstable", e, x, y)
				}
			}
		}
		if len(seen) < 2 {
			t.Fatalf("expected texture variation for %s, got %d colors", e, len(seen))
		}
		if e == sim.Wall && (!seen[wallBase] || !seen[wallMortar]) {
			t.Fatalf("wall should mix brick and mortar colors, got %d colors", len(seen))
		}
	}
}

func TestTooSmallTerminalDrawsNothing(t *testing.T) {
	g := sim.NewGrid(4, 4, 1)
	if got := New(4, 1).Frame(g, testUI()); got != nil {
		t.Fatalf("expected nil with toolbar only, got %q", got)
	}
}
