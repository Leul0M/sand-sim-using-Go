package term

import "sync"

// Button identifies which mouse button produced an event.
type Button uint8

const (
	ButtonLeft   Button = 1
	ButtonMiddle Button = 2
	ButtonRight  Button = 3
)

// EventType classifies an input event.
type EventType uint8

const (
	EventKey EventType = iota
	EventMouseDown
	EventMouseDrag
	EventMouseMove
	EventMouseUp
)

// Event is a key press or a mouse action in zero-based terminal cells.
type Event struct {
	Type   EventType
	Rune   rune
	Button Button
	X, Y   int
}

// Open switches the process terminal into interactive mode.
func Open() (Terminal, error) {
	return open()
}

// Terminal owns the interactive screen: raw input, alternate screen and mouse
// reporting. Close must be called to restore the user's terminal.
type Terminal interface {
	Size() (width, height int, err error)
	Events() <-chan Event
	Err() error
	Close() error
}

// errHolder stores the fatal input error that stopped the reader goroutine.
type errHolder struct {
	mu  sync.Mutex
	err error
}

func (e *errHolder) setErr(err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.err == nil {
		e.err = err
	}
}

func (e *errHolder) Err() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.err
}

const (
	enterScreen = "\x1b[?1049h\x1b[2J\x1b[H\x1b[?25l\x1b[?1000h\x1b[?1002h\x1b[?1003h\x1b[?1006h"
	leaveScreen = "\x1b[?1006l\x1b[?1003l\x1b[?1002l\x1b[?1000l\x1b[0m\x1b[?25h\x1b[?1049l"
)
