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

	"gopkg.in/yaml.v3"
)

// Config is sources.yaml.
type Config struct {
	Sources      map[string]Source `yaml:"sources"`
	Dictionaries []Dictionary      `yaml:"dictionaries"`
}

// Source is a source pinned.
type Source struct {
	Name, Version, URL, File, SHA256 string
}

// Dictionary is one dictionary to make, from one source.
type Dictionary struct {
	Name, Source, Title, Lang, License, Credit, Website string
	Moein                                               bool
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
		if _, ok := c.Sources[d.Source]; !ok {
			return nil, fmt.Errorf("%s: dictionary %s: no source %q", path, d.Name, d.Source)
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
	default:
		flag.Usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "soheildict:", err)
		os.Exit(1)
	}
}
