package term

import (
	"strings"
	"testing"
)

func feedOneByteAtATime(p *parser, data string) []Event {
	var events []Event
	for i := 0; i < len(data); i++ {
		events = append(events, p.feed([]byte{data[i]})...)
	}
	return events
}

func TestParseKeys(t *testing.T) {
	p := &parser{}
	events := p.feed([]byte("1q "))
	if len(events) != 3 {
		t.Fatalf("expected 3 key events, got %d", len(events))
	}
	want := []rune{'1', 'q', ' '}
	for i, w := range want {
		if events[i].Type != EventKey || events[i].Rune != w {
			t.Fatalf("event %d: want key %q, got %+v", i, w, events[i])
		}
	}
}

func TestParseMouseDown(t *testing.T) {
	p := &parser{}
	events := p.feed([]byte("\x1b[<0;12;5M"))
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	ev := events[0]
	if ev.Type != EventMouseDown || ev.Button != ButtonLeft || ev.X != 11 || ev.Y != 4 {
		t.Fatalf("unexpected event: %+v", ev)
	}
}

func TestParseMouseDrag(t *testing.T) {
	p := &parser{}
	events := p.feed([]byte("\x1b[<32;13;6M"))
	if len(events) != 1 || events[0].Type != EventMouseDrag || events[0].X != 12 || events[0].Y != 5 {
		t.Fatalf("unexpected events: %+v", events)
	}
}

func TestParseMouseHover(t *testing.T) {
	p := &parser{}
	events := p.feed([]byte("\x1b[<35;12;5M"))
	if len(events) != 1 {
		t.Fatalf("expected 1 hover event, got %+v", events)
	}
	ev := events[0]
	if ev.Type != EventMouseMove || ev.X != 11 || ev.Y != 4 {
		t.Fatalf("unexpected hover event: %+v", ev)
	}
	if events := p.feed([]byte("\x1b[<35;12;5m")); len(events) != 0 {
		t.Fatalf("hover release should be ignored, got %+v", events)
	}
}

func TestScreenSequencesEnableHoverTracking(t *testing.T) {
	if !strings.Contains(enterScreen, "?1003h") || !strings.Contains(leaveScreen, "?1003l") {
		t.Fatal("enter/leave screen must toggle any-event mouse tracking")
	}
}

func TestParseMouseUp(t *testing.T) {
	p := &parser{}
	events := p.feed([]byte("\x1b[<0;3;3m"))
	if len(events) != 1 || events[0].Type != EventMouseUp {
		t.Fatalf("unexpected events: %+v", events)
	}
}

func TestParseRightButton(t *testing.T) {
	p := &parser{}
	events := p.feed([]byte("\x1b[<2;3;3M"))
	if len(events) != 1 || events[0].Button != ButtonRight {
		t.Fatalf("unexpected events: %+v", events)
	}
}

func TestParseIgnoresWheelAndArrows(t *testing.T) {
	p := &parser{}
	events := p.feed([]byte("\x1b[<64;3;3M\x1b[A\x1b[1;5C"))
	if len(events) != 0 {
		t.Fatalf("expected no events, got %+v", events)
	}
}

func TestParseSplitSequence(t *testing.T) {
	p := &parser{}
	events := feedOneByteAtATime(p, "\x1b[<0;4;9M")
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %+v", events)
	}
	if events[0].X != 3 || events[0].Y != 8 {
		t.Fatalf("unexpected coordinates: %+v", events[0])
	}
}

func TestParseUTF8Key(t *testing.T) {
	p := &parser{}
	events := feedOneByteAtATime(p, "é")
	if len(events) != 1 || events[0].Rune != 'é' {
		t.Fatalf("unexpected events: %+v", events)
	}
}
