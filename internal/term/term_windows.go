//go:build windows

package term

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"sync"
	"syscall"
)

type winTerminal struct {
	errHolder
	in        syscall.Handle
	out       syscall.Handle
	origIn    uint32
	origOut   uint32
	events    chan Event
	once      sync.Once
	prevLeft  bool
	prevRight bool
}

func open() (Terminal, error) {
	in := syscall.Handle(os.Stdin.Fd())
	out := syscall.Handle(os.Stdout.Fd())
	var inMode, outMode uint32
	if err := getConsoleMode(in, &inMode); err != nil {
		return nil, fmt.Errorf("stdin is not a console: %w", err)
	}
	if err := getConsoleMode(out, &outMode); err != nil {
		return nil, fmt.Errorf("stdout is not a console: %w", err)
	}
	rawIn := inMode &^ (enableLineInput | enableEchoInput | enableProcessedInput | enableQuickEditMode)
	rawIn |= enableWindowInput | enableMouseInput | enableExtendedFlags
	if err := setConsoleMode(in, rawIn); err != nil {
		return nil, fmt.Errorf("enable raw input: %w", err)
	}
	if err := setConsoleMode(out, outMode|enableProcessedOutput|enableVTProcessing); err != nil {
		if restoreErr := setConsoleMode(in, inMode); restoreErr != nil {
			return nil, errors.Join(
				fmt.Errorf("enable ansi output: %w", err),
				fmt.Errorf("restore input mode: %w", restoreErr),
			)
		}
		return nil, fmt.Errorf("enable ansi output: %w", err)
	}
	t := &winTerminal{in: in, out: out, origIn: inMode, origOut: outMode, events: make(chan Event, 64)}
	fmt.Fprint(os.Stdout, enterScreen)
	go t.readLoop()
	return t, nil
}

func (t *winTerminal) Events() <-chan Event {
	return t.events
}

func (t *winTerminal) readLoop() {
	defer close(t.events)
	var rec inputRecord
	for {
		n, err := readConsoleInput(t.in, &rec)
		if err != nil {
			t.setErr(fmt.Errorf("read console input: %w", err))
			return
		}
		if n > 0 {
			t.handleRecord(rec)
		}
	}
}

func (t *winTerminal) handleRecord(rec inputRecord) {
	switch rec.eventType {
	case keyEventType:
		keyDown := binary.LittleEndian.Uint32(rec.data[0:4])
		r := rune(binary.LittleEndian.Uint16(rec.data[10:12]))
		if keyDown != 0 && r != 0 {
			t.emit(Event{Type: EventKey, Rune: r})
		}
	case mouseEventType:
		t.handleMouse(rec.data)
	case resizeEventType:
	}
}

func (t *winTerminal) handleMouse(data [16]byte) {
	flags := binary.LittleEndian.Uint32(data[12:16])
	if flags&(mouseWheeled|mouseHWheeled) != 0 {
		return
	}
	ox, oy, err := t.windowOrigin()
	if err != nil {
		t.setErr(err)
		return
	}
	state := binary.LittleEndian.Uint32(data[4:8])
	x := int(int16(binary.LittleEndian.Uint16(data[0:2]))) - ox
	y := int(int16(binary.LittleEndian.Uint16(data[2:4]))) - oy
	left := state&fromLeftFirst != 0
	right := state&fromRightmost != 0
	moved := flags&(mouseMoved|mouseDoubleClick) != 0
	switch {
	case left && !t.prevLeft:
		t.emit(Event{Type: EventMouseDown, Button: ButtonLeft, X: x, Y: y})
	case right && !t.prevRight:
		t.emit(Event{Type: EventMouseDown, Button: ButtonRight, X: x, Y: y})
	case !left && t.prevLeft:
		t.emit(Event{Type: EventMouseUp, Button: ButtonLeft, X: x, Y: y})
	case !right && t.prevRight:
		t.emit(Event{Type: EventMouseUp, Button: ButtonRight, X: x, Y: y})
	case moved && left:
		t.emit(Event{Type: EventMouseDrag, Button: ButtonLeft, X: x, Y: y})
	case moved && right:
		t.emit(Event{Type: EventMouseDrag, Button: ButtonRight, X: x, Y: y})
	case moved:
		t.emit(Event{Type: EventMouseMove, X: x, Y: y})
	}
	t.prevLeft, t.prevRight = left, right
}

func (t *winTerminal) emit(ev Event) {
	select {
	case t.events <- ev:
	default:
	}
}

func (t *winTerminal) Size() (int, int, error) {
	info, err := screenBufferInfo(t.out)
	if err != nil {
		return 0, 0, fmt.Errorf("console screen buffer info: %w", err)
	}
	return int(info.window.Right-info.window.Left) + 1, int(info.window.Bottom-info.window.Top) + 1, nil
}

func (t *winTerminal) Close() error {
	var err error
	t.once.Do(func() {
		fmt.Fprint(os.Stdout, leaveScreen)
		if modeErr := setConsoleMode(t.out, t.origOut); modeErr != nil {
			err = fmt.Errorf("restore output mode: %w", modeErr)
		}
		if modeErr := setConsoleMode(t.in, t.origIn); modeErr != nil {
			err = errors.Join(err, fmt.Errorf("restore input mode: %w", modeErr))
		}
	})
	return err
}

func (t *winTerminal) windowOrigin() (int, int, error) {
	info, err := screenBufferInfo(t.out)
	if err != nil {
		return 0, 0, fmt.Errorf("console screen buffer info: %w", err)
	}
	return int(info.window.Left), int(info.window.Top), nil
}
