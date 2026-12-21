package game

import (
	"sand/internal/sim"
	"sand/internal/term"
)

const (
	minBrush     = 0
	maxBrush     = 8
	defaultBrush = 2
	ctrlC        = 3
)

// Game owns the world plus the interactive tools that edit it.
type Game struct {
	grid          *sim.Grid
	selected      sim.Element
	brush         int
	paused        bool
	dragging      bool
	dragButton    term.Button
	lastX, lastY  int
	cursorX       int
	cursorY       int
	cursorVisible bool
}

// New creates a game with an empty world of w by h canvas cells.
func New(w, h int, seed int64) *Game {
	return &Game{
		grid:     sim.NewGrid(w, h, seed),
		selected: sim.Sand,
		brush:    defaultBrush,
	}
}

func (g *Game) Grid() *sim.Grid       { return g.grid }
func (g *Game) Selected() sim.Element { return g.selected }
func (g *Game) BrushRadius() int      { return g.brush }
func (g *Game) Paused() bool          { return g.paused }

// Cursor reports the brush position in canvas cells and whether it is inside
// the canvas. Row 0 of the terminal is the toolbar.
func (g *Game) Cursor() (x, y int, visible bool) {
	return g.cursorX, g.cursorY, g.cursorVisible
}

// Step advances the simulation unless the game is paused.
func (g *Game) Step() {
	if g.paused {
		return
	}
	g.grid.Step()
}

// Resize keeps the world content attached to the bottom-left corner.
func (g *Game) Resize(w, h int) {
	g.grid.Resize(w, h)
	if g.cursorVisible && (g.cursorX >= g.grid.W || g.cursorY >= g.grid.H) {
		g.cursorVisible = false
	}
}

// HandleEvent applies a key or mouse event and reports whether the app should quit.
func (g *Game) HandleEvent(ev term.Event) bool {
	switch ev.Type {
	case term.EventKey:
		return g.handleKey(ev.Rune)
	case term.EventMouseDown:
		g.trackCursor(ev.X, ev.Y)
		g.handleMouseDown(ev)
	case term.EventMouseDrag:
		g.handleMouseDrag(ev)
	case term.EventMouseMove:
		g.trackCursor(ev.X, ev.Y)
	case term.EventMouseUp:
		g.trackCursor(ev.X, ev.Y)
		if ev.Button == g.dragButton {
			g.dragging = false
		}
	}
	return false
}

func (g *Game) handleKey(r rune) bool {
	switch r {
	case '1':
		g.selected = sim.Sand
	case '2':
		g.selected = sim.Water
	case '3':
		g.selected = sim.Wall
	case '4', 'e', 'E':
		g.selected = sim.Empty
	case '5':
		g.selected = sim.Fire
	case '6':
		g.selected = sim.Gas
	case '7':
		g.selected = sim.Gunpowder
	case '8':
		g.selected = sim.Acid
	case ' ', 'p', 'P':
		g.paused = !g.paused
	case 'c', 'C':
		g.grid.Clear()
	case '-', '_':
		g.brush = max(minBrush, g.brush-1)
	case '+', '=':
		g.brush = min(maxBrush, g.brush+1)
	case 'q', 'Q', ctrlC:
		return true
	}
	return false
}

func (g *Game) trackCursor(x, y int) {
	if x < 0 || x >= g.grid.W || y < 1 || y > g.grid.H {
		g.cursorVisible = false
		return
	}
	g.cursorX, g.cursorY, g.cursorVisible = x, y-1, true
}

func (g *Game) handleMouseDown(ev term.Event) {
	el, ok := g.elementFor(ev.Button)
	if !ok {
		return
	}
	x, y, ok := g.canvasPos(ev.X, ev.Y)
	if !ok {
		return
	}
	g.dragging = true
	g.dragButton = ev.Button
	g.lastX, g.lastY = x, y
	g.paintCircle(x, y, el)
}

func (g *Game) handleMouseDrag(ev term.Event) {
	if !g.dragging || ev.Button != g.dragButton {
		return
	}
	el, ok := g.elementFor(ev.Button)
	if !ok {
		return
	}
	x := clamp(ev.X, 0, g.grid.W-1)
	y := clamp(ev.Y-1, 0, g.grid.H-1)
	g.cursorX, g.cursorY, g.cursorVisible = x, y, true
	g.paintLine(g.lastX, g.lastY, x, y, el)
	g.lastX, g.lastY = x, y
}

func (g *Game) elementFor(b term.Button) (sim.Element, bool) {
	switch b {
	case term.ButtonLeft:
		return g.selected, true
	case term.ButtonRight:
		return sim.Empty, true
	}
	return sim.Empty, false
}

// canvasPos maps a terminal cell to canvas coordinates. Row 0 is the toolbar.
func (g *Game) canvasPos(x, y int) (int, int, bool) {
	if x < 0 || x >= g.grid.W || y < 1 || y > g.grid.H {
		return 0, 0, false
	}
	return x, y - 1, true
}
