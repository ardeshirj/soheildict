// Package article writes a dictionary's articles: small, plain HTML with a short set of classes, the contract in
// README.md ("Articles"). Readers that know nothing of the classes still show a clean article; a reader that does
// (ShamsaInk) can style or pick its parts.
package article

import (
	"html"
	"strings"
)

// Def is one meaning: its text, and an example of its use when the source has one.
type Def struct {
	Text    string
	Example string
}

// Group is a headword's meanings under one part of speech, from one source.
type Group struct {
	POS    string // as the source names it: noun, اسم
	Defs   []Def
	Source string // the work the meanings are from, when the source names one (فرهنگستان)
}

// Entry is a headword and its groups of meanings.
type Entry struct {
	Word   string
	Groups []Group
}

// HTML writes an entry's article: for each group its part of speech (<p class="pos">), its meanings
// (<ol class="senses">, each an <li>, its example in <span class="example">) and its source (<p class="source">).
// A right-to-left dictionary's article is wrapped in <div dir="rtl">.
func HTML(groups []Group, rtl bool) string {
	var b strings.Builder
	if rtl {
		b.WriteString(`<div dir="rtl">`)
	}
	for _, g := range groups {
		if g.POS != "" {
			b.WriteString(`<p class="pos">` + html.EscapeString(g.POS) + `</p>`)
		}
		b.WriteString(`<ol class="senses">`)
		for _, d := range g.Defs {
			b.WriteString("<li>" + html.EscapeString(d.Text))
			if d.Example != "" {
				b.WriteString(` <span class="example">` + html.EscapeString(d.Example) + `</span>`)
			}
			b.WriteString("</li>")
		}
		b.WriteString("</ol>")
		if g.Source != "" {
			b.WriteString(`<p class="source">` + html.EscapeString(g.Source) + `</p>`)
		}
	}
	if rtl {
		b.WriteString("</div>")
	}
	return b.String()
}
