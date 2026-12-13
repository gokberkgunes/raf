package ui

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gokberkgunes/belgi/term"

	"raf/internal/config"
	"raf/internal/lib"
)

// stats are the numbers of the Stats page.
type stats struct {
	streak                        int            // days in a row with a paper opened, to today
	readWeek, readMonth, readYear int            // papers finished since Monday, the 1st, New Year
	opens                         map[string]int // papers opened each day
	status                        [3]int
	ratings                       [6]int
	tiers                         map[lib.Tier]int
	tags                          []tagCount // top tags, most papers first
}

type tagCount struct {
	tag string
	n   int
}

func makeStats(ps []*lib.Paper, now time.Time) stats {
	s := stats{opens: map[string]int{}, tiers: map[lib.Tier]int{}}
	day := func(t time.Time) string { return t.Format("2006-01-02") }
	monday, first, newYear := mondayOf(now), day(now)[:8]+"01", day(now)[:5]+"01-01"
	tags := map[string]int{}
	for _, p := range ps {
		for _, d := range p.Opened {
			s.opens[d]++
		}
		s.status[p.Status]++
		s.tiers[p.Tier]++
		s.ratings[p.Rating]++
		if p.Status == lib.Read && p.Finished != "" {
			s.readWeek += b2i(p.Finished >= monday)
			s.readMonth += b2i(p.Finished >= first)
			s.readYear += b2i(p.Finished >= newYear)
		}
		seen := map[string]bool{}
		for _, t := range p.Tags {
			top, _, _ := strings.Cut(t, "/")
			if !seen[top] {
				seen[top] = true
				tags[top]++
			}
		}
	}
	d := now
	if s.opens[day(d)] == 0 {
		d = d.AddDate(0, 0, -1) // nothing yet today: the streak lives on until midnight
	}
	for s.opens[day(d)] > 0 {
		s.streak++
		d = d.AddDate(0, 0, -1)
	}
	for t, n := range tags {
		s.tags = append(s.tags, tagCount{t, n})
	}
	slices.SortFunc(s.tags, func(a, b tagCount) int { return cmp.Or(cmp.Compare(b.n, a.n), strings.Compare(a.tag, b.tag)) })
	return s
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

type statsView struct{}

// statsLines draws the stats in w cells. full adds the tiers and tags.
func (a *App) statsLines(s stats, w int, full bool) []term.Line {
	gold := term.Style{FG: cGold, Bold: true}
	var out []term.Line

	streak := fmt.Sprintf(" %d days", s.streak)
	if s.streak == 1 {
		streak = " 1 day"
	}
	out = append(out, term.Line{{Text: " streak  ", St: sDim}, {Text: streak, St: gold}}, nil)

	out = append(out, term.Line{{Text: " read    ", St: sDim},
		{Text: " " + strconv.Itoa(s.readWeek), St: gold}, {Text: " this week   ", St: sDim},
		{Text: strconv.Itoa(s.readMonth), St: gold}, {Text: " this month   ", St: sDim},
		{Text: strconv.Itoa(s.readYear), St: gold}, {Text: " this year", St: sDim}}, nil)
	out = append(out, heatmap(s.opens, w)...)
	out = append(out, nil, term.Line{{Text: " papers  ", St: sDim},
		{Text: " ○ ", St: sDim}, {Text: strconv.Itoa(s.status[lib.Unread]) + " unread  "},
		{Text: "◆ ", St: term.Style{FG: cTeal}}, {Text: strconv.Itoa(s.status[lib.Reading]) + " reading  "},
		{Text: "✓ ", St: term.Style{FG: cTeal}}, {Text: strconv.Itoa(s.status[lib.Read]) + " read"}})
	if !full {
		return out
	}

	out = append(out, nil)
	most := 1
	addBar := func(group, name string, c int, st term.Style) {
		if c == 0 {
			return
		}
		label := "         "
		if out[len(out)-1] == nil {
			label = " " + pad(group, 8)
		}
		bar := max(1, c*min(max(w-30, 10), 30)/most)
		out = append(out, term.Line{{Text: label, St: sDim}, {Text: pad(name, 10), St: st},
			{Text: strings.Repeat("▰", bar), St: st}, {Text: " " + strconv.Itoa(c), St: sDim}})
	}
	if a.cfg.RatingSystem.Numeric() {
		most = max(1, slices.Max(s.ratings[:]))
		for score := 5; score >= 0; score-- {
			if a.cfg.RatingSystem == config.Grade {
				addBar("grades", grade(score), s.ratings[score], sBold)
			} else {
				addBar("stars", stars(score), s.ratings[score], gold)
			}
		}
	} else {
		for _, c := range s.tiers {
			most = max(most, c)
		}
		for _, t := range slices.Backward(lib.Tiers) {
			addBar("tiers", t.String(), s.tiers[t], term.Style{FG: tierColors[t]})
		}
	}
	if len(s.tags) > 0 {
		var names, keys []string
		for _, t := range s.tags[:min(len(s.tags), 12)] {
			names = append(names, fmt.Sprintf("%s %d", t.tag, t.n))
			keys = append(keys, t.tag)
		}
		for i, l := range chipsOf(names, keys, w-10) {
			label := " tags    "
			if i > 0 {
				label = "         "
			}
			if i == 0 {
				out = append(out, nil)
			}
			out = append(out, append(term.Line{{Text: label, St: sDim}}, l...))
		}
	}
	return out
}

var heatColors = [...]term.Color{term.Hex("#80632e"), term.Hex("#a7803c"), term.Hex("#cd9c4a"), cGold}

// heatmap is the days you opened papers, the last weeks in columns,
// Monday on top: dim dots, then deeper gold the more papers.
func heatmap(opens map[string]int, w int) []term.Line {
	weeks := min(26, max((w-12)/2, 4))
	now := time.Now()
	monday, _ := time.ParseInLocation("2006-01-02", mondayOf(now), time.Local)
	start := monday.AddDate(0, 0, -7*(weeks-1))
	out := make([]term.Line, 7)
	for r, name := range []string{"Mon", "", "Wed", "", "Fri", "", "Sun"} {
		out[r] = term.Line{{Text: " " + pad(name, 8), St: sDim}}
		for c := range weeks {
			d := start.AddDate(0, 0, 7*c+r)
			if d.After(now) {
				break
			}
			cell := term.Seg{Text: "· ", St: sDim}
			if k := opens[d.Format("2006-01-02")]; k > 0 {
				cell = term.Seg{Text: "■ ", St: term.Style{FG: heatColors[min(k, 4)-1]}}
			}
			out[r] = append(out[r], cell)
		}
	}
	return out
}

func (v *statsView) Draw(a *App, w, h int) []term.Line {
	return frame(w, h, w-2, term.Line{{Text: "stats", St: sBold}}, a.statsLines(makeStats(a.papers, time.Now()), w-2, true), nil)
}

func (v *statsView) Hints(a *App) []string { return []string{"h: back"} }

func (v *statsView) Key(a *App, k string) {
	switch k {
	case "h", "left", "esc":
		a.pop()
	}
}

// statsItem is the start page item of Stats: the streak, and the page
// small in the preview.
func statsItem(a *App) menuItem {
	count := ""
	s := makeStats(a.papers, time.Now())
	if s.streak > 0 {
		count = fmt.Sprintf("%d days", s.streak)
	}
	return menuItem{
		label: "Stats",
		count: count,
		do:    func(a *App) { a.push(&statsView{}) },
		prev: func(a *App, w, rows int) []term.Line {
			return a.statsLines(s, w, false)
		},
	}
}

// mondayOf is the Monday of t's week, as a day.
func mondayOf(t time.Time) string {
	return t.AddDate(0, 0, -(int(t.Weekday())+6)%7).Format("2006-01-02")
}

func (a *App) reportRead(count int) {
	week := 0
	monday := mondayOf(time.Now())
	for _, p := range a.papers {
		if p.Status == lib.Read && p.Finished >= monday {
			week++
		}
	}
	a.say("+%d read · %d this week", count, week)
}
