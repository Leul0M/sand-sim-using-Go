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
	grid       *sim.Grid
	selected   sim.Element
	brush      int
	paused     bool
	dragging   bool
	dragButton term.Button
	lastX      int
	lastY      int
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
}

// HandleEvent applies a key or mouse event and reports whether the app should quit.
func (g *Game) HandleEvent(ev term.Event) bool {
	switch ev.Type {
	case term.EventKey:
		return g.handleKey(ev.Rune)
	case term.EventMouseDown:
		g.handleMouseDown(ev)
	case term.EventMouseDrag:
		g.handleMouseDrag(ev)
	case term.EventMouseUp:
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
	case ' ', 'p', 'P':
		g.paused = !g.paused
	case 'c', 'C':
		g.grid.Clear()
	case '[':
		g.brush = max(minBrush, g.brush-1)
	case ']':
		g.brush = min(maxBrush, g.brush+1)
	case 'q', 'Q', ctrlC:
		return true
	}
	return false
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

func (g *Game) paintLine(x0, y0, x1, y1 int, el sim.Element) {
	dx, dy := abs(x1-x0), -abs(y1-y0)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	for {
		g.paintCircle(x0, y0, el)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

func (g *Game) paintCircle(cx, cy int, el sim.Element) {
	r := g.brush
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if dx*dx+dy*dy > r*r {
				continue
			}
			x, y := cx+dx, cy+dy
			if x < 0 || x >= g.grid.W || y < 0 || y >= g.grid.H {
				continue
			}
			g.grid.Set(x, y, el)
		}
	}
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
