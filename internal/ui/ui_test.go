package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gokberkgunes/belgi/term"
	"github.com/gokberkgunes/belgi/widget"

	"raf/internal/config"
	"raf/internal/find"
	"raf/internal/lib"
	"raf/internal/viewer"
)

func TestWrap(t *testing.T) {
	got := widget.Wrap("Flow and Transport in Regions with Aquatic Vegetation", 20)
	want := []string{"Flow and Transport", "in Regions with", "Aquatic Vegetation"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q", got)
	}
	if got := widget.Wrap("abcdefghij", 4); !reflect.DeepEqual(got, []string{"abcd", "efgh", "ij"}) {
		t.Errorf("long word: %q", got)
	}
	if got := widget.Wrap("日本", 1); len(got) != 2 {
		t.Errorf("wide on narrow: %q", got)
	}
}

func TestTagTree(t *testing.T) {
	ps := []*lib.Paper{
		{Tags: []string{"flow/vegetation", "flow/vegetation/rigid"}},
		{Tags: []string{"flow-x"}},
		{Tags: []string{"flow"}},
		{},
	}
	var got []string
	for _, r := range tagTree(ps) {
		got = append(got, strings.Repeat(" ", r.depth)+r.tag+":"+string(rune('0'+r.n)))
	}
	want := []string{"flow:2", " flow/vegetation:1", "  flow/vegetation/rigid:1", "flow-x:1", ":1"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

func TestEditTags(t *testing.T) {
	tags := editTags([]string{"a", "b"}, "c")
	tags = editTags(tags, "-a")
	tags = editTags(tags, "b")
	if !reflect.DeepEqual(tags, []string{"c", "b"}) {
		t.Errorf("got %q", tags)
	}
}

func TestComplete(t *testing.T) {
	words := func() []string { return []string{"flow/vegetation", "flow/vegetation/rigid", "review"} }
	v := &inputView{text: []rune("review, fl"), words: words}
	v.complete()
	if string(v.text) != "review, flow/vegetation" {
		t.Errorf("common part: %q", string(v.text))
	}
	v.text = []rune("-rev")
	v.complete()
	if string(v.text) != "-review, " {
		t.Errorf("one match: %q", string(v.text))
	}
	v.text = []rune("x, review")
	v.complete()
	if string(v.text) != "x, review, " {
		t.Errorf("whole word: %q", string(v.text))
	}
}

func TestMatches(t *testing.T) {
	p := &lib.Paper{Title: "Flow and Transport", Authors: "Heidi M. Nepf", Year: "2012", PDF: "x.pdf",
		Tags: []string{"flow/vegetation", "review"}, Status: lib.Reading, Tier: lib.Epic, Rating: 4, Star: true}
	notes := func() string { return "Read with Ghisalberti" }
	for q, want := range map[string]bool{
		"": true, "nepf 2012": true, "VEG nepf": true, "nepf 1999": false, "ghisalberti": true,
		"#flow": true, "#veg": true, "#flow/veg": true, "#rev": true, "#trans": false, "#": true,
		"@nepf": true, "@flow": false,
		"y:2012": true, "y:201": true, "y:2010-2015": true, "y:2013-": false, "y:-2012": true, "y:2010-20": true, "y:1999": false,
		"is:reading": true, "is:read": false, "is:rea": true, "is:epic": true, "is:star": true, "is:missing": false, "is:": true,
		"r:4": true, "r:5": false, "r:": true,
	} {
		mode := config.Tier
		if strings.HasPrefix(q, "r:") {
			mode = config.Stars
		}
		if got := matches(p, parseQuery(q), mode, notes); got != want {
			t.Errorf("%q: got %v", q, got)
		}
	}
}

func TestSearchable(t *testing.T) {
	if got := searchable("Vegeta-\nTION ﬂow"); got != "vegetation flow" {
		t.Errorf("got %q", got)
	}
}

func TestWindow(t *testing.T) {
	s := strings.Repeat("aaa ", 50) + "flow " + strings.Repeat("bbb ", 50)
	got := window(s, "flow", 60)
	if !strings.Contains(got, "flow") || len(got) > 70 || !strings.HasPrefix(got, "… ") || !strings.HasSuffix(got, " …") {
		t.Errorf("got %q", got)
	}
}

func TestHighlight(t *testing.T) {
	l := highlight("Flow over flow", []string{"flow"})
	if len(l) != 3 || l[0].Text != "Flow" || l[0].St.FG != cGold || l[1].St.FG != 0 || l[2].Text != "flow" {
		t.Errorf("got %+v", l)
	}
}

func TestClipPaths(t *testing.T) {
	t.Setenv("HOME", "/home/u")
	got := clipPaths("file:///tmp/a%20b.pdf\n'~/x.pdf'\n\nrelative.pdf\n  /abs/dir/  ")
	want := []string{"/tmp/a b.pdf", "/home/u/x.pdf", "/abs/dir"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q", got)
	}
}

func TestRealPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_DOWNLOAD_DIR", "")
	if got := realPath("$XDG_DOWNLOAD_DIR"); got != filepath.Join(home, "Downloads") {
		t.Errorf("no user-dirs: %q", got)
	}
	os.MkdirAll(filepath.Join(home, ".config"), 0o755)
	os.WriteFile(filepath.Join(home, ".config/user-dirs.dirs"), []byte("# x\nXDG_DOWNLOAD_DIR=\"$HOME/files/downloads\"\n"), 0o644)
	if got := realPath("$XDG_DOWNLOAD_DIR"); got != filepath.Join(home, "files/downloads") {
		t.Errorf("user-dirs: %q", got)
	}
	if got := realPath("~/a/"); got != filepath.Join(home, "a") {
		t.Errorf("tilde: %q", got)
	}
	c := config.Config{Ignore: []string{"~/old", "/tmp/x.pdf"}}
	for f, want := range map[string]bool{filepath.Join(home, "old/a.pdf"): true, filepath.Join(home, "older.pdf"): false,
		"/tmp/x.pdf": true, "/tmp/y.pdf": false} {
		if ignored(c, f) != want {
			t.Errorf("ignored %q: want %v", f, want)
		}
	}
}

func TestSameAs(t *testing.T) {
	a := &App{papers: []*lib.Paper{
		{Name: "a", Hash: "h1", Title: "Mixing layers in flows", PDF: "a.pdf"},
		{Name: "b", DOI: "10.1/B", Title: "Flow and transport in canopies"},
	}}
	for _, c := range []struct {
		p         lib.Paper
		name, why string
	}{
		{lib.Paper{Hash: "h1"}, "a", "same file"},
		{lib.Paper{DOI: "10.1/b", Title: "Mixing layers in flows"}, "b", "same DOI"},
		{lib.Paper{Title: "Mixing Layers in Flows!"}, "a", "same title"},
		{lib.Paper{Title: "Short"}, "", ""},
	} {
		q, why := a.sameAs(&c.p)
		name := ""
		if q != nil {
			name = q.Name
		}
		if name != c.name || why != c.why {
			t.Errorf("%+v: got %q (%s)", c.p, name, why)
		}
	}
}

func TestFindRows(t *testing.T) {
	files := []find.File{
		{Path: "/h/docs/classes/bio/a.pdf", Likely: true}, {Path: "/h/docs/classes/bio/b.pdf"},
		{Path: "/h/docs/classes/chem/c.pdf"}, {Path: "/h/docs/x.pdf", Likely: true},
		{Path: "/h/phd/only/deep/p.pdf", Likely: true}, {Path: "/t/z.pdf"},
	}
	show := func(rows []findRow) []string {
		var out []string
		for _, r := range rows {
			out = append(out, fmt.Sprintf("%s %d/%d", r.name, r.likely, r.n))
		}
		return out
	}
	if got := show(findRows([]string{"/h", "/t"}, "", files)); !reflect.DeepEqual(got, []string{"/h 3/5", "/t 0/1"}) {
		t.Errorf("roots %q", got)
	}
	want := []string{"docs 2/4", "phd/only/deep 1/1"}
	if got := show(findRows(nil, "/h", files)); !reflect.DeepEqual(got, want) {
		t.Errorf("home %q", got)
	}
	want = []string{"classes 1/3", "x.pdf 1/1"}
	if got := show(findRows(nil, "/h/docs", files)); !reflect.DeepEqual(got, want) {
		t.Errorf("docs %q", got)
	}
}

func TestSixelBits(t *testing.T) {
	if !sixelIn("62;4;22") || sixelIn("6") || sixelIn("62;41") {
		t.Error("sixelIn")
	}
	if pixelWidth("\x1bP0;1;0q\"1;1;178;252#0;2;0;0;0") != 178 {
		t.Error("pixelWidth")
	}
}

func TestSwitchRatingSystem(t *testing.T) {
	a := &App{cfg: config.Default(), t: &term.Term{}, lib: &lib.Library{Root: t.TempDir()}}
	if err := a.lib.Init(); err != nil {
		t.Fatal(err)
	}
	p := &lib.Paper{Name: "paper", Tier: lib.Common, Rating: 2, Star: true}
	v := &listView{items: []*lib.Paper{p}}
	v.Key(a, "5")
	v.Key(a, "+")
	if p.Tier != lib.Uncommon || p.Rating != 2 || matches(p, parseQuery("r:2"), a.cfg.RatingSystem, nil) {
		t.Fatal("tier mode must only use the tier")
	}
	a.cfg.RatingSystem = config.Stars
	v.Key(a, "+")
	v.Key(a, "4")
	if p.Tier != lib.Uncommon || p.Rating != 4 || matches(p, parseQuery("is:uncommon"), a.cfg.RatingSystem, nil) {
		t.Fatal("stars mode must only use the score")
	}
	a.cfg.RatingSystem = config.Grade
	v.Key(a, "4")
	if p.Rating != 0 {
		t.Fatal("repeating the existing score should clear it")
	}
	v.Key(a, "5")
	papers, errs := a.lib.Scan()
	if len(errs) > 0 || len(papers) != 1 || papers[0].Rating != 5 || papers[0].Tier != lib.Uncommon || !papers[0].Star {
		t.Fatalf("stored paper after switching modes: %v, %v", papers, errs)
	}
}

func TestLineageControls(t *testing.T) {
	a := &App{cfg: config.Default(), t: &term.Term{}, lib: &lib.Library{Root: t.TempDir()}}
	if err := a.lib.Init(); err != nil {
		t.Fatal(err)
	}
	p := &lib.Paper{Name: "paper", Tier: lib.Rare, Rating: 4}
	v := &listView{items: []*lib.Paper{p}}
	for _, mode := range []config.RatingSystem{config.Tier, config.Stars, config.Grade} {
		a.cfg.RatingSystem = mode
		for _, want := range []bool{true, false} {
			v.Key(a, "L")
			ps, errs := a.lib.Scan()
			if len(errs) > 0 || len(ps) != 1 {
				t.Fatalf("scan: %v, %v", ps, errs)
			}
			if q := ps[0]; q.Tier != lib.Rare || q.Rating != 4 || q.Lineage != want || matches(q, parseQuery("is:lineage"), mode, nil) != want {
				t.Fatalf("%s: %+v", mode, q)
			}
		}
	}
	a.cfg.RatingSystem = config.Tier
	p.Tier = lib.Common
	for _, step := range []struct {
		key     string
		tier    lib.Tier
		lineage bool
	}{
		{"-", lib.Poor, false}, {"-", lib.Poor, true}, {"-", lib.Poor, true}, {"+", lib.Poor, false}, {"+", lib.Common, false},
	} {
		v.Key(a, step.key)
		if p.Tier != step.tier || p.Lineage != step.lineage {
			t.Fatalf("%s: %+v", step.key, p)
		}
	}
	p.Tier = lib.Legendary
	v.Key(a, "+")
	if p.Tier != lib.Legendary || p.Lineage {
		t.Fatal("raised beyond Legendary")
	}
}

func TestSelectedPaperCues(t *testing.T) {
	p := &lib.Paper{Name: "x", PDF: "x.pdf", Title: "Flow", Tier: lib.Epic, Star: true, Status: lib.Reading}
	a := &App{places: map[string]viewer.Place{"x": {At: 0.6}}}
	var c cursor
	row := c.rows(1, 1, func(int) term.Line { return a.paperLine(p, 80, true) })[0]
	if row[0].St.BG != cMark {
		t.Fatal("selected row lost its mark")
	}
	var text strings.Builder
	for _, seg := range row[1:] {
		if seg.St.BG != cSel {
			t.Fatalf("selection missing from %q", seg.Text)
		}
		if strings.HasPrefix(seg.Text, p.Title) && seg.St.FG != tierColors[p.Tier] {
			t.Fatal("missing tier color")
		}
		text.WriteString(seg.Text)
	}
	for _, cue := range []string{"◆★", "Flow", "▰▰▰▱▱"} {
		if !strings.Contains(text.String(), cue) {
			t.Errorf("missing %q in %q", cue, text.String())
		}
	}
}

func TestStatsShowsFinalCounts(t *testing.T) {
	a := &App{}
	s := stats{streak: 9, readWeek: 4, readMonth: 12, readYear: 83, tiers: map[lib.Tier]int{lib.Rare: 37}}
	var text strings.Builder
	for _, row := range a.statsLines(s, 80, true) {
		for _, seg := range row {
			text.WriteString(seg.Text)
		}
		text.WriteByte('\n')
	}
	for _, want := range []string{"9 days", "4 this week", "12 this month", "83 this year", strings.Repeat("▰", 30) + " 37"} {
		if !strings.Contains(text.String(), want) {
			t.Errorf("missing %q on first draw", want)
		}
	}
}

func TestBracketedPaste(t *testing.T) {
	field := &inputView{text: []rune("tag, ")}
	a := &App{views: []View{field}}
	a.pasteText(term.Event{Kind: term.EventPaste, Text: "q\r\n日本"})
	if got := string(field.text); got != "tag, q 日本" {
		t.Fatalf("field %q", got)
	}
	a.askYN("confirm", func(bool) { t.Fatal("paste answered a question") })
	a.pasteText(term.Event{Kind: term.EventPaste, Text: "y"})
	if a.onKey == nil || string(field.text) != "tag, q 日本" {
		t.Fatal("paste changed a pending prompt")
	}
}

func TestPasteFilter(t *testing.T) {
	a := &App{
		cfg:    config.Default(),
		lib:    &lib.Library{Root: t.TempDir()},
		notes:  map[string]notesHead{},
		papers: []*lib.Paper{{Name: "a", Title: "Quartz"}, {Name: "b", Title: "Water"}},
	}
	v := newList(a, "papers", a.visiblePaper)
	a.push(v)
	ev := term.Event{Kind: term.EventPaste, Text: "quartz"}
	a.pasteText(ev)
	if v.query != "" {
		t.Fatal("paste started a search")
	}
	v.typing = '/'
	a.pasteText(ev)
	if v.query != "quartz" || len(v.items) != 1 || v.items[0].Title != "Quartz" {
		t.Fatalf("filter %q returned %v", v.query, v.items)
	}
}

func TestQuitKeyContext(t *testing.T) {
	field := &inputView{}
	a := &App{views: []View{&menuView{}, field}}
	a.key("q")
	if a.quit || string(field.text) != "q" {
		t.Fatal("q should insert text while editing")
	}
	a.key("esc")
	a.askYN("continue", func(yes bool) {
		if yes {
			t.Fatal("q confirmed the prompt")
		}
	})
	a.key("q")
	if a.quit || a.onKey != nil {
		t.Fatal("q should dismiss the prompt")
	}
	a.key("q")
	if !a.quit {
		t.Fatal("q should quit from the menu")
	}
}

func TestScreenResize(t *testing.T) {
	a := &App{
		views:   []View{&inputView{label: "Tags", text: []rune("日本")}},
		choices: []string{"one", "two", "three"},
		msg:     "Select",
	}
	for _, size := range [][2]int{{80, 24}, {8, 3}, {1, 1}, {40, 10}} {
		w, h := size[0], size[1]
		lines := a.screen(w, h)
		if len(lines) != h {
			t.Fatalf("%dx%d drew %d rows", w, h, len(lines))
		}
		for i, line := range lines {
			if got := widget.Width(line); got > w {
				t.Errorf("%dx%d row %d spans %d cells", w, h, i, got)
			}
		}
		if got := lines[h-1]; len(got) == 0 || got[0].Text != term.Cut(a.msg, w) {
			t.Errorf("%dx%d lost status line: %v", w, h, got)
		}
	}
}
