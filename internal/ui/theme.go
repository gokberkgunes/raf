package ui

import (
	"hash/fnv"

	"github.com/gokberkgunes/belgi/term"

	"raf/internal/lib"
)

// theme is the colors around the papers: the background, text, dim
// text, frame, selection. Tiers, chips and marks keep their own
// 24-bit colors in every theme.
type theme struct {
	bg, text, dim, border, sel, mark, red, yellow term.Color
}

var themes = map[string]theme{
	// The terminal's own colors (0-15 and its text color), so raf matches
	// lf, git and the rest, like yurt. Dim is the terminal's faint.
	"terminal": {sel: term.Idx(238), mark: term.Idx(97), red: term.Idx(1), yellow: term.Idx(3)},
	// Dark felt, like a card table: cream text, felt-colored frame and
	// selection.
	"table": {
		bg:     term.Hex("#1b352f"),
		text:   term.Hex("#f4ead5"),
		dim:    term.Hex("#83a397"),
		border: term.Hex("#4b7869"),
		sel:    term.Hex("#2e5b4f"),
		mark:   term.Hex("#6b4f8f"),
		red:    term.Hex("#fe5f55"),
		yellow: term.Hex("#f3b958"),
	},
}

// cur is the theme in use.
var cur = themes["terminal"]

// setTheme sets the styles from a theme.
func setTheme(name string) {
	t, ok := themes[name]
	if !ok {
		t = themes["terminal"]
	}
	cur = t
	cRed, cSel, cMark = t.red, t.sel, t.mark
	sDim = term.Style{FG: t.dim, Dim: t.dim == 0}
	sRed = term.Style{FG: t.red, Bold: true}
	sYellow = term.Style{FG: t.yellow}
	sBorder = term.Style{FG: t.border}
	tierColors[lib.Common] = t.text // common papers are plain text
}

// paint gives text with no color of its own the theme's text color.
func paint(lines []term.Line) {
	if cur.text == 0 {
		return
	}
	for _, l := range lines {
		for j := range l {
			if l[j].St.FG == 0 {
				l[j].St.FG = cur.text
			}
		}
	}
}

// tierColors are WoW's item quality colors. Common is the terminal's
// own text color, so it reads on light themes too.
var tierColors = map[lib.Tier]term.Color{
	lib.Poor:      term.Hex("#9d9d9d"),
	lib.Common:    0,
	lib.Uncommon:  term.Hex("#1eff00"),
	lib.Rare:      term.Hex("#0070dd"),
	lib.Epic:      term.Hex("#a335ee"),
	lib.Legendary: term.Hex("#ff8000"),
}

// The warm card-table palette: tag chips, stars, marks.
var (
	cLineage = term.Hex("#00ccff")
	cGold    = term.Hex("#f3b958")
	cTeal    = term.Hex("#4bc292")
	cInk     = term.Hex("#1d2326") // dark text on chips
	chipBGs  = []term.Color{
		term.Hex("#fe5f55"), // red
		term.Hex("#009dff"), // blue
		cGold,
		cTeal,
		term.Hex("#8867a5"), // purple
		term.Hex("#fda200"), // orange
		term.Hex("#13afce"), // cyan
		term.Hex("#e46d9f"), // pink
	}
)

// chipColor gives each tag a steady color from the palette. Subtags take
// their top tag's color, so a tree reads as one family.
func chipColor(tag string) term.Color {
	top := tag
	for i, r := range tag {
		if r == '/' {
			top = tag[:i]
			break
		}
	}
	h := fnv.New32a()
	h.Write([]byte(top))
	return chipBGs[h.Sum32()%uint32(len(chipBGs))]
}

func (a *App) paperColor(p *lib.Paper) term.Color {
	if a.cfg.RatingSystem.Numeric() {
		return tierColors[lib.Common]
	}
	return tierColors[p.Tier]
}
