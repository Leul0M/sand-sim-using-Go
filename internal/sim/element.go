package sim

// Element identifies what occupies a single grid cell.
type Element uint8

const (
	Empty Element = iota
	Sand
	Water
	Wall
)

// String returns the lowercase name used by the UI and tests.
func (e Element) String() string {
	switch e {
	case Sand:
		return "sand"
	case Water:
		return "water"
	case Wall:
		return "wall"
	case Empty:
		return "empty"
	default:
		return "unknown"
	}
}
