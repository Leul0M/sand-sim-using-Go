//go:build windows

package term

import (
	"syscall"
	"unsafe"
)

const (
	enableProcessedInput  = 0x0001
	enableLineInput       = 0x0002
	enableEchoInput       = 0x0004
	enableWindowInput     = 0x0008
	enableMouseInput      = 0x0010
	enableQuickEditMode   = 0x0040
	enableExtendedFlags   = 0x0080
	enableProcessedOutput = 0x0001
	enableVTProcessing    = 0x0004

	keyEventType    = 0x0001
	mouseEventType  = 0x0002
	resizeEventType = 0x0004

	mouseMoved       = 0x0001
	mouseDoubleClick = 0x0002
	mouseWheeled     = 0x0004
	mouseHWheeled    = 0x0008

	fromLeftFirst = 0x0001
	fromRightmost = 0x0002
)

type coord struct{ X, Y int16 }

type smallRect struct{ Left, Top, Right, Bottom int16 }

type consoleScreenBufferInfo struct {
	size              coord
	cursorPosition    coord
	attributes        uint16
	window            smallRect
	maximumWindowSize coord
}

// inputRecord matches the 20-byte Win32 INPUT_RECORD layout. The trailing byte
// array is decoded with encoding/binary instead of unsafe pointer casts.
type inputRecord struct {
	eventType uint16
	_         uint16
	data      [16]byte
}

var (
	kernel32                       = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleMode             = kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode             = kernel32.NewProc("SetConsoleMode")
	procReadConsoleInputW          = kernel32.NewProc("ReadConsoleInputW")
	procGetConsoleScreenBufferInfo = kernel32.NewProc("GetConsoleScreenBufferInfo")
)

func getConsoleMode(h syscall.Handle, mode *uint32) error {
	ok, _, err := procGetConsoleMode.Call(uintptr(h), uintptr(unsafe.Pointer(mode)))
	if ok == 0 {
		return err
	}
	return nil
}

func setConsoleMode(h syscall.Handle, mode uint32) error {
	ok, _, err := procSetConsoleMode.Call(uintptr(h), uintptr(mode))
	if ok == 0 {
		return err
	}
	return nil
}

func readConsoleInput(h syscall.Handle, rec *inputRecord) (uint32, error) {
	var n uint32
	ok, _, err := procReadConsoleInputW.Call(
		uintptr(h), uintptr(unsafe.Pointer(rec)), 1, uintptr(unsafe.Pointer(&n)),
	)
	if ok == 0 {
		return 0, err
	}
	return n, nil
}

func screenBufferInfo(h syscall.Handle) (consoleScreenBufferInfo, error) {
	var info consoleScreenBufferInfo
	ok, _, err := procGetConsoleScreenBufferInfo.Call(uintptr(h), uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return info, err
	}
	return info, nil
}
