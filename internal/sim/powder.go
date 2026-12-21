package sim

// stepPowder handles sand and gunpowder: fall straight down, then try the
// diagonals in random order, sinking through anything that is not solid powder.
func (g *Grid) stepPowder(x, y int) {
	if g.tryMove(x, y, x, y+1, powderPassable) {
		return
	}
	dir := g.randomDir()
	for _, d := range [2]int{dir, -dir} {
		if g.tryMove(x, y, x+d, y+1, powderPassable) {
			return
		}
	}
}

func powderPassable(e Element) bool {
	switch e {
	case Empty, Water, Fire, Gas, Acid:
		return true
	}
	return false
}
