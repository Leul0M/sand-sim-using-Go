package render

import "sand/internal/sim"

type rgb struct{ r, g, b uint8 }

var (
	emptyColor  = rgb{11, 15, 23}
	sandShades  = [...]rgb{{224, 178, 90}, {214, 160, 68}, {234, 196, 122}, {201, 143, 58}}
	waterShades = [...]rgb{{42, 120, 208}, {52, 134, 223}, {31, 102, 184}}
	wallBase    = rgb{107, 114, 128}
	wallDark    = rgb{92, 100, 114}
	wallMortar  = rgb{65, 73, 86}
)

// cellColor picks a stable per-position shade so grains and bricks have texture
// without flickering between frames.
func cellColor(e sim.Element, x, y int) rgb {
	switch e {
	case sim.Sand:
		return sandShades[cellHash(x, y)%uint32(len(sandShades))]
	case sim.Water:
		return waterShades[cellHash(x, y)%uint32(len(waterShades))]
	case sim.Wall:
		return wallColor(x, y)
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
