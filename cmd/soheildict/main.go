// Command soheildict makes SoheilDict's dictionaries from their sources (sources.yaml), and measures them.
//
//	soheildict fetch                    the sources into out/src, each checked against its sha256
//	soheildict build [-moein] [NAME...] the dictionaries into out/dict/NAME/ (StarDict)
//	soheildict coverage BOOK.epub ...   how many of each book's words each Farsi dictionary finds
//	soheildict lookup DICT.ifo WORD ... a word's articles, as a reader would find them
//	soheildict dist -version X.Y.Z      the release's files in out/dist: a zip per dictionary, its .sha256, and
//	                                    dictionaries.json
//
// Run in Docker from the repository's root: make lists the commands.
package main

import (
	"flag"
	"fmt"
	"os"
	"slices"

	"gopkg.in/yaml.v3"
)

// Config is sources.yaml.
type Config struct {
	Sources      map[string]Source `yaml:"sources"`
	Dictionaries []Dictionary      `yaml:"dictionaries"`
}

// Source is a source pinned, and how an article names it, by the language of the article's meanings.
type Source struct {
	Name, Version, URL, File, SHA256 string
	Reader                           string // the reader: oewn, kaikki, fawiktionary, wikidata, tsv; by default the source's own name
	Label                            map[string]string
}

// Dictionary is one dictionary to make, from one or more sources: each article gives each source's meanings in the
// order the sources are listed, each naming its source.
type Dictionary struct {
	Name, Title, Lang, License, Credit, Website string
	Sources                                     []string
	Moein                                       bool
	// Fill: the later sources' meanings only for the words the first source lacks (their forms for every word), so
	// an article stays the first source's when it has the word.
	Fill bool
}

// Leaves reports a dictionary that leaves out entries citing Moein's dictionary (and the synonyms and antonyms
// book): one made from a source that marks them, without moein: true.
func (d Dictionary) Leaves() bool {
	return !d.Moein && (slices.Contains(d.Sources, "fawiktionary") || slices.Contains(d.Sources, "wikidata"))
}

func loadConfig(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c Config
	if err := yaml.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for _, d := range c.Dictionaries {
		if len(d.Sources) == 0 {
			return nil, fmt.Errorf("%s: dictionary %s: no sources", path, d.Name)
		}
		for _, n := range d.Sources {
			if _, ok := c.Sources[n]; !ok {
				return nil, fmt.Errorf("%s: dictionary %s: no source %q", path, d.Name, n)
			}
		}
	}
	return &c, nil
}

var (
	configPath = flag.String("config", "sources.yaml", "the sources and dictionaries")
	srcDir     = flag.String("src", "out/src", "where the sources are downloaded")
	dictDir    = flag.String("dict", "out/dict", "where the dictionaries are written")
)

func main() {
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: soheildict [-config sources.yaml] [-src out/src] [-dict out/dict] fetch | build | coverage | lookup | dist ...")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}
	cmd, args := flag.Arg(0), flag.Args()[1:]
	var err error
	switch cmd {
	case "fetch":
		err = fetch(args)
	case "build":
		err = build(args)
	case "coverage":
		err = coverage(args)
	case "lookup":
		err = lookup(args)
	case "dist":
		err = dist(args)
	case "wikidata-stats":
		err = wikidataStats(args)
	default:
		flag.Usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "soheildict:", err)
		os.Exit(1)
	}
}
