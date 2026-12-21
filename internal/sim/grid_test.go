package sim

import (
	"math/rand"
	"testing"
)

func gridWithFloor(w, h int) *Grid {
	g := NewGrid(w, h, 1)
	for x := 0; x < w; x++ {
		g.Set(x, h-1, Wall)
	}
	return g
}

func TestSandFallsOneCellPerStep(t *testing.T) {
	g := NewGrid(3, 5, 1)
	g.Set(1, 0, Sand)
	g.Step()
	if got := g.At(1, 1); got != Sand {
		t.Fatalf("expected sand at (1,1), got %s", got)
	}
	if got := g.At(1, 0); got != Empty {
		t.Fatalf("expected empty at (1,0), got %s", got)
	}
}

func TestSandRestsOnFloor(t *testing.T) {
	g := gridWithFloor(3, 3)
	g.Set(1, 1, Sand)
	for i := 0; i < 5; i++ {
		g.Step()
	}
	if got := g.At(1, 1); got != Sand {
		t.Fatalf("expected sand resting at (1,1), got %s", got)
	}
}

func TestSandSlidesDiagonallyOffPile(t *testing.T) {
	g := gridWithFloor(5, 6)
	g.Set(2, 4, Sand)
	g.Set(2, 3, Sand)
	g.Step()
	if g.At(2, 3) != Empty {
		t.Fatalf("expected top grain to leave (2,3)")
	}
	if g.At(1, 4)+g.At(3, 4) != Sand {
		t.Fatalf("expected one grain at a diagonal, got %s and %s", g.At(1, 4), g.At(3, 4))
	}
}

func TestSandCannotPassWall(t *testing.T) {
	g := NewGrid(3, 3, 1)
	for x := 0; x < 3; x++ {
		g.Set(x, 1, Wall)
	}
	g.Set(1, 0, Sand)
	g.Step()
	if got := g.At(1, 0); got != Sand {
		t.Fatalf("expected sand blocked by wall, got %s", got)
	}
}

func TestSandSinksThroughWater(t *testing.T) {
	g := NewGrid(1, 4, 1)
	g.Set(0, 3, Wall)
	g.Set(0, 1, Sand)
	g.Set(0, 2, Water)
	g.Step()
	if got := g.At(0, 2); got != Sand {
		t.Fatalf("expected sand to sink to (0,2), got %s", got)
	}
	if got := g.At(0, 1); got != Water {
		t.Fatalf("expected water displaced to (0,1), got %s", got)
	}
}

func TestWaterFalls(t *testing.T) {
	g := NewGrid(3, 5, 1)
	g.Set(1, 0, Water)
	g.Step()
	if got := g.At(1, 1); got != Water {
		t.Fatalf("expected water at (1,1), got %s", got)
	}
}

func TestWaterSpreadsAlongFloor(t *testing.T) {
	g := gridWithFloor(21, 10)
	for x := 7; x <= 13; x++ {
		g.Set(x, 8, Water)
	}
	for i := 0; i < 40; i++ {
		g.Step()
	}
	if got := g.Count(Water); got != 7 {
		t.Fatalf("expected 7 water cells, got %d", got)
	}
	minX, maxX := 21, -1
	for x := 0; x < 21; x++ {
		if g.At(x, 8) == Water || g.At(x, 7) == Water {
			minX = min(minX, x)
			maxX = max(maxX, x)
		}
	}
	if minX > 7 || maxX < 13 {
		t.Fatalf("expected water to spread past x=7..13, got %d..%d", minX, maxX)
	}
}

func TestWallNeverMoves(t *testing.T) {
	g := NewGrid(4, 4, 1)
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			g.Set(x, y, Wall)
		}
	}
	g.Step()
	if got := g.Count(Wall); got != 16 {
		t.Fatalf("expected 16 wall cells, got %d", got)
	}
}

func TestConservationOfParticles(t *testing.T) {
	g := NewGrid(40, 30, 42)
	r := rand.New(rand.NewSource(42))
	for y := 0; y < 30; y++ {
		for x := 0; x < 40; x++ {
			g.Set(x, y, Element(r.Intn(4)))
		}
	}
	before := map[Element]int{
		Sand:  g.Count(Sand),
		Water: g.Count(Water),
		Wall:  g.Count(Wall),
	}
	for i := 0; i < 100; i++ {
		g.Step()
	}
	for e, want := range before {
		if got := g.Count(e); got != want {
			t.Fatalf("%s count changed: want %d, got %d", e, want, got)
		}
	}
}

func TestSameSeedSameEvolution(t *testing.T) {
	a := NewGrid(30, 20, 7)
	b := NewGrid(30, 20, 7)
	r := rand.New(rand.NewSource(7))
	for y := 0; y < 20; y++ {
		for x := 0; x < 30; x++ {
			e := Element(r.Intn(8))
			a.Set(x, y, e)
			b.Set(x, y, e)
		}
	}
	for i := 0; i < 50; i++ {
		a.Step()
		b.Step()
	}
	for y := 0; y < 20; y++ {
		for x := 0; x < 30; x++ {
			if a.At(x, y) != b.At(x, y) {
				t.Fatalf("grids diverged at (%d,%d): %s vs %s", x, y, a.At(x, y), b.At(x, y))
			}
		}
	}
}

func TestResizeKeepsContentBottomLeft(t *testing.T) {
	g := NewGrid(3, 3, 1)
	g.Set(0, 0, Sand)
	g.Set(2, 2, Water)
	g.Resize(5, 5)
	if g.W != 5 || g.H != 5 {
		t.Fatalf("expected 5x5 grid, got %dx%d", g.W, g.H)
	}
	if got := g.At(0, 2); got != Sand {
		t.Fatalf("expected sand at (0,2), got %s", got)
	}
	if got := g.At(2, 4); got != Water {
		t.Fatalf("expected water at (2,4), got %s", got)
	}
}

func TestResizeDownKeepsFloor(t *testing.T) {
	g := NewGrid(4, 4, 1)
	g.Set(1, 3, Sand)
	g.Resize(4, 2)
	if got := g.At(1, 1); got != Sand {
		t.Fatalf("expected sand on new floor at (1,1), got %s", got)
	}
}
