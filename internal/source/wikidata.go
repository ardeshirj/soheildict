package source

import (
	"bufio"
	"bytes"
	"compress/bzip2"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/ardeshirj/soheildict/internal/article"
)

// Languages are the Wikidata items a language's lexemes are filed under, by the language's code: Persian's under
// Persian and New Persian; Urdu's under Hindustani (with Hindi's: a lexeme is Urdu's by its lemma in "ur").
var Languages = map[string][]string{
	"fa": {"Q9168", "Q56356571"},
	"ar": {"Q13955"},
	"he": {"Q9288"},
	"ur": {"Q1617", "Q11051"},
	"en": {"Q1860"},
}

// Of reports a lexeme as one of a language's (its code): filed under one of its items, with a lemma in it.
func (l *Lexeme) Of(lang string) bool {
	if !slices.Contains(Languages[lang], l.Language) {
		return false
	}
	for code := range l.Lemmas {
		if code == lang || strings.HasPrefix(code, lang+"-") {
			return true
		}
	}
	return false
}

// Lexeme is a Wikidata lexeme, the parts SoheilDict reads.
type Lexeme struct {
	ID       string               `json:"id"`
	Language string               `json:"language"`
	Category string               `json:"lexicalCategory"`
	Lemmas   map[string]wdText    `json:"lemmas"`
	Claims   map[string][]wdClaim `json:"claims"`
	Forms    []struct {
		Representations map[string]wdText `json:"representations"`
	} `json:"forms"`
	Senses []struct {
		ID      string               `json:"id"`
		Glosses map[string]wdText    `json:"glosses"`
		Claims  map[string][]wdClaim `json:"claims"`
	} `json:"senses"`
}

type wdText struct {
	Value string `json:"value"`
}

type wdClaim struct {
	Mainsnak struct {
		Datavalue struct {
			Value json.RawMessage `json:"value"`
		} `json:"datavalue"`
	} `json:"mainsnak"`
}

// Items are the items a lexeme's (or a sense's) claims of property p point to.
func Items(claims map[string][]wdClaim, p string) []string {
	var out []string
	for _, c := range claims[p] {
		var v struct {
			ID string `json:"id"`
		}
		if json.Unmarshal(c.Mainsnak.Datavalue.Value, &v) == nil && v.ID != "" {
			out = append(out, v.ID)
		}
	}
	return out
}

// DescribedBy are the works a lexeme's "described by source" (P1343) claims cite, on the lexeme or on its senses.
func (l *Lexeme) DescribedBy() []string {
	out := Items(l.Claims, "P1343")
	for _, s := range l.Senses {
		out = append(out, Items(s.Claims, "P1343")...)
	}
	return out
}

// WikidataLexemes reads the lexemes dump (a JSON array, one lexeme a line, bzip2) and gives each lexeme of the
// languages asked for (their items, Languages).
func WikidataLexemes(path string, langs []string, each func(*Lexeme)) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return readLexemes(bzip2.NewReader(bufio.NewReaderSize(f, 1<<20)), langs, each)
}

