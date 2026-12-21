//go:build linux || darwin

package term

import (
	"fmt"
	"os"
	"sync"
	"syscall"
	"unsafe"
)

type winsize struct {
	Row, Col, Xpixel, Ypixel uint16
}

type unixTerminal struct {
	errHolder
	in     *os.File
	out    *os.File
	orig   syscall.Termios
	events chan Event
	once   sync.Once
}

func open() (Terminal, error) {
	in := os.Stdin
	orig, err := getTermios(int(in.Fd()))
	if err != nil {
		return nil, fmt.Errorf("stdin is not a terminal: %w", err)
	}
	raw := orig
	raw.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP |
		syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	raw.Oflag &^= syscall.OPOST
	raw.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	raw.Cflag &^= syscall.CSIZE | syscall.PARENB
	raw.Cflag |= syscall.CS8
	raw.Cc[ccVMin] = 1
	raw.Cc[ccVTime] = 0
	if err := setTermios(int(in.Fd()), &raw); err != nil {
		return nil, fmt.Errorf("enable raw mode: %w", err)
	}
	t := &unixTerminal{in: in, out: os.Stdout, orig: orig, events: make(chan Event, 64)}
	fmt.Fprint(t.out, enterScreen)
	go t.readLoop()
	return t, nil
}

func (t *unixTerminal) Events() <-chan Event {
	return t.events
}

func (t *unixTerminal) readLoop() {
	defer close(t.events)
	p := &parser{}
	buf := make([]byte, 256)
	for {
		n, err := t.in.Read(buf)
		if n > 0 {
			for _, ev := range p.feed(buf[:n]) {
				select {
				case t.events <- ev:
				default:
				}
			}
		}
		if err != nil {
			t.setErr(err)
			return
		}
	}
}

func (t *unixTerminal) Size() (int, int, error) {
	var ws winsize
	if err := ioctl(int(t.out.Fd()), ioctlGetWinsize, unsafe.Pointer(&ws)); err != nil {
		return 0, 0, fmt.Errorf("terminal size: %w", err)
	}
	w, h := int(ws.Col), int(ws.Row)
	if w == 0 || h == 0 {
		w, h = 80, 24
	}
	return w, h, nil
}

func (t *unixTerminal) Close() error {
	var err error
	t.once.Do(func() {
		fmt.Fprint(t.out, leaveScreen)
		err = setTermios(int(t.in.Fd()), &t.orig)
	})
	return err
}

func getTermios(fd int) (syscall.Termios, error) {
	var t syscall.Termios
	err := ioctl(fd, ioctlGetTermios, unsafe.Pointer(&t))
	return t, err
}

func setTermios(fd int, t *syscall.Termios) error {
	return ioctl(fd, ioctlSetTermios, unsafe.Pointer(t))
}

func ioctl(fd int, req uintptr, arg unsafe.Pointer) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), req, uintptr(arg))
	if errno != 0 {
		return errno
	}
	return nil
}
