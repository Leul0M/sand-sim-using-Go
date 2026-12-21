//go:build linux

package term

const (
	ioctlGetTermios = 0x5401
	ioctlSetTermios = 0x5402
	ioctlGetWinsize = 0x5413
	ccVMin          = 6
	ccVTime         = 5
)
