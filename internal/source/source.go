// Package source reads SoheilDict's free sources into entries: Open English WordNet (en-en), the English
// Wiktionary's Persian entries as wiktextract extracted them (fa-en), the Persian Wiktionary's dump (fa-fa).
package source

import (
	"strings"

	"github.com/ardeshirj/soheildict/farsi"
	"github.com/ardeshirj/soheildict/internal/article"
)

// Entry is one headword as a source gives it, before entries with the same headword are merged.
type Entry struct {
	Word  string // as the source writes it
	Group article.Group
	POS   farsi.POS // for the forms written into the .syn
	Forms []string  // other forms the source itself lists (a plural, a spelling)
	Named []string  // the works the source says the entry is from: Moein, Dehkhoda, Amid, Academy
}

// posOf maps a part of speech, as an English or Persian source names it, to the few farsi.Inflections knows.
func posOf(p string) farsi.POS {
	p = strings.ToLower(p)
	switch {
	case p == "noun" || p == "name" || strings.Contains(p, "اسم"):
		return farsi.Noun
	case p == "adj" || p == "adjective" || strings.Contains(p, "صفت"):
		return farsi.Adjective
	case p == "verb" || strings.Contains(p, "فعل") || strings.Contains(p, "مصدر"):
		return farsi.Verb
	}
	return farsi.Other
}
