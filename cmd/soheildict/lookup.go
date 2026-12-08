package main

import (
	"fmt"

	"github.com/ardeshirj/soheildict/farsi"
	"github.com/ardeshirj/soheildict/stardict"
)

// lookup prints a word's articles from one dictionary, as a reader would find them: the word as written (normalised),
// then, if that finds nothing, its forms from farsi.Candidates in order, stopping at the first that is found.
func lookup(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("lookup DICT.ifo WORD ...")
	}
	d, err := stardict.Open(args[0])
	if err != nil {
		return err
	}
	defer d.Close()
	fmt.Printf("%s: %d headwords, %d other forms\n", d.Info.Name, d.Len(), d.Forms())
	for _, w := range args[1:] {
		found := false
		for _, c := range farsi.Candidates(farsi.Normalize(w)) {
			hs := d.Find(c.Word)
			if len(hs) == 0 {
				continue
			}
			for _, h := range hs {
				a, err := d.Article(h)
				if err != nil {
					return err
				}
				fmt.Printf("\n%s (%s, as %s): %s\n%s\n", w, c.Level, c.Word, d.Headword(h), a)
			}
			found = true
			break
		}
		if !found {
			fmt.Printf("\n%s: not found\n", w)
		}
	}
	return nil
}
