package lib

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// APA is the paper's reference in APA style, as plain text to paste into
// a document: Nepf, H. M. (2012). Flow and transport in regions with
// aquatic vegetation. Annual Review of Fluid Mechanics, 44, 123–144.
// https://doi.org/...
func APA(p *Paper) string {
	var b strings.Builder
	year := p.Year
	if year == "" {
		year = "n.d."
	}
	title := stop(sentenceCase(strings.TrimSpace(p.Title)))
	if a := apaAuthors(p.Authors); a != "" {
		b.WriteString(a + " (" + year + "). " + title)
	} else { // no authors: the title moves to their place
		b.WriteString(title + " (" + year + ").")
	}
	venue := strings.TrimSpace(p.Venue)
	if venue == "" && p.Arxiv != "" {
		venue = "arXiv"
	}
	if src := source(p); venue != "" || src != "" {
		b.WriteString(" " + stop(strings.Join(nonEmpty(venue, src), ", ")))
	}
	switch {
	case p.DOI != "":
		b.WriteString(" https://doi.org/" + p.DOI)
	case p.Arxiv != "":
		b.WriteString(" https://doi.org/10.48550/arXiv." + p.Arxiv)
	}
	return b.String()
}

// APAList is the references of several papers, one per line, in the
// order of a reference list: by first author, then year.
func APAList(ps []*Paper) string {
	refs := make([]string, len(ps))
	for i, p := range ps {
		refs[i] = APA(p)
	}
	sort.Strings(refs)
	return strings.Join(refs, "\n")
}

// source is where in its venue a paper is: 44(2), 123–144 or 12,
// Article 104642. Pages win over an article number, unless they are the
// article number again.
func source(p *Paper) string {
	vol := strings.TrimSpace(p.Volume)
	if is := strings.TrimSpace(p.Issue); is != "" {
		vol += "(" + is + ")"
	}
	where, n := strings.TrimSpace(p.Pages), strings.TrimSpace(p.Article)
	switch {
	case n != "" && (where == "" || where == n): // publishers give it as the page too
		where = "Article " + n
	case where != "":
		where = strings.NewReplacer("--", "–", "-", "–", " ", "").Replace(where)
	}
	return strings.Join(nonEmpty(vol, where), ", ")
}

func nonEmpty(ss ...string) []string {
	var out []string
	for _, s := range ss {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// stop ends s with a full stop, unless it ends with ., ? or ! already.
func stop(s string) string {
	if s == "" || strings.ContainsAny(s[len(s)-1:], ".?!") {
		return s
	}
	return s + "."
}

// apaAuthors is "Nepf, H. M., & Ghisalberti, M." from
// "Heidi M. Nepf; Marco Ghisalberti". Past 20 authors: the first 19, ...,
// then the last.
func apaAuthors(s string) string {
	var names []string
	for _, a := range strings.Split(s, ";") {
		a = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(a), "et al."))
		if a != "" {
			names = append(names, apaName(a))
		}
	}
	switch n := len(names); {
	case n == 0:
		return ""
	case n == 1:
		return names[0]
	case n > 20:
		return strings.Join(names[:19], ", ") + ", . . . " + names[n-1]
	default:
		return strings.Join(names[:n-1], ", ") + ", & " + names[n-1]
	}
}

// apaName is "Nepf, H. M." from "Heidi M. Nepf" or "Nepf, Heidi M.".
// The family name starts at a lowercase particle (van, de): "Ludwig van
// Beethoven" is "van Beethoven, L.".
func apaName(a string) string {
	family, given := "", ""
	if f, g, ok := strings.Cut(a, ","); ok {
		family, given = strings.TrimSpace(f), g
	} else {
		w := strings.Fields(a)
		i := len(w) - 1
		for i > 1 && isLower(w[i-1]) {
			i--
		}
		family, given = strings.Join(w[i:], " "), strings.Join(w[:i], " ")
	}
	var in []string
	for _, g := range strings.Fields(given) {
		in = append(in, initials(g))
	}
	if len(in) == 0 {
		return family
	}
	return family + ", " + strings.Join(in, " ")
}

// initials is "H." from "Heidi", "J.-P." from "Jean-Pierre", "S. Y." from "S.Y.".
func initials(g string) string {
	var out []string
	for _, part := range strings.FieldsFunc(g, func(r rune) bool { return r == '-' || r == '‐' }) {
		var dots []string
		for _, w := range strings.FieldsFunc(part, func(r rune) bool { return r == '.' }) {
			r, _ := utf8.DecodeRuneInString(w)
			dots = append(dots, string(unicode.ToUpper(r))+".")
		}
		if len(dots) > 0 {
			out = append(out, strings.Join(dots, " "))
		}
	}
	return strings.Join(out, "-")
}

func isLower(w string) bool {
	r, _ := utf8.DecodeRuneInString(w)
	return unicode.IsLower(r)
}

// sentenceCase lowers a Title Case title, as APA asks: "Turbulent Flow in
// Plant Canopies: An Overview" is "Turbulent flow in plant canopies: An
// overview". A title already in sentence case keeps its capitals, so its
// proper nouns stay; the word after a colon gets one. Words with capitals inside (LiDAR, RANS) always stay.
func sentenceCase(t string) string {
	w := strings.Fields(t)
	long, capped := 0, 0
	for _, x := range w[min(1, len(w)):] {
		if utf8.RuneCountInString(x) >= 4 {
			long++
			if !isLower(x) {
				capped++
			}
		}
	}
	title := capped*2 > long
	for i, x := range w {
		r, n := utf8.DecodeRuneInString(x)
		switch {
		case i > 0 && strings.HasSuffix(w[i-1], ":"):
			w[i] = string(unicode.ToUpper(r)) + x[n:] // a capital after a colon
		case i > 0 && title && plainCap(x):
			w[i] = string(unicode.ToLower(r)) + x[n:]
		}
	}
	return strings.Join(w, " ")
}

// plainCap reports whether w is a capital and then only lowercase: Flow,
// not RANS, LiDAR or k-Epsilon.
func plainCap(w string) bool {
	for i, r := range w {
		if i == 0 && !unicode.IsUpper(r) || i > 0 && unicode.IsUpper(r) {
			return false
		}
	}
	return true
}
