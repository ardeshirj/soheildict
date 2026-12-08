package main

import (
	"archive/zip"
	"flag"
	"fmt"
	"html"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ardeshirj/soheildict/farsi"
	"github.com/ardeshirj/soheildict/stardict"
)

// coverage prints, for each book, how many of its Farsi words each Farsi dictionary in out/dict finds, at each level
// of farsi.Candidates: as written (the headwords and the .syn), without the non-joiner, without endings and
// prefixes. Numbers only: the words themselves are the book's text, never printed. -missing writes the words not
// found by -of, most frequent first, to a local file (never committed).
func coverage(args []string) error {
	fs := flag.NewFlagSet("coverage", flag.ExitOnError)
	missing := fs.String("missing", "", "write the words -of does not find to this HTML file (local only)")
	of := fs.String("of", "soheildict-fa-fa", "the dictionary -missing is about")
	langFlag := fs.String("lang", "fa", "the books' language: fa, or en (English books, the en- dictionaries)")
	fs.Parse(args)
	en := *langFlag == "en"
	if fs.NArg() == 0 {
		return fmt.Errorf("coverage BOOK.epub ...")
	}
	type dict struct {
		name string
		d    *stardict.Dict
	}
	ifos, _ := filepath.Glob(filepath.Join(*dictDir, "*", "*.ifo"))
	var dicts []dict
	for _, p := range ifos {
		d, err := stardict.Open(p)
		if err != nil {
			return err
		}
		defer d.Close()
		if strings.HasPrefix(d.Info.Lang, *langFlag+"-") {
			dicts = append(dicts, dict{strings.TrimSuffix(filepath.Base(p), ".ifo"), d})
		}
	}
	slices.SortFunc(dicts, func(a, b dict) int { return strings.Compare(a.name, b.name) })
	if len(dicts) == 0 {
		return fmt.Errorf("no %s- dictionary in %s: run make dictionaries", *langFlag, *dictDir)
	}
	candidates, names := farsi.Candidates, "exact, zwnj, affixes"
	if en {
		candidates, names = englishCandidates, "as written, lower case"
	}
	var miss strings.Builder
	levels := []farsi.Level{farsi.Exact, farsi.Joined, farsi.Affixes}
	if en {
		levels = levels[:2]
	}
	fmt.Printf("%s: words found / distinct words found, by level (%s)\n", *dictDir, names)
	for _, book := range fs.Args() {
		count, err := bookWords(book, en)
		if err != nil {
			return fmt.Errorf("%s: %w", book, err)
		}
		tokens := 0
		words := make([]string, 0, len(count))
		for w, n := range count {
			tokens += n
			words = append(words, w)
		}
		slices.SortFunc(words, func(a, b string) int {
			if count[a] != count[b] {
				return count[b] - count[a]
			}
			return strings.Compare(a, b)
		})
		fmt.Printf("\n%s: %d words, %d distinct\n", strings.TrimSuffix(filepath.Base(book), ".epub"), tokens, len(count))
		for _, dd := range dicts {
			d := dd.d
			at := map[string]farsi.Level{} // word -> the level it is first found at
			for _, w := range words {
				for _, c := range candidates(w) {
					if len(d.Find(c.Word)) > 0 {
						at[w] = c.Level
						break
					}
				}
			}
			row := fmt.Sprintf("  %-40s", dd.name)
			for _, l := range levels {
				t, n := 0, 0
				for w, fl := range at {
					if fl <= l {
						t += count[w]
						n++
					}
				}
				name := l.String()
				if en {
					name = []string{"written", "lower"}[l]
				}
				row += fmt.Sprintf("  %s %5.1f%% / %5.1f%%", name, 100*float64(t)/float64(tokens), 100*float64(n)/float64(len(count)))
			}
			fmt.Println(row)
			if dd.name == *of && *missing != "" {
				fmt.Fprintf(&miss, "<h2 dir=ltr>%s: the 300 most frequent words %s does not find</h2><ol>",
					html.EscapeString(filepath.Base(book)), html.EscapeString(dd.name))
				k := 0
				for _, w := range words {
					if _, ok := at[w]; !ok && k < 300 {
						fmt.Fprintf(&miss, "<li>%s <small>(%d)</small></li>", html.EscapeString(w), count[w])
						k++
					}
				}
				miss.WriteString("</ol>")
			}
		}
	}
	if *missing != "" {
		return os.WriteFile(*missing, []byte(`<!DOCTYPE html><meta charset="utf-8"><title>Not found</title>`+
			`<body dir="rtl" style="font:18px Vazirmatn,Tahoma,sans-serif;columns:4">`+miss.String()), 0o644)
	}
	return nil
}

var (
	headRe = regexp.MustCompile(`(?s)<head.*?</head>`)
	tagRe  = regexp.MustCompile(`<[^>]+>`)
	pageRe = regexp.MustCompile(`\.x?html?$`)
)

var englishRe = regexp.MustCompile(`[A-Za-z]+(?:['’][A-Za-z]+)*`)

// englishCandidates are an English word as written, then in lower case (a capital at a sentence's start), at the
// first two levels.
func englishCandidates(w string) []farsi.Candidate {
	c := []farsi.Candidate{{Word: w, Level: farsi.Exact}}
	if l := strings.ToLower(w); l != w {
		c = append(c, farsi.Candidate{Word: l, Level: farsi.Joined})
	}
	return c
}

// bookWords counts an EPUB's Farsi words (farsi.Words) in its (X)HTML files, or its English words when en.
func bookWords(path string, en bool) (map[string]int, error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer z.Close()
	count := map[string]int{}
	for _, f := range z.File {
		if !pageRe.MatchString(f.Name) {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			return nil, err
		}
		t := headRe.ReplaceAllString(string(b), " ")
		t = html.UnescapeString(tagRe.ReplaceAllString(t, " "))
		words := farsi.Words(t)
		if en {
			words = englishRe.FindAllString(strings.ReplaceAll(t, "’", "'"), -1)
		}
		for _, w := range words {
			count[w]++
		}
	}
	return count, nil
}
