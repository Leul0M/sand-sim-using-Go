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
	prev         []rgb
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
		r.prev = make([]rgb, cw*ch)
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
			c := displayColor(g.At(x, y), x, y, ui)
			pi := y*cw + x
			if !full && r.prev[pi] == c {
				run = false
				continue
			}
			if !run {
				out = appendCursor(out, y+2, x+1)
				run, hasLast = true, false
			}
			if !hasLast || c != last {
				out = appendBg(out, c)
				last, hasLast = c, true
			}
			out = append(out, ' ')
			r.prev[pi] = c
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

// displayColor returns the color a cell is drawn with, including the brush
// outline overlay when the cursor is visible.
func displayColor(e sim.Element, x, y int, ui UIState) rgb {
	c := cellColor(e, x, y)
	if brushOutline(ui, x, y) {
		return outlineColor(c)
	}
	return c
}

func brushOutline(ui UIState, x, y int) bool {
	if !ui.ShowCursor {
		return false
	}
	dx, dy := x-ui.CursorX, y-ui.CursorY
	r := ui.BrushRadius
	if dx*dx+dy*dy > r*r {
		return false
	}
	return outsideCircle(dx-1, dy, r) || outsideCircle(dx+1, dy, r) ||
		outsideCircle(dx, dy-1, r) || outsideCircle(dx, dy+1, r)
}

func outsideCircle(dx, dy, r int) bool {
	return dx*dx+dy*dy > r*r
}

func appendCursor(buf []byte, row, col int) []byte {
	buf = append(buf, "\x1b["...)
	buf = append(buf, strconv.Itoa(row)...)
	buf = append(buf, ';')
	buf = append(buf, strconv.Itoa(col)...)
	return append(buf, 'H')
}

func appendBg(buf []byte, c rgb) []byte {
	buf = append(buf, "\x1b[48;2;"...)
	buf = appendColor(buf, c)
	return append(buf, 'm')
}
