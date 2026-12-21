//go:build darwin

package term

const (
	ioctlGetTermios = 0x40487413
	ioctlSetTermios = 0x80487414
	ioctlGetWinsize = 0x40087468
	ccVMin          = 16
	ccVTime         = 17
)
