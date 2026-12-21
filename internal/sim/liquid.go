package sim

const (
	waterSpread = 4
	acidPotency = 24

	dissolveSandChance      = 12
	dissolveGunpowderChance = 10
	dissolveWallChance      = 60
)

// stepLiquid handles water and acid: fall straight down, try the diagonals in
// random order, then slide sideways along the current row.
func (g *Grid) stepLiquid(x, y int) {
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
		if g.flow(x, y, d, isEmpty, waterSpread) {
			return
		}
	}
}

// corrode lets acid eat one adjacent sand, gunpowder, or wall cell per frame
// with element-specific odds, spending one point of potency per dissolve.
func (g *Grid) corrode(x, y int) {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			nx, ny := x+dx, y+dy
			if nx < 0 || nx >= g.W || ny < 0 || ny >= g.H {
				continue
			}
			chance := dissolveChance(g.At(nx, ny))
			if chance == 0 || g.rng.Intn(chance) != 0 {
				continue
			}
			g.setCell(nx, ny, Empty)
			g.weakenAcid(x, y)
			return
		}
	}
}

func dissolveChance(e Element) int {
	switch e {
	case Sand:
		return dissolveSandChance
	case Gunpowder:
		return dissolveGunpowderChance
	case Wall:
		return dissolveWallChance
	}
	return 0
}

func (g *Grid) weakenAcid(x, y int) {
	i := y*g.W + x
	if g.life[i] > 0 {
		g.life[i]--
	}
	if g.life[i] == 0 {
		g.setCell(x, y, Empty)
	}
}
