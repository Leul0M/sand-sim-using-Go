package term

import (
	"bytes"
	"strconv"
	"unicode/utf8"
)

const (
	escByte   = 0x1b
	maxCSILen = 32
)

type parserState uint8

const (
	stateGround parserState = iota
	stateEsc
	stateCSI
)

// parser decodes keys and SGR mouse reports from a raw byte stream. It keeps
// partial sequences between feeds so chunked reads are safe.
type parser struct {
	state   parserState
	csi     []byte
	pending []byte
}

func (p *parser) feed(data []byte) []Event {
	var events []Event
	for _, b := range data {
		events = p.byte(b, events)
	}
	return events
}

func (p *parser) byte(b byte, events []Event) []Event {
	switch p.state {
	case stateGround:
		return p.ground(b, events)
	case stateEsc:
		p.state = stateGround
		if b == '[' {
			p.state = stateCSI
			p.csi = p.csi[:0]
			return events
		}
		return p.ground(b, events)
	case stateCSI:
		if b >= 0x40 && b <= 0x7e {
			events = p.finishCSI(b, events)
			p.state = stateGround
			return events
		}
		if len(p.csi) < maxCSILen {
			p.csi = append(p.csi, b)
		}
		return events
	}
	return events
}

func (p *parser) ground(b byte, events []Event) []Event {
	if b == escByte {
		p.state = stateEsc
		return events
	}
	p.pending = append(p.pending, b)
	if !utf8.FullRune(p.pending) {
		return events
	}
	r, size := utf8.DecodeRune(p.pending)
	p.pending = p.pending[size:]
	return append(events, Event{Type: EventKey, Rune: r})
}

func (p *parser) finishCSI(final byte, events []Event) []Event {
	if len(p.csi) == 0 || p.csi[0] != '<' {
		return events
	}
	if ev, ok := parseMouse(p.csi[1:], final); ok {
		return append(events, ev)
	}
	return events
}

func parseMouse(body []byte, final byte) (Event, bool) {
	parts := bytes.Split(body, []byte(";"))
	if len(parts) != 3 {
		return Event{}, false
	}
	code, errCode := strconv.Atoi(string(parts[0]))
	col, errCol := strconv.Atoi(string(parts[1]))
	row, errRow := strconv.Atoi(string(parts[2]))
	if errCode != nil || errCol != nil || errRow != nil {
		return Event{}, false
	}
	if code&64 != 0 {
		return Event{}, false
	}
	motion := code&32 != 0
	var button Button
	switch code & 3 {
	case 0:
		button = ButtonLeft
	case 1:
		button = ButtonMiddle
	case 2:
		button = ButtonRight
	default:
		if motion && final == 'M' {
			return Event{Type: EventMouseMove, X: col - 1, Y: row - 1}, true
		}
		return Event{}, false
	}
	typ := EventMouseDown
	switch {
	case final == 'm':
		typ = EventMouseUp
	case motion:
		typ = EventMouseDrag
	}
	return Event{Type: typ, Button: button, X: col - 1, Y: row - 1}, true
}
