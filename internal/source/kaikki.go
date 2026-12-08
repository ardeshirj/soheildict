package source

import (
	"bufio"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"unicode"

	"github.com/ardeshirj/soheildict/internal/article"
)

// persian reports a word in the Persian (Arabic) script: not Judeo-Persian in Hebrew letters, not romanised.
func persian(w string) bool {
	return strings.IndexFunc(w, func(r rune) bool { return r >= 0x0600 && r <= 0x06ff }) >= 0
}

// Kaikki reads the English Wiktionary's Persian entries as wiktextract extracted them (kaikki.org's JSON lines, one
// entry a line): the Persian-script entries, each sense's glosses as one meaning; the forms it lists in the Persian
// script (plurals, other spellings) as other forms.
func Kaikki(path string, each func(Entry)) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		var e struct {
			Word  string `json:"word"`
			POS   string `json:"pos"`
			Forms []struct {
				Form string   `json:"form"`
				Tags []string `json:"tags"`
			} `json:"forms"`
			Senses []struct {
				Glosses []string `json:"glosses"`
			} `json:"senses"`
		}
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			return err
		}
		if !persian(e.Word) {
			continue
		}
		var defs []article.Def
		for _, s := range e.Senses {
			d := strings.TrimSpace(strings.Join(s.Glosses, "; "))
			if d != "" {
				defs = append(defs, article.Def{Text: d})
			}
		}
		if len(defs) == 0 {
			continue
		}
		var forms []string
		for _, fm := range e.Forms {
			if persian(fm.Form) && !slices.Contains(fm.Tags, "romanization") && !slices.Contains(fm.Tags, "table-tags") &&
				!strings.ContainsFunc(fm.Form, unicode.IsSpace) {
				forms = append(forms, fm.Form)
			}
		}
		each(Entry{Word: e.Word, Group: article.Group{POS: e.POS, Defs: defs}, POS: posOf(e.POS), Forms: forms})
	}
	return sc.Err()
}
