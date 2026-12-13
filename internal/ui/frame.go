package ui

import (
	"fmt"
	"strings"

	"github.com/gokberkgunes/belgi/term"
	"github.com/gokberkgunes/belgi/widget"
)

// cursor is a selection inside a scrolling list. n is the list length
// at the last draw, for the counter on the bottom line.
type cursor struct {
	widget.Cursor
	n int
}

// Suppress the selection bar while the terminal is unfocused.
var unfocused bool

// lister is a view with a cursor.
type lister interface{ cur() *cursor }

// hinter is a view that shows key hints on the bottom line.
type hinter interface {
	Hints(a *App) []string // "key: what" pairs
}

// rows draws the visible part of a list of n items, the cursor row with
// the selection bar. line makes one item; only visible ones are made, so
// off-screen rows need no formatting.
func (c *cursor) rows(n, h int, line func(i int) term.Line) []term.Line {
	c.n = n
	start, end := c.Visible(n, h)
	var out []term.Line
	for i := start; i < end; i++ {
		l := line(i)
		if i == c.Index && !unfocused {
			l = append(term.Line(nil), l...)
			for j := range l {
				if l[j].St.BG == 0 { // a mark shows through
					l[j].St.BG = cSel
				}
			}
		}
		out = append(out, l)
	}
	return out
}

// screen combines the active view, pending choices and the status line.
func (a *App) screen(w, h int) []term.Line {
	view := a.top()
	h-- // reserve the status line
	if l, ok := view.(lister); ok {
		l.cur().n = 0 // set again by the draw, if it shows a list
	}
	lines := view.Draw(a, w, h)
	if len(lines) > h {
		lines = lines[:h]
	}
	for len(lines) < h {
		lines = append(lines, nil)
	}
	st := sDim
	switch {
	case a.msgAsk:
		st = term.Style{FG: cGold, Bold: true}
	case a.msgErr:
		st = sRed
	}
	bottom := term.Text(a.msg, st)
	right := status(a, view)
	if hv, ok := view.(hinter); ok && a.msg == "" && a.cfg.Hints {
		hs := hv.Hints(a) // as many as fit, first ones first
		for len(hs) > 1 && widget.Width(hintLine(hs))+widget.Width(right)+1 > w {
			hs = hs[:len(hs)-1]
		}
		bottom = hintLine(hs)
	}
	visible := min(len(a.choices), h)
	for i, choice := range a.choices[:visible] {
		lines[h-visible+i] = term.Text(pad(" "+choice, w), term.Style{FG: term.RGB(210, 210, 210), BG: term.RGB(0, 0, 0)})
	}
	lines = append(lines, widget.Spread(bottom, right, w))
	paint(lines)
	return lines
}

// status is the right side of the bottom line, like lf: how many are
// marked, the / text, then the position.
func status(a *App, v View) term.Line {
	var l term.Line
	add := func(s term.Seg) {
		if len(l) > 0 {
			l = append(l, term.Seg{Text: "  "})
		}
		l = append(l, s)
	}
	if lv, ok := v.(*listView); ok {
		if n := lv.marked(); n > 0 {
			add(term.Seg{Text: fmt.Sprintf(" %d ", n), St: term.Style{BG: cMark}})
		}
		if lv.typing == '/' || lv.query != "" {
			add(term.Seg{Text: "/" + lv.query, St: sYellow})
		}
		if lv.typing == '?' || lv.text != "" {
			add(term.Seg{Text: "?" + lv.text, St: sYellow})
		}
		if lv.text != "" && a.ft.busy() {
			add(term.Seg{Text: fmt.Sprintf("reading PDFs %d/%d", a.ft.done.Load(), a.ft.todo.Load()), St: sDim})
		}
	}
	if c, ok := v.(lister); ok && c.cur().n > 0 {
		add(term.Seg{Text: fmt.Sprintf("%d/%d", c.cur().Index+1, c.cur().n)})
	}
	if l != nil {
		l = append(l, term.Seg{Text: " "}) // keep off the last cell, like lf
	}
	return l
}

// hintLine draws hints like "r: status  s: star".
func hintLine(hs []string) term.Line {
	var l term.Line
	for i, h := range hs {
		if i > 0 {
			l = append(l, term.Seg{Text: "  "})
		}
		k, what, ok := strings.Cut(h, ":")
		if !ok {
			l = append(l, term.Seg{Text: h, St: sDim})
			continue
		}
		l = append(l, term.Seg{Text: k, St: sBold}, term.Seg{Text: ":" + what, St: sDim})
	}
	return l
}

// trunc cuts s to w cells, ending in … when cut.
func trunc(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if term.Width(s) <= w {
		return s
	}
	return term.Cut(s, w-1) + "…"
}

// pad cuts or pads s to exactly w cells.
func pad(s string, w int) string {
	s = trunc(s, w)
	return s + strings.Repeat(" ", max(w-term.Width(s), 0))
}

func frame(w, h, lw int, title term.Line, left, right []term.Line) []term.Line {
	return widget.Frame(w, h, lw, title, left, right, sBorder)
}

// paneRows is how many content rows a frame of height h has.
func paneRows(h int) int { return max(h-2, 1) }

// menuWidth is the left pane of menus: 2/5, like yurt.
func menuWidth(w int) int { return (w - 3) * 2 / 5 }

// listWidth is the left pane of paper lists: half, so titles have room.
func listWidth(w int) int { return (w - 3) / 2 }

// rightWidth is what is left for the right pane.
func rightWidth(w, lw int) int { return w - 3 - lw }

// page is how far ctrl-d moves.
func page(a *App) int {
	_, h := a.t.Size()
	return paneRows(h - 1)
}
