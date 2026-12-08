package main

import (
	"flag"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ardeshirj/soheildict/farsi"
	"github.com/ardeshirj/soheildict/internal/article"
	"github.com/ardeshirj/soheildict/internal/source"
	"github.com/ardeshirj/soheildict/stardict"
)

// build makes each dictionary (or those named) from its source into out/dict/NAME/NAME.{ifo,idx,syn,dict.dz}.
func build(args []string) error {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	moein := fs.Bool("moein", false, "also make each dictionary that leaves Moein's entries out with them in, as NAME-moein")
	inflect := fs.Bool("inflections", true, "write the Farsi headwords' common forms into the .syn (false: as experiment 20)")
	version := fs.String("version", "", "the version, in each .ifo's description")
	date := fs.String("date", "", "the date, YYYY.MM.DD, in each .ifo")
	fs.Parse(args)
	c, err := loadConfig(*configPath)
	if err != nil {
		return err
	}
	// Wikidata's dump, read once for every dictionary made from it
	wd := map[string][]string{} // the dump's path -> the languages read from it
	wdSum := map[string]string{}
	for _, d := range c.Dictionaries {
		if fs.NArg() > 0 && !slices.Contains(fs.Args(), d.Name) {
			continue
		}
		lang, _, _ := strings.Cut(d.Lang, "-")
		for _, n := range d.Sources {
			if s := c.Sources[n]; s.Reader == "wikidata" || (s.Reader == "" && n == "wikidata") {
				p := filepath.Join(*srcDir, s.File)
				wdSum[p] = s.SHA256
				if !slices.Contains(wd[p], lang) {
					wd[p] = append(wd[p], lang)
				}
			}
		}
	}
	for p, langs := range wd {
		if err := check(p, wdSum[p]); err != nil {
			return fmt.Errorf("%w: run make fetch", err)
		}
		if len(langs) > 0 {
			if err := source.PreloadWikidata(p, langs); err != nil {
				return err
			}
		}
	}
	for _, d := range c.Dictionaries {
		if fs.NArg() > 0 && !slices.Contains(fs.Args(), d.Name) {
			continue
		}
		todo := []Dictionary{d}
		if *moein && d.Leaves() {
			m := d
			m.Name, m.Moein = d.Name+"-moein", true
			m.Title = strings.TrimSuffix(d.Title, ")") + ", with Moein's entries)"
			todo = append(todo, m)
		}
		for _, d := range todo {
			if err := make1(c, d, *inflect, *version, *date); err != nil {
				return fmt.Errorf("%s: %w", d.Name, err)
			}
		}
	}
	return nil
}

