package sim

import "math/rand"

// Grid holds the cell world. Coordinates are zero-based with y growing downward.
type Grid struct {
	W, H  int
	cells []Element
	life  []uint8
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
		life:  make([]uint8, w*h),
		moved: make([]bool, w*h),
		rng:   rand.New(rand.NewSource(seed)),
	}
}

// At returns the element at x, y. Callers must pass in-bounds coordinates.
func (g *Grid) At(x, y int) Element {
	return g.cells[y*g.W+x]
}

// Set writes an element at x, y and resets its per-cell life. Callers must
// pass in-bounds coordinates.
func (g *Grid) Set(x, y int, e Element) {
	g.setCell(x, y, e)
}

// Clear empties every cell.
func (g *Grid) Clear() {
	clear(g.cells)
	clear(g.life)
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
	nextLife := make([]uint8, w*h)
	cols := min(w, g.W)
	rows := min(h, g.H)
	for y := 0; y < rows; y++ {
		src := (g.H - rows + y) * g.W
		dst := (h - rows + y) * w
		copy(next[dst:dst+cols], g.cells[src:src+cols])
		copy(nextLife[dst:dst+cols], g.life[src:src+cols])
	}
	g.W, g.H = w, h
	g.cells = next
	g.life = nextLife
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
	case Sand, Gunpowder:
		g.stepPowder(x, y)
	case Water:
		g.stepLiquid(x, y)
	case Acid:
		g.corrode(x, y)
		if g.At(x, y) == Acid {
			g.stepLiquid(x, y)
		}
	case Fire:
		g.stepFire(x, y)
	case Gas:
		g.stepGas(x, y)
	}
}

func (g *Grid) setCell(x, y int, e Element) {
	i := y*g.W + x
	g.cells[i] = e
	g.life[i] = g.initialLife(e)
}

func (g *Grid) initialLife(e Element) uint8 {
	switch e {
	case Fire:
		return uint8(fireLifeMin + g.rng.Intn(fireLifeRange))
	case Acid:
		return acidPotency
	}
	return 0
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
	src, dst := g.cells[si], g.cells[di]
	srcLife, dstLife := g.life[si], g.life[di]
	g.cells[di], g.cells[si] = src, dst
	g.life[di], g.life[si] = carriedLife(src, srcLife), carriedLife(dst, dstLife)
	g.moved[si] = true
	g.moved[di] = true
	return true
}

// flow slides a liquid or gas sideways through passable cells up to spread
// cells, stopping at the first obstruction, and carries its life along.
func (g *Grid) flow(x, y, dir int, passable func(Element) bool, spread int) bool {
	dest := x
	for step := 0; step < spread; step++ {
		nx := dest + dir
		if nx < 0 || nx >= g.W {
			break
		}
		ni := y*g.W + nx
		if !passable(g.cells[ni]) || g.moved[ni] {
			break
		}
		dest = nx
	}
	if dest == x {
		return false
	}
	si := y*g.W + x
	di := y*g.W + dest
	src := g.cells[si]
	g.cells[di] = src
	g.life[di] = carriedLife(src, g.life[si])
	g.cells[si] = Empty
	g.life[si] = 0
	g.moved[si] = true
	g.moved[di] = true
	return true
}

// carriedLife keeps per-element state attached to fire and acid when cells move;
// sand, water, gas, and walls never carry a life counter.
func carriedLife(e Element, life uint8) uint8 {
	if e == Fire || e == Acid {
		return life
	}
	return 0
}

func isEmpty(e Element) bool {
	return e == Empty
}

func (g *Grid) randomDir() int {
	if g.rng.Intn(2) == 0 {
		return -1
	}
	return 1
}
