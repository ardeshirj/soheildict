package source

import (
	"archive/zip"
	"encoding/json"
	"io"
	"slices"
	"strings"

	"github.com/ardeshirj/soheildict/internal/article"
)

// OEWN reads Open English WordNet's JSON release (a zip of entries-*.json, the lemmas and their senses, and the
// synset files, each synset's definitions, examples and members). A lemma's meanings under each part of speech are
// its senses' synsets: the definition, up to four other members as synonyms, the first example.
func OEWN(path string, each func(Entry)) error {
	z, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer z.Close()
	type sense struct {
		Synset string `json:"synset"`
	}
	type synset struct {
		Definition []string          `json:"definition"`
		Example    []json.RawMessage `json:"example"`
		Members    []string          `json:"members"`
	}
	entries := map[string]map[string]struct {
		Sense []sense `json:"sense"`
	}{}
	synsets := map[string]synset{}
	for _, f := range z.File {
		if !strings.HasSuffix(f.Name, ".json") || f.Name == "frames.json" { // frames: verbs' sentence frames
			continue
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		b, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			return err
		}
		if strings.HasPrefix(f.Name, "entries") {
			err = json.Unmarshal(b, &entries)
		} else {
			err = json.Unmarshal(b, &synsets)
		}
		if err != nil {
			return err
		}
	}
	pos := map[string]string{"n": "noun", "v": "verb", "a": "adjective", "s": "adjective", "r": "adverb"}
	lemmas := make([]string, 0, len(entries))
	for l := range entries {
		lemmas = append(lemmas, l)
	}
	slices.SortFunc(lemmas, func(a, b string) int {
		if c := strings.Compare(strings.ToLower(a), strings.ToLower(b)); c != 0 {
			return c
		}
		return strings.Compare(a, b)
	})
	for _, lemma := range lemmas {
		ps := make([]string, 0, len(entries[lemma]))
		for p := range entries[lemma] {
			ps = append(ps, p)
		}
		slices.Sort(ps)
		for _, p := range ps {
			var defs []article.Def
			for _, s := range entries[lemma][p].Sense {
				ss := synsets[s.Synset]
				d := strings.Join(ss.Definition, "; ")
				var syn []string
				for _, m := range ss.Members {
					if m != lemma && len(syn) < 4 {
						syn = append(syn, m)
					}
				}
				if len(syn) > 0 {
					d += " (" + strings.Join(syn, ", ") + ")"
				}
				def := article.Def{Text: d}
				if len(ss.Example) > 0 {
					def.Example = example(ss.Example[0])
				}
				if strings.TrimSpace(d) != "" {
					defs = append(defs, def)
				}
			}
			name := pos[p]
			if name == "" {
				name = p
			}
			if len(defs) > 0 {
				each(Entry{Word: lemma, Group: article.Group{POS: name, Defs: defs}, POS: posOf(name)})
			}
		}
	}
	return nil
}

// example is an example as a string, or as an object with its text and its source.
func example(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var o struct {
		Text string `json:"text"`
	}
	json.Unmarshal(raw, &o)
	return o.Text
}
