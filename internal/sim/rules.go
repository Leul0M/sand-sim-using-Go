package sim

const waterSpread = 4

func (g *Grid) stepSand(x, y int) {
	if g.tryMove(x, y, x, y+1, sandPassable) {
		return
	}
	dir := g.randomDir()
	for _, d := range [2]int{dir, -dir} {
		if g.tryMove(x, y, x+d, y+1, sandPassable) {
			return
		}
	}
}

func (g *Grid) stepWater(x, y int) {
	if g.tryMove(x, y, x, y+1, isEmpty) {
		return
	}
	dir := g.randomDir()
	for _, d := range [2]int{dir, -dir} {
		if g.tryMove(x, y, x+d, y+1, isEmpty) {
			return
		}
	}
	for _, d := range [2]int{dir, -dir} {
		if g.flow(x, y, d) {
			return
		}
	}
}

// flow slides water sideways through empty cells up to waterSpread cells,
// stopping at the first obstruction.
func (g *Grid) flow(x, y, dir int) bool {
	dest := x
	for step := 0; step < waterSpread; step++ {
		nx := dest + dir
		if nx < 0 || nx >= g.W {
			break
		}
		ni := y*g.W + nx
		if g.cells[ni] != Empty || g.moved[ni] {
			break
		}
		dest = nx
	}
	if dest == x {
		return false
	}
	si := y*g.W + x
	di := y*g.W + dest
	g.cells[di] = Water
	g.cells[si] = Empty
	g.moved[si] = true
	g.moved[di] = true
	return true
}

func (g *Grid) randomDir() int {
	if g.rng.Intn(2) == 0 {
		return -1
	}
	return 1
}
