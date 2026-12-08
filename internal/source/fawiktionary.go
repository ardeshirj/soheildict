package source

import (
	"compress/bzip2"
	"encoding/xml"
	"html"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/ardeshirj/soheildict/internal/article"
)

// works are the dictionaries a Persian Wiktionary entry may name as its source, by the words that name them in its
// source lines, and the name SoheilDict gives each.
var works = []struct{ word, name string }{
	{"معین", "Moein"},
	{"دهخدا", "Dehkhoda"},
	{"عمید", "Amid"},
	{"فرهنگستان", "Academy"},
}

// labels are how an article names its source (<p class="source">).
var labels = map[string]string{
	"Moein":   "فرهنگ معین",
	"Academy": "فرهنگستان زبان و ادب فارسی",
}

var (
	persianHeading = regexp.MustCompile(`^==\s*فارسی\s*==\s*$`)
	langHeading    = regexp.MustCompile(`^==[^=]`)
	subHeading     = regexp.MustCompile(`^===+\s*(.*?)\s*===+\s*$`)
	definition     = regexp.MustCompile(`^#[^:*#]?`)
	refs           = regexp.MustCompile(`(?s)<ref[^>]*/>|<ref[^>]*>.*?</ref>`)
	comments       = regexp.MustCompile(`(?s)<!--.*?-->`)
	templates      = regexp.MustCompile(`\{\{[^{}]*\}\}`)
	files          = regexp.MustCompile(`(?i)\[\[(?:file|image|پرونده|تصویر):[^\]]*\]\]`)
	links          = regexp.MustCompile(`\[\[(?:[^\]|]*\|)?([^\]]*)\]\]`)
	quotes         = regexp.MustCompile(`'{2,}`)
	tags           = regexp.MustCompile(`<[^>]+>`)
	spaces         = regexp.MustCompile(`\s+`)
)

// unwiki is wikitext as plain text: references, comments, templates and pictures dropped, links as their text, bold
// and italics and HTML tags dropped.
func unwiki(s string) string {
	s = refs.ReplaceAllString(s, "")
	s = comments.ReplaceAllString(s, "")
	for range 3 {
		s = templates.ReplaceAllString(s, "")
	}
	s = files.ReplaceAllString(s, "")
	s = links.ReplaceAllString(s, "$1")
	s = quotes.ReplaceAllString(s, "")
	s = tags.ReplaceAllString(s, "")
	s = html.UnescapeString(spaces.ReplaceAllString(s, " "))
	return strings.Trim(s, " .:؛،")
}

// named are the works an entry's source lines name: its lines that are not a definition or an example (those start
// with #), as "* فرهنگ معین" or "[[رده:واژه\u200cهای مصوب فرهنگستان ...]]". A definition that uses معین ("fixed") is not
// Moein's.
func named(body string) []string {
	var out []string
	for _, w := range works {
		for _, l := range strings.Split(body, "\n") {
			if !strings.HasPrefix(strings.TrimSpace(l), "#") && strings.Contains(l, w.word) {
				out = append(out, w.name)
				break
			}
		}
	}
	return out
}

// FaWiktionary reads the Persian Wiktionary's dump (pages-articles, bzip2): each article's Persian section
// (==فارسی==), its definitions (lines starting with #, not #: or #*) under each heading as one group of meanings, and
// the works the entry names as its source (Entry.Named).
func FaWiktionary(path string, each func(Entry)) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	d := xml.NewDecoder(bzip2.NewReader(f))
	for {
		t, err := d.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		se, ok := t.(xml.StartElement)
		if !ok || se.Name.Local != "page" {
			continue
		}
		var p struct {
			Title string `xml:"title"`
			NS    int    `xml:"ns"`
			Text  string `xml:"revision>text"`
		}
		if err := d.DecodeElement(&p, &se); err != nil {
			return err
		}
		if p.NS == 0 {
			page(p.Title, p.Text, each)
		}
	}
}

func page(title, text string, each func(Entry)) {
	// the Persian section: from its heading to the next language's
	var body []string
	in := false
	for _, l := range strings.Split(text, "\n") {
		if persianHeading.MatchString(l) {
			in = true
			continue
		}
		if in && langHeading.MatchString(l) {
			break
		}
		if in {
			body = append(body, l)
		}
	}
	if !in {
		return
	}
	src := named(strings.Join(body, "\n"))
	var label []string
	for _, n := range src {
		if l, ok := labels[n]; ok && n != "Academy" {
			label = append(label, l)
		}
	}
	if len(label) == 0 && len(src) == 1 && src[0] == "Academy" {
		label = []string{labels["Academy"]}
	}
	pos := ""
	var defs []article.Def
	flush := func() {
		if len(defs) > 0 {
			each(Entry{Word: title, Group: article.Group{POS: pos, Defs: defs, Source: strings.Join(label, " · ")},
				POS: posOf(pos), Named: src})
		}
		defs = nil
	}
	for _, l := range body {
		if m := subHeading.FindStringSubmatch(l); m != nil {
			flush()
			pos = unwiki(m[1])
			continue
		}
		if definition.MatchString(l) && !strings.HasPrefix(l, "#:") && !strings.HasPrefix(l, "#*") &&
			!strings.HasPrefix(l, "##") {
			d := unwiki(strings.TrimLeft(l, "# "))
			if d != "" && pos != "منابع" && pos != "منبع" && pos != "ریشه\u200cشناسی" {
				defs = append(defs, article.Def{Text: d})
			}
		}
	}
	flush()
}
