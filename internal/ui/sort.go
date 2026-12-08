package ui

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func (a *App) choose(prefix string, choices []string, apply func(string)) {
	a.choices = choices
	a.prompt(prefix, func(k string) {
		for _, c := range choices {
			if k == c[:1] {
				apply(k)
				return
			}
		}
	})
}

func (a *App) paperSort(prefix string, papers bool) {
	rating := "i    tier"
	if a.cfg.RatingSystem.Numeric() {
		rating = "r    " + string(a.cfg.RatingSystem)
	}
	choices := []string{"a    added", "o    last opened", "t    title", "y    year", rating}
	if papers && !a.cfg.RatingSystem.Numeric() {
		label := "h    show Poor papers"
		if a.showPoor {
			label = "h    hide Poor papers"
		}
		choices = append(choices, label)
	}
	a.choose(prefix, choices, func(k string) {
		if k == "h" {
			a.showPoor = !a.showPoor
		} else {
			a.sortBy = k[0]
		}
		a.gen++
	})
}

func (a *App) chooseInboxSort(prefix string) {
	a.choose(prefix, []string{"n    name", "s    size", "t    modified"}, func(k string) { a.inboxSort = k; a.sortInbox(); a.gen++ })
}

func (a *App) sortInbox() {
	values := map[string]int64{}
	if a.inboxSort != "n" {
		for _, f := range a.inbox {
			if fi, err := os.Stat(f); err == nil {
				if a.inboxSort == "s" {
					values[f] = fi.Size()
				} else {
					values[f] = fi.ModTime().UnixNano()
				}
			}
		}
	}
	sort.Slice(a.inbox, func(i, j int) bool {
		x, y := a.inbox[i], a.inbox[j]
		if values[x] != values[y] {
			return values[x] > values[y]
		}
		nx, ny := strings.ToLower(filepath.Base(x)), strings.ToLower(filepath.Base(y))
		if nx != ny {
			return nx < ny
		}
		return x < y
	})
}
