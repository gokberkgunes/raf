package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gokberkgunes/belgi/term"
	"github.com/gokberkgunes/belgi/widget"

	"raf/internal/lib"
)

// menuView is the start page: the menu on the left, a live preview of
// the selected item on the right.
type menuView struct{ c cursor }

type menuItem struct {
	label string
	count string
	do    func(a *App)
	prev  func(a *App, w, rows int) []term.Line // right pane, nil for none
}

func (v *menuView) cur() *cursor { return &v.c }

// listItem is a menu item that opens a list of papers.
func listItem(a *App, label string, pred func(p *lib.Paper) bool) menuItem {
	n := 0
	for _, p := range a.papers {
		if pred(p) {
			n++
		}
	}
	return menuItem{
		label: label,
		count: strconv.Itoa(n),
		do:    func(a *App) { a.push(newList(a, strings.ToLower(label), pred)) },
		prev: func(a *App, w, rows int) []term.Line {
			if len(a.papers) == 0 {
				return a.empty()
			}
			return a.paperRows(a.pick(pred, "", ""), w, rows)
		},
	}
}

func (a *App) visiblePaper(p *lib.Paper) bool {
	return a.showPoor || a.cfg.RatingSystem.Numeric() || p.Tier != lib.Poor
}
func isStarred(p *lib.Paper) bool { return p.Star }

func (v *menuView) items(a *App) []menuItem {
	items := []menuItem{
		listItem(a, "Papers", a.visiblePaper),
		inboxItem(a),
		listItem(a, "Starred", isStarred),
		{label: "Tags", count: strconv.Itoa(len(a.allTags())), do: func(a *App) { a.push(&tagsView{}) },
			prev: func(a *App, w, rows int) []term.Line {
				if len(a.papers) == 0 {
					return a.empty()
				}
				return tagLines(tagTree(a.papers), w, rows)
			}},
	}
	items = append(items, findItem(a), statsItem(a))
	if a.zotDir != "" {
		items = append(items, zoteroItem(a))
	}
	return append(items,
		menuItem{label: "Edit config", do: (*App).editConfig, prev: func(a *App, w, rows int) []term.Line {
			return filePreview(a.cfgPath, rows)
		}},
		menuItem{label: "Quit", do: func(a *App) { a.quit = true }})
}

// inboxItem is the start page item of the inbox: "3 new".
func inboxItem(a *App) menuItem {
	count := ""
	if len(a.inbox) > 0 {
		count = fmt.Sprintf("%d new", len(a.inbox))
	}
	return menuItem{
		label: "Inbox",
		count: count,
		do: func(a *App) {
			a.push(newPicker(a, "inbox", "", true, func(a *App) []string { return a.inbox }))
		},
		prev: func(a *App, w, rows int) []term.Line {
			if len(a.inbox) == 0 {
				return append([]term.Line{term.Text(" Nothing new.", sDim), nil}, inboxInfo(a)...)
			}
			var out []term.Line
			for _, f := range a.inbox[:min(rows, len(a.inbox))] {
				out = append(out, widget.Spread(term.Text(" "+trunc(filepath.Base(f), w-11), term.Plain), term.Text(fileSize(f)+" ", sDim), w))
			}
			return out
		},
	}
}

// empty is the start page preview of an empty library.
func (a *App) empty() []term.Line {
	ss := []string{"No papers yet.", "Put PDFs in " + tilde(a.lib.PDFDir()) + "/", "then press ctrl-r."}
	if a.zotDir != "" {
		ss = append(ss, "", "Or Import Zotero, below.")
	}
	return textLines(ss)
}

func (v *menuView) Draw(a *App, w, h int) []term.Line {
	items := v.items(a)
	lw := menuWidth(w)
	rows := paneRows(h)
	left := v.c.rows(len(items), rows, func(i int) term.Line {
		return widget.Spread(term.Line{{Text: " " + items[i].label}}, term.Line{{Text: items[i].count + " ", St: sDim}}, lw)
	})
	right := []term.Line{}
	if it := items[v.c.Index]; it.prev != nil {
		right = it.prev(a, rightWidth(w, lw), rows)
	}
	title := term.Line{{Text: "raf", St: sBold}}
	return frame(w, h, lw, title, left, right)
}

func (v *menuView) Hints(a *App) []string {
	hs := []string{"j/k: move", "l: open"}
	if v.c.Index <= 2 {
		hs = append(hs, "z: sort")
	}
	return append(hs, "/: filter", "?: full text", "p: paste", "ctrl-r: refresh", "q: quit")
}

func (v *menuView) Key(a *App, k string) {
	items := v.items(a)
	if v.c.Move(k, len(items), page(a)) {
		return
	}
	switch k {
	case "enter", "l", "right":
		items[v.c.Index].do(a)
	case "s", "z":
		switch items[v.c.Index].label {
		case "Papers", "Starred":
			a.paperSort(k, items[v.c.Index].label == "Papers")
		case "Inbox":
			a.chooseInboxSort(k)
		}
	case "p":
		a.paste()
	case "/", "?": // search every paper
		l := newList(a, "papers", a.visiblePaper)
		a.push(l)
		l.search(a, k[0])
		if a.msgErr {
			a.pop()
		}
	}
}

// textLines turns plain strings into dim lines.
func textLines(ss []string) []term.Line {
	var out []term.Line
	for _, s := range ss {
		out = append(out, term.Text(" "+s, sDim))
	}
	return out
}

// filePreview is the first lines of a text file.
func filePreview(p string, rows int) []term.Line {
	b, err := os.ReadFile(p)
	if err != nil {
		return []term.Line{term.Text(" no config yet: defaults", sDim)}
	}
	var out []term.Line
	for i, l := range strings.Split(string(b), "\n") {
		if i >= rows {
			break
		}
		st := term.Plain
		if strings.HasPrefix(strings.TrimSpace(l), "#") {
			st = sDim
		}
		out = append(out, term.Text(" "+l, st))
	}
	return out
}
