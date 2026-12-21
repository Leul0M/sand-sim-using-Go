package sim

const gasSpread = 3

// stepGas rises straight up, then diagonally up, then drifts sideways. Gas
// bubbles up through liquid by swapping with it.
func (g *Grid) stepGas(x, y int) {
	if g.tryMove(x, y, x, y-1, gasPassable) {
		return
	}
	dir := g.randomDir()
	for _, d := range [2]int{dir, -dir} {
		if g.tryMove(x, y, x+d, y-1, gasPassable) {
			return
		}
	}
	for _, d := range [2]int{dir, -dir} {
		if g.flow(x, y, d, isEmpty, gasSpread) {
			return
		}
	}
}

func gasPassable(e Element) bool {
	return e == Empty || e == Water || e == Acid
}