func make1(c *Config, d Dictionary, inflect bool, version, date string) error {
	for _, n := range d.Sources {
		s := c.Sources[n]
		if err := check(filepath.Join(*srcDir, s.File), s.SHA256); err != nil {
			return fmt.Errorf("%w: run make fetch", err)
		}
	}
	fa := strings.HasPrefix(d.Lang, "fa-")
	lang, glossLang, _ := strings.Cut(d.Lang, "-")
	key := strings.TrimSpace
	if fa {
		key = farsi.Normalize
	}

	// the source's entries, merged by headword in the order first seen
	type merged struct {
		groups []article.Group
		pos    []farsi.POS
		forms  []string // as written, and the source's own other forms
	}
	byKey := map[string]*merged{}
	var order []string
	firstHas := map[string]bool{}        // with d.Fill: the headwords the first source gives
	formsOnly := false                   // with d.Fill, from the second source on: a word the first has takes only its forms
	left := map[string]map[string]bool{} // why -> headwords left out
	leave := func(why, w string) {
		if left[why] == nil {
			left[why] = map[string]bool{}
		}
		left[why][w] = true
	}
	add := func(e source.Entry) {
		if slices.Contains(e.Named, "Dehkhoda") || slices.Contains(e.Named, "Amid") {
			leave("naming Dehkhoda or Amid", e.Word)
			return
		}
		if (slices.Contains(e.Named, "Moein") || slices.Contains(e.Named, "Synonyms")) && !d.Moein {
			leave("naming Moein", e.Word)
			return
		}
		k := key(e.Word)
		if k == "" || strings.ContainsRune(k, 0) {
			return
		}
		m := byKey[k]
		if formsOnly && firstHas[k] {
			m.forms = append(m.forms, strings.TrimSpace(e.Word))
			m.forms = append(m.forms, e.Forms...)
			return
		}
		if m == nil {
			m = &merged{}
			byKey[k] = m
			order = append(order, k)
		}
		m.groups = append(m.groups, e.Group)
		m.pos = append(m.pos, e.POS)
		m.forms = append(m.forms, strings.TrimSpace(e.Word))
		m.forms = append(m.forms, e.Forms...)
	}
	var from []string
	for i, n := range d.Sources {
		s := c.Sources[n]
		path := filepath.Join(*srcDir, s.File)
		if d.Fill && i == 1 {
			for _, k := range order {
				firstHas[k] = true
			}
			formsOnly = true
		}
		from = append(from, s.Name+", "+s.Version)
		// each meaning names its source, and the work the source took it from when it says (the Academy)
		label := s.Label[glossLang]
		sep := ", "
		if glossLang == "fa" {
			sep = "، "
		}
		labelled := func(e source.Entry) {
			if label != "" {
				e.Group.Source = strings.Join(slices.DeleteFunc([]string{label, e.Group.Source},
					func(x string) bool { return x == "" }), sep)
			}
			add(e)
		}
		var err error
		reader := s.Reader
		if reader == "" {
			reader = n
		}
		switch reader {
		case "oewn":
			err = source.OEWN(path, labelled)
		case "kaikki":
			err = source.Kaikki(path, lang, labelled)
		case "fawiktionary":
			err = source.FaWiktionary(path, labelled)
		case "wikidata":
			err = source.Wikidata(path, lang, glossLang, labelled)
		case "tsv":
			err = source.TSV(path, labelled)
		default:
			err = fmt.Errorf("no reader %q for source %q", reader, n)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", n, err)
		}
	}

	desc := d.Title + ". " + d.Credit + ". Licence: " + d.License + "."
	if version != "" {
		desc += " SoheilDict " + version + ", from " + strings.Join(from, "; ") + "."
	}
	b := stardict.NewBuilder(stardict.Info{Name: d.Title, Website: d.Website, Description: desc, Date: date,
		Type: "h", Lang: d.Lang, License: d.License, Credit: d.Credit, Author: "SoheilDict"})
	for _, k := range order {
		m := byKey[k]
		b.Add(k, []byte(article.HTML(m.groups, strings.HasSuffix(d.Lang, "-fa"))))
		for _, f := range m.forms {
			if fa {
				// a form as written and as normalised: a reader may look a word up either way
				b.AddForm(f, k)
				f = farsi.Normalize(f)
			}
			b.AddForm(f, k)
		}
		if fa && inflect {
			for _, p := range dedupe(m.pos) {
				for _, f := range farsi.Inflections(k, p) {
					b.AddForm(f, k)
				}
			}
		}
	}
	info, err := b.Write(filepath.Join(*dictDir, d.Name), d.Name)
	if err != nil {
		return err
	}
	fmt.Printf("%s: %d headwords, %d other forms in .syn", d.Name, info.WordCount, info.SynWordCount)
	for _, why := range []string{"naming Moein", "naming Dehkhoda or Amid"} {
		if n := len(left[why]); n > 0 {
			fmt.Printf("; %d words' entries %s left out", n, why)
		}
	}
	fmt.Println()
	return nil
}

func dedupe[T comparable](xs []T) []T {
	var out []T
	for _, x := range xs {
		if !slices.Contains(out, x) {
			out = append(out, x)
		}
	}
	return out
}
