package sim

import "math/rand"

// Grid holds the cell world. Coordinates are zero-based with y growing downward.
type Grid struct {
	W, H  int
	cells []Element
	moved []bool
	rng   *rand.Rand
	frame uint64
}

// NewGrid returns an empty grid. The seed makes simulation runs reproducible.
func NewGrid(w, h int, seed int64) *Grid {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	return &Grid{
		W:     w,
		H:     h,
		cells: make([]Element, w*h),
		moved: make([]bool, w*h),
		rng:   rand.New(rand.NewSource(seed)),
	}
}

// At returns the element at x, y. Callers must pass in-bounds coordinates.
func (g *Grid) At(x, y int) Element {
	return g.cells[y*g.W+x]
}

// Set writes an element at x, y. Callers must pass in-bounds coordinates.
func (g *Grid) Set(x, y int, e Element) {
	g.cells[y*g.W+x] = e
}

// Clear empties every cell.
func (g *Grid) Clear() {
	clear(g.cells)
}

// Count reports how many cells hold the given element.
func (g *Grid) Count(e Element) int {
	n := 0
	for _, c := range g.cells {
		if c == e {
			n++
		}
	}
	return n
}

// Resize changes the grid size, anchoring existing content to the bottom-left
// so the floor stays put when the terminal grows or shrinks.
func (g *Grid) Resize(w, h int) {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	next := make([]Element, w*h)
	cols := min(w, g.W)
	rows := min(h, g.H)
	for y := 0; y < rows; y++ {
		src := (g.H - rows + y) * g.W
		dst := (h - rows + y) * w
		copy(next[dst:dst+cols], g.cells[src:src+cols])
	}
	g.W, g.H = w, h
	g.cells = next
	g.moved = make([]bool, w*h)
}

// Step advances the simulation by one frame.
func (g *Grid) Step() {
	g.frame++
	clear(g.moved)
	for y := g.H - 1; y >= 0; y-- {
		if g.frame%2 == 0 {
			for x := 0; x < g.W; x++ {
				g.update(x, y)
			}
			continue
		}
		for x := g.W - 1; x >= 0; x-- {
			g.update(x, y)
		}
	}
}

func (g *Grid) update(x, y int) {
	if g.moved[y*g.W+x] {
		return
	}
	switch g.At(x, y) {
	case Sand:
		g.stepSand(x, y)
	case Water:
		g.stepWater(x, y)
	}
}

// tryMove swaps the source with a passable destination and marks both cells so
// a single particle cannot be advanced twice in one frame.
func (g *Grid) tryMove(x, y, nx, ny int, passable func(Element) bool) bool {
	if nx < 0 || nx >= g.W || ny < 0 || ny >= g.H {
		return false
	}
	si := y*g.W + x
	di := ny*g.W + nx
	if g.moved[di] || !passable(g.cells[di]) {
		return false
	}
	g.cells[di], g.cells[si] = g.cells[si], g.cells[di]
	g.moved[si] = true
	g.moved[di] = true
	return true
}

func isEmpty(e Element) bool {
	return e == Empty
}

func sandPassable(e Element) bool {
	return e == Empty || e == Water
}
