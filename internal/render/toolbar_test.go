package render

import (
	"strings"
	"testing"

	"sand/internal/sim"
)

func TestCompactToolbarFitsAllChipsAndHints(t *testing.T) {
	g := sim.NewGrid(100, 2, 1)
	r := New(100, 3)
	frame := string(r.Frame(g, testUI()))
	for _, want := range []string{
		"1∴Sand", "2≈Water", "3▦Wall", "4⌫Erase",
		"5▲Fire", "6○Gas", "7◆Powder", "8▽Acid",
		"brush 5 - +", "space pause", "c clear", "q quit",
	} {
		if !strings.Contains(frame, want) {
			t.Fatalf("toolbar missing %q: %q", want, frame)
		}
	}
}

func TestClipTextDoesNotSplitRunes(t *testing.T) {
	cases := []struct {
		text string
		cols int
		want string
	}{
		{"1∴Sand", 4, "1∴Sa"},
		{"1∴Sand", 6, "1∴Sand"},
		{"1∴Sand", 0, ""},
		{"8▽Acid", 2, "8▽"},
	}
	for _, c := range cases {
		if got := clipText(c.text, c.cols); got != c.want {
			t.Fatalf("clipText(%q,%d) = %q, want %q", c.text, c.cols, got, c.want)
		}
	}
}
