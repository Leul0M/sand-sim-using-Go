package render

import (
	"strconv"

	"sand/internal/sim"
)

// UIState is the toolbar snapshot drawn above the canvas.
type UIState struct {
	Selected    sim.Element
	BrushRadius int
	Paused      bool
}

type style struct {
	fg, bg rgb
	bold   bool
}

type textSegment struct {
	text  string
	style style
}

var (
	toolbarBase = style{fg: rgb{159, 176, 195}, bg: rgb{24, 32, 44}}
	chipIdle    = style{fg: rgb{159, 176, 195}, bg: rgb{38, 49, 63}}
	pausedBadge = style{fg: rgb{32, 20, 0}, bg: rgb{251, 191, 36}, bold: true}
)

type chipPalette struct {
	label string
	el    sim.Element
	fg    rgb
	bg    rgb
}

var chips = [...]chipPalette{
	{label: " 1 Sand", el: sim.Sand, fg: rgb{26, 18, 6}, bg: rgb{224, 178, 90}},
	{label: " 2 Water", el: sim.Water, fg: rgb{8, 19, 31}, bg: rgb{52, 134, 223}},
	{label: " 3 Wall", el: sim.Wall, fg: rgb{11, 15, 23}, bg: rgb{123, 132, 148}},
	{label: " 4 Erase", el: sim.Empty, fg: rgb{15, 23, 42}, bg: rgb{226, 232, 240}},
}

func buildSegments(ui UIState) []textSegment {
	segs := make([]textSegment, 0, 20)
	add := func(text string, st style) {
		segs = append(segs, textSegment{text: text, style: st})
	}
	for i, c := range chips {
		if i > 0 {
			add(" ", toolbarBase)
		}
		st := chipIdle
		if ui.Selected == c.el {
			st = style{fg: c.fg, bg: c.bg, bold: true}
		}
		add(c.label, st)
	}
	add(" │ ", toolbarBase)
	add("brush "+strconv.Itoa(2*ui.BrushRadius+1)+" [ ] ", toolbarBase)
	add("│ ", toolbarBase)
	if ui.Paused {
		add("PAUSED space resume ", pausedBadge)
	} else {
		add("space pause ", toolbarBase)
		add("c clear ", toolbarBase)
	}
	add("q quit", toolbarBase)
	return segs
}

func (r *Renderer) toolbar(ui UIState) []byte {
	buf := r.tb[:0]
	col := 0
	var cur style
	for _, seg := range buildSegments(ui) {
		if col >= r.w {
			break
		}
		if seg.style != cur {
			buf = appendStyle(buf, seg.style)
			cur = seg.style
		}
		text := seg.text
		if rem := r.w - col; len(text) > rem {
			text = text[:rem]
		}
		buf = append(buf, text...)
		col += len(text)
	}
	if col < r.w {
		if cur != toolbarBase {
			buf = appendStyle(buf, toolbarBase)
		}
		for ; col < r.w; col++ {
			buf = append(buf, ' ')
		}
	}
	buf = append(buf, "\x1b[0m"...)
	r.tb = buf
	return buf
}

func appendStyle(buf []byte, st style) []byte {
	buf = append(buf, "\x1b["...)
	if st.bold {
		buf = append(buf, "1;"...)
	}
	buf = append(buf, "38;2;"...)
	buf = appendColor(buf, st.fg)
	buf = append(buf, ";48;2;"...)
	buf = appendColor(buf, st.bg)
	return append(buf, 'm')
}

func appendColor(buf []byte, c rgb) []byte {
	buf = strconv.AppendInt(buf, int64(c.r), 10)
	buf = append(buf, ';')
	buf = strconv.AppendInt(buf, int64(c.g), 10)
	buf = append(buf, ';')
	return strconv.AppendInt(buf, int64(c.b), 10)
}
