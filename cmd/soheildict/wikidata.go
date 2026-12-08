package main

import (
	"flag"
	"fmt"
	"maps"
	"path/filepath"
	"slices"

	"github.com/ardeshirj/soheildict/internal/source"
)

// wikidataStats counts, for each language SoheilDict reads lexemes of, the lexemes and those with a gloss in their
// own language and in English, and lists the works the Persian lexemes cite (P1343): numbers only.
func wikidataStats(args []string) error {
	fs := flag.NewFlagSet("wikidata-stats", flag.ExitOnError)
	fs.Parse(args)
	c, err := loadConfig(*configPath)
	if err != nil {
		return err
	}
	s, ok := c.Sources["wikidata"]
	if !ok {
		return fmt.Errorf("no source wikidata in %s", *configPath)
	}
	path := filepath.Join(*srcDir, s.File)
	if err := check(path, s.SHA256); err != nil {
		return err
	}
	codes := []string{"fa", "ar", "he", "ur", "en"}
	var qs []string
	for _, code := range codes {
		qs = append(qs, source.Languages[code]...)
	}
	type count struct{ lexemes, own, en, any, senses, ownSenses, enSenses, dehkhodaID int }
	counts := map[string]*count{}
	cited := map[string]int{}                 // Persian lexemes citing each work
	citedBy := map[string]int{}               // of those, with a Persian gloss
	lemmaLangs := map[string]map[string]int{} // a lemma's language code -> the lexemes' language items
	err = source.WikidataLexemes(path, append(qs, codes...), func(l *source.Lexeme) {
		for code := range l.Lemmas {
			if slices.Contains(codes, code) {
				if lemmaLangs[code] == nil {
					lemmaLangs[code] = map[string]int{}
				}
				lemmaLangs[code][l.Language]++
			}
		}
		code := ""
		for _, c := range codes {
			if l.Of(c) {
				code = c
				break
			}
		}
		if code == "" {
			return
		}
		n := counts[code]
		if n == nil {
			n = &count{}
			counts[code] = n
		}
		n.lexemes++
		own, en, glossed := false, false, false
		for _, s := range l.Senses {
			n.senses++
			if s.Glosses[code].Value != "" {
				own = true
				n.ownSenses++
			}
			if s.Glosses["en"].Value != "" {
				en = true
				n.enSenses++
			}
			if len(s.Glosses) > 0 {
				glossed = true
			}
		}
		if glossed {
			n.any++
		}
		if own {
			n.own++
		}
		if en {
			n.en++
		}
		if len(l.Claims["P11328"]) > 0 {
			n.dehkhodaID++
		}
		if code == "fa" {
			for _, w := range dedupe(l.DescribedBy()) {
				cited[w]++
				if own {
					citedBy[w]++
				}
			}
		}
	})
	if err != nil {
		return err
	}
	fmt.Printf("%s (%s)\n", s.Name, s.Version)
	fmt.Println("lang  lexemes  with a gloss  own-language gloss  English gloss  senses  own-language glosses  English glosses  Dehkhoda ID")
	for _, code := range codes {
		n := counts[code]
		if n == nil {
			n = &count{}
		}
		fmt.Printf("%-4s  %7d  %12d  %18d  %13d  %6d  %20d  %15d  %11d\n", code, n.lexemes, n.any, n.own, n.en, n.senses,
			n.ownSenses, n.enSenses, n.dehkhodaID)
	}
	fmt.Println("\nlexemes with a lemma in each language code, by the lexeme's language item (the top three)")
	for _, code := range codes {
		items := slices.Collect(maps.Keys(lemmaLangs[code]))
		slices.SortFunc(items, func(a, b string) int { return lemmaLangs[code][b] - lemmaLangs[code][a] })
		fmt.Printf("  %-4s", code)
		for i, q := range items {
			if i < 3 {
				fmt.Printf("  %s %d", q, lemmaLangs[code][q])
			}
		}
		fmt.Println()
	}
	var works []string
	for w := range cited {
		works = append(works, w)
	}
	slices.SortFunc(works, func(a, b string) int { return cited[b] - cited[a] })
	fmt.Println("\nworks the Persian lexemes cite (P1343): lexemes, of which with a Persian gloss")
	for _, w := range works {
		fmt.Printf("  %-12s %7d %7d\n", w, cited[w], citedBy[w])
	}
	return nil
}