// readLexemes reads lexemes as the dump writes them, one a line, giving those of the languages asked for.
func readLexemes(in io.Reader, langs []string, each func(*Lexeme)) error {
	var want [][]byte
	for _, q := range langs {
		want = append(want, []byte(`"language":"`+q+`"`))
	}
	r := bufio.NewReaderSize(in, 1<<20)
	for {
		line, err := r.ReadBytes('\n')
		if len(line) > 2 {
			line = bytes.TrimRight(bytes.TrimSpace(line), ",")
			if wanted(line, want) {
				var l Lexeme
				if err := json.Unmarshal(line, &l); err != nil {
					return err
				}
				each(&l)
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
	}
}

// wanted reports a lexeme's line naming one of the languages: a quick test before the JSON is read (a lexeme's own
// "language" is its last such key, but a claim can name a language too; the JSON is checked after).
func wanted(line []byte, want [][]byte) bool {
	for _, w := range want {
		if bytes.Contains(line, w) {
			return true
		}
	}
	return false
}

// categories are the lexical categories' items, named in English and in Persian.
var categories = map[string][2]string{
	"Q1084":     {"noun", "اسم"},
	"Q147276":   {"proper noun", "اسم خاص"},
	"Q24905":    {"verb", "فعل"},
	"Q34698":    {"adjective", "صفت"},
	"Q380057":   {"adverb", "قید"},
	"Q4833830":  {"preposition", "حرف اضافه"},
	"Q36224":    {"pronoun", "ضمیر"},
	"Q36484":    {"conjunction", "حرف ربط"},
	"Q83034":    {"interjection", "صوت"},
	"Q63116":    {"numeral", "عدد"},
	"Q187931":   {"phrase", "عبارت"},
	"Q184511":   {"interjection", "صوت"},
	"Q1167104":  {"verb", "فعل"},
	"Q10319520": {"idiom", "اصطلاح"},
}

// Category is a lexeme's part of speech, in English or in Persian.
func (l *Lexeme) CategoryName(persianName bool) string {
	c, ok := categories[l.Category]
	if !ok {
		return ""
	}
	if persianName {
		return c[1]
	}
	return c[0]
}

// works are the works Persian lexemes cite (P1343) that the build acts on, by their items, as Entry.Named names them:
// Moein's dictionary, the comprehensive dictionary of Persian synonyms and antonyms (left out as Moein's entries
// are), Dehkhoda's dictionary (always left out); the twelve volumes of the Academy's approved words (named in the
// article). Dehkhoda's ID (P11328) is only a link, and leaves nothing out.
var wdWorks = map[string]string{
	"Q3462918":   "Moein",
	"Q117878612": "Synonyms",
	"Q1182988":   "Dehkhoda",
	"Q115665905": "Academy", "Q115665907": "Academy", "Q115665952": "Academy", "Q115665973": "Academy",
	"Q115665977": "Academy", "Q115665979": "Academy", "Q115665983": "Academy", "Q115665985": "Academy",
	"Q115665987": "Academy", "Q115665991": "Academy", "Q115665993": "Academy", "Q115665995": "Academy",
}

// Wikidata reads the lexemes of one language (its code, Languages) into entries: the lemma, each sense's gloss in
// glossLang as one meaning, the forms' written representations as other forms, the works it cites that the build
// acts on (wdWorks) as Named.
func Wikidata(path, lang, glossLang string, each func(Entry)) error {
	f := wikidataEntries(lang, glossLang, each)
	if ls, ok := preloaded[path][lang]; ok {
		for _, l := range ls {
			f(l)
		}
		return nil
	}
	return WikidataLexemes(path, Languages[lang], f)
}

// preloaded are the lexemes PreloadWikidata kept, by the dump's path and the language's code.
var preloaded = map[string]map[string][]*Lexeme{}

// PreloadWikidata reads the dump at path once and keeps the lexemes of the languages given (their codes), so that
// Wikidata, called for each dictionary, does not read the dump again (a pass over it takes minutes).
func PreloadWikidata(path string, langs []string) error {
	var items []string
	for _, lang := range langs {
		items = append(items, Languages[lang]...)
	}
	byLang := map[string][]*Lexeme{}
	for _, lang := range langs {
		byLang[lang] = nil
	}
	err := WikidataLexemes(path, items, func(l *Lexeme) {
		for _, lang := range langs {
			if l.Of(lang) {
				byLang[lang] = append(byLang[lang], l)
			}
		}
	})
	if err != nil {
		return err
	}
	preloaded[path] = byLang
	return nil
}

// wikidataEntries turns each lexeme of a language into its entry, glossed in glossLang.
func wikidataEntries(lang, glossLang string, each func(Entry)) func(*Lexeme) {
	return func(l *Lexeme) {
		if !l.Of(lang) {
			return
		}
		var defs []article.Def
		for _, s := range l.Senses {
			if g := strings.TrimSpace(s.Glosses[glossLang].Value); g != "" {
				defs = append(defs, article.Def{Text: g})
			}
		}
		if len(defs) == 0 {
			return
		}
		var named []string
		work := ""
		for _, w := range l.DescribedBy() {
			if n, ok := wdWorks[w]; ok && !slices.Contains(named, n) {
				named = append(named, n)
				if n == "Academy" && glossLang == "fa" {
					work = labels["Academy"]
				}
			}
		}
		var forms []string
		for _, f := range l.Forms {
			if v := f.Representations[lang].Value; v != "" && !strings.ContainsFunc(v, isSpace) {
				forms = append(forms, v)
			}
		}
		pos := l.CategoryName(glossLang == "fa")
		for _, code := range slices.Sorted(maps.Keys(l.Lemmas)) { // the same order every time
			if code != lang && !strings.HasPrefix(code, lang+"-") {
				continue
			}
			each(Entry{Word: l.Lemmas[code].Value, Group: article.Group{POS: pos, Defs: defs, Source: work},
				POS: posOf(l.CategoryName(false)), Forms: forms, Named: named})
		}
	}
}

func isSpace(r rune) bool { return r == ' ' || r == '\t' || r == '\n' }

// TSV reads a local file of a headword and its meaning a line, tab between: for measuring a source that is not
// (yet) free to ship, never in a release.
func TSV(path string, each func(Entry)) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for sc.Scan() {
		w, d, ok := strings.Cut(sc.Text(), "\t")
		if ok && strings.TrimSpace(w) != "" && strings.TrimSpace(d) != "" {
			each(Entry{Word: w, Group: article.Group{Defs: []article.Def{{Text: strings.TrimSpace(d)}}}})
		}
	}
	return sc.Err()
}
