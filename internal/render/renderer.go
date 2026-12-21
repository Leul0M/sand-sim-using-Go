package render

import (
	"bytes"
	"strconv"

	"sand/internal/sim"
)

// Renderer turns a grid into ANSI frames and only emits cells that changed.
type Renderer struct {
	w, h         int
	full         bool
	prevW, prevH int
	prev         []sim.Element
	prevToolbar  []byte
	out, tb      []byte
}

// New creates a renderer for a terminal of w columns by h rows. Row 0 is the
// toolbar, so the canvas gets h-1 rows.
func New(w, h int) *Renderer {
	return &Renderer{w: w, h: h, full: true, prevW: -1, prevH: -1}
}

// Resize updates the terminal dimensions and forces a full redraw next frame.
func (r *Renderer) Resize(w, h int) {
	if w == r.w && h == r.h {
		return
	}
	r.w, r.h = w, h
	r.full = true
}

// Frame returns the bytes to write for this frame, or nil when nothing changed.
func (r *Renderer) Frame(g *sim.Grid, ui UIState) []byte {
	cw := min(g.W, r.w)
	ch := min(g.H, r.h-1)
	if cw < 1 || ch < 1 {
		return nil
	}
	full := r.full || r.prevW != cw || r.prevH != ch
	out := r.out[:0]
	if full {
		out = append(out, "\x1b[2J"...)
		r.prev = make([]sim.Element, cw*ch)
		r.prevW, r.prevH = cw, ch
	}
	tb := r.toolbar(ui)
	if full || !bytes.Equal(tb, r.prevToolbar) {
		out = append(out, "\x1b[1;1H"...)
		out = append(out, tb...)
		r.prevToolbar = append(r.prevToolbar[:0], tb...)
	}
	for y := 0; y < ch; y++ {
		run, hasLast := false, false
		var last rgb
		for x := 0; x < cw; x++ {
			e := g.At(x, y)
			pi := y*cw + x
			if !full && r.prev[pi] == e {
				run = false
				continue
			}
			if !run {
				out = appendCursor(out, y+2, x+1)
				run, hasLast = true, false
			}
			c := cellColor(e, x, y)
			if !hasLast || c != last {
				out = appendBg(out, c)
				last, hasLast = c, true
			}
			out = append(out, ' ')
			r.prev[pi] = e
		}
	}
	r.full = false
	if len(out) == 0 {
		r.out = out[:0]
		return nil
	}
	out = append(out, "\x1b[0m"...)
	r.out = out
	return out
}

func appendCursor(buf []byte, row, col int) []byte {
	buf = append(buf, "\x1b["...)
	buf = strconv.AppendInt(buf, int64(row), 10)
	buf = append(buf, ';')
	buf = strconv.AppendInt(buf, int64(col), 10)
	return append(buf, 'H')
}

func appendBg(buf []byte, c rgb) []byte {
	buf = append(buf, "\x1b[48;2;"...)
	buf = appendColor(buf, c)
	return append(buf, 'm')
}
