package render

import "sand/internal/sim"

type rgb struct{ r, g, b uint8 }

var (
	emptyColor      = rgb{11, 15, 23}
	sandShades      = [...]rgb{{224, 178, 90}, {214, 160, 68}, {234, 196, 122}, {201, 143, 58}}
	waterShades     = [...]rgb{{42, 120, 208}, {52, 134, 223}, {31, 102, 184}}
	fireShades      = [...]rgb{{255, 196, 61}, {253, 137, 37}, {239, 78, 28}, {217, 54, 32}}
	gasShades       = [...]rgb{{125, 211, 252}, {186, 230, 253}, {103, 232, 249}, {165, 243, 252}}
	gunpowderShades = [...]rgb{{88, 80, 108}, {110, 98, 136}, {70, 64, 88}, {142, 124, 168}}
	acidShades      = [...]rgb{{132, 204, 22}, {163, 230, 53}, {101, 163, 13}, {190, 242, 100}}
	wallBase        = rgb{107, 114, 128}
	wallDark        = rgb{92, 100, 114}
	wallMortar      = rgb{65, 73, 86}
)

// cellColor picks a stable per-position shade so grains and bricks have texture
// without flickering between frames.
func cellColor(e sim.Element, x, y int) rgb {
	h := cellHash(x, y)
	switch e {
	case sim.Sand:
		return sandShades[h%uint32(len(sandShades))]
	case sim.Water:
		return waterShades[h%uint32(len(waterShades))]
	case sim.Wall:
		return wallColor(x, y)
	case sim.Fire:
		return fireShades[h%uint32(len(fireShades))]
	case sim.Gas:
		return gasShades[h%uint32(len(gasShades))]
	case sim.Gunpowder:
		return gunpowderShades[h%uint32(len(gunpowderShades))]
	case sim.Acid:
		return acidShades[h%uint32(len(acidShades))]
	}
	return emptyColor
}

func wallColor(x, y int) rgb {
	if y%4 == 3 {
		return wallMortar
	}
	offset := 0
	if (y/4)%2 == 1 {
		offset = 4
	}
	if (x+offset)%8 == 0 {
		return wallMortar
	}
	if cellHash(x, y)%3 == 0 {
		return wallDark
	}
	return wallBase
}

func cellHash(x, y int) uint32 {
	h := uint32(x)*374761393 + uint32(y)*668265263
	h = (h ^ (h >> 13)) * 1274126177
	return h ^ (h >> 16)
}

// outlineColor brightens a cell color 60% toward white for the brush ring, so
// the ring stays visible without hiding the element underneath it.
func outlineColor(c rgb) rgb {
	tint := func(v uint8) uint8 {
		return uint8((2*int(v) + 3*255) / 5)
	}
	return rgb{tint(c.r), tint(c.g), tint(c.b)}
}
