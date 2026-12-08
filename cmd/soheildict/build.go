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
	for _, d := range c.Dictionaries {
		if fs.NArg() > 0 && !slices.Contains(fs.Args(), d.Name) {
			continue
		}
		todo := []Dictionary{d}
		if *moein && d.Source == "fawiktionary" && !d.Moein {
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
	s := c.Sources[d.Source]
	path := filepath.Join(*srcDir, s.File)
	if err := check(path, s.SHA256); err != nil {
		return fmt.Errorf("%w: run make fetch", err)
	}
	fa := strings.HasPrefix(d.Lang, "fa-")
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
		if slices.Contains(e.Named, "Moein") && !d.Moein {
			leave("naming Moein", e.Word)
			return
		}
		k := key(e.Word)
		if k == "" || strings.ContainsRune(k, 0) {
			return
		}
		m := byKey[k]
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
	switch d.Source {
	case "oewn":
		if err := source.OEWN(path, add); err != nil {
			return err
		}
	case "kaikki":
		if err := source.Kaikki(path, add); err != nil {
			return err
		}
	case "fawiktionary":
		if err := source.FaWiktionary(path, add); err != nil {
			return err
		}
	default:
		return fmt.Errorf("no reader for source %q", d.Source)
	}

	desc := d.Title + ". " + d.Credit + ". Licence: " + d.License + "."
	if version != "" {
		desc += " SoheilDict " + version + ", from " + s.Name + ", " + s.Version + "."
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
