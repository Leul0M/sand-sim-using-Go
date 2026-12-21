package sim

const (
	fireLifeMin    = 16
	fireLifeRange  = 20
	fireRiseChance = 2
)

// stepFire burns for a random lifetime, spreads to adjacent gas and gunpowder,
// goes out when it touches water, and drifts upward most frames.
func (g *Grid) stepFire(x, y int) {
	if g.touchesWater(x, y) {
		g.setCell(x, y, Empty)
		return
	}
	g.igniteNeighbors(x, y)
	i := y*g.W + x
	if g.life[i] == 0 {
		g.setCell(x, y, Empty)
		return
	}
	g.life[i]--
	if g.life[i] == 0 {
		g.setCell(x, y, Empty)
		return
	}
	if g.rng.Intn(fireRiseChance) != 0 {
		return
	}
	if g.tryMove(x, y, x, y-1, isEmpty) {
		return
	}
	dir := g.randomDir()
	for _, d := range [2]int{dir, -dir} {
		if g.tryMove(x, y, x+d, y-1, isEmpty) {
			return
		}
	}
}

func (g *Grid) touchesWater(x, y int) bool {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			nx, ny := x+dx, y+dy
			if g.inBounds(nx, ny) && g.At(nx, ny) == Water {
				return true
			}
		}
	}
	return false
}

func (g *Grid) igniteNeighbors(x, y int) {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			nx, ny := x+dx, y+dy
			if !g.inBounds(nx, ny) {
				continue
			}
			switch g.At(nx, ny) {
			case Gas, Gunpowder:
				g.setCell(nx, ny, Fire)
				g.moved[ny*g.W+nx] = true
			}
		}
	}
}

func (g *Grid) inBounds(x, y int) bool {
	return x >= 0 && x < g.W && y >= 0 && y < g.H
}
