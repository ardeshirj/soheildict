package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ardeshirj/soheildict/stardict"
)

// Listed is a dictionary as dictionaries.json lists it: what FarsiEPUB's dictionaries.json is made from (its URLs and
// signatures are FarsiEPUB's to add).
type Listed struct {
	Name      string `json:"name"`
	Title     string `json:"title"`
	Lang      string `json:"lang"`
	License   string `json:"license"`
	Credit    string `json:"credit"`
	Source    string `json:"source"`
	Version   string `json:"version"`
	File      string `json:"file"`
	Size      int64  `json:"size"`
	SHA256    string `json:"sha256"`
	Headwords int    `json:"headwords"`
	Forms     int    `json:"forms"`
}

// dist packs each built dictionary for a release, in out/dist: NAME.zip (the folder NAME/ with its StarDict files and
// a README.txt of its source, licence and credit), NAME.zip.sha256, and dictionaries.json listing them. -sources also
// writes the sources archive (sourcesArchive), a release asset of its own, not listed in dictionaries.json.
func dist(args []string) error {
	fs := flag.NewFlagSet("dist", flag.ExitOnError)
	version := fs.String("version", "", "the release's version, X.Y.Z")
	out := fs.String("out", "out/dist", "where the release's files go")
	withSources := fs.Bool("sources", false, "also the sources archive, "+sourcesArchive)
	fs.Parse(args)
	if *version == "" {
		return fmt.Errorf("dist -version X.Y.Z")
	}
	c, err := loadConfig(*configPath)
	if err != nil {
		return err
	}
	os.RemoveAll(*out)
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	var list []Listed
	for _, d := range c.Dictionaries {
		dir := filepath.Join(*dictDir, d.Name)
		dict, err := stardict.Open(filepath.Join(dir, d.Name+".ifo"))
		if err != nil {
			return fmt.Errorf("%s: %w (run make dictionaries)", d.Name, err)
		}
		dict.Close()
		var from []string
		for _, n := range d.Sources {
			s := c.Sources[n]
			from = append(from, fmt.Sprintf("%s, %s (%s)", s.Name, s.Version, s.URL))
		}
		readme := fmt.Sprintf("%s\n\nA StarDict dictionary (%s), from SoheilDict %s: https://github.com/ardeshirj/soheildict\n\n"+
			"Made from: %s.\nCredit: %s.\nLicence: %s.\n\n"+
			"Changed from the source: converted to StarDict; headwords normalised (Arabic yeh and kaf as Persian, short "+
			"vowels dropped); markup removed; the meanings of each word gathered in one article.\n",
			d.Title, d.Lang, *version, strings.Join(from, "; "), d.Credit, d.License)
		if d.Leaves() {
			readme += "Entries naming Moein's, Dehkhoda's or Amid's dictionary (or the comprehensive dictionary of " +
				"Persian synonyms and antonyms) as their source are left out.\n"
		}
		zipPath := filepath.Join(*out, d.Name+".zip")
		if err := pack(zipPath, d.Name, dir, readme); err != nil {
			return err
		}
		h, err := sum(zipPath)
		if err != nil {
			return err
		}
		if err := os.WriteFile(zipPath+".sha256", []byte(h+"  "+d.Name+".zip\n"), 0o644); err != nil {
			return err
		}
		st, _ := os.Stat(zipPath)
		list = append(list, Listed{Name: d.Name, Title: d.Title, Lang: d.Lang, License: d.License, Credit: d.Credit,
			Source: strings.Join(from, "; "), Version: *version, File: d.Name + ".zip", Size: st.Size(), SHA256: h,
			Headwords: dict.Info.WordCount, Forms: dict.Info.SynWordCount})
		fmt.Printf("%s.zip: %.1f MB, sha256 %s\n", d.Name, float64(st.Size())/1e6, h)
	}
	b, err := json.MarshalIndent(map[string]any{"version": *version, "dictionaries": list}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(*out, "dictionaries.json"), append(b, '\n'), 0o644); err != nil {
		return err
	}
	if *withSources {
		return packSources(c, filepath.Join(*out, sourcesArchive), *version)
	}
	return nil
}

// sourcesArchive is the release asset holding the release's sources as sources.yaml pinned them, so a release can be
// made again once its sources are gone from where they came from (Wikimedia keeps a dump some weeks, kaikki.org only
// its latest extraction): fetch takes a source from it when its own address fails.
const sourcesArchive = "soheildict-sources.tar.gz"

// packSources writes the sources archive: SOURCES.txt (each source's version, address, licence by dictionary, sha256),
// then each source file the dictionaries are made from, as fetched, gzipped (kaikki.org's are plain JSON: a GitHub
// release asset is at most 2 GiB), and its .sha256.
func packSources(c *Config, path, version string) error {
	var names []string
	for _, d := range c.Dictionaries {
		for _, n := range d.Sources {
			if !slices.Contains(names, n) {
				names = append(names, n)
			}
		}
	}
	slices.Sort(names)
	list := fmt.Sprintf("The sources of SoheilDict %s's dictionaries (https://github.com/ardeshirj/soheildict), as "+
		"sources.yaml pinned them: each file unchanged, under its own licence (each dictionary's README.txt).\n", version)
	for _, n := range names {
		s := c.Sources[n]
		list += fmt.Sprintf("\n%s: %s\n  %s, %s\n  sha256 %s\n", s.File, s.Name, s.Version, s.URL, s.SHA256)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	gz := gzip.NewWriter(f)
	t := tar.NewWriter(gz)
	when := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := t.WriteHeader(&tar.Header{Name: "SOURCES.txt", Mode: 0o644, Size: int64(len(list)), ModTime: when}); err != nil {
		return err
	}
	if _, err := io.WriteString(t, list); err != nil {
		return err
	}
	for _, n := range names {
		s := c.Sources[n]
		src := filepath.Join(*srcDir, s.File)
		if err := check(src, s.SHA256); err != nil {
			return fmt.Errorf("%s: %w", n, err)
		}
		r, err := os.Open(src)
		if err != nil {
			return err
		}
		st, _ := r.Stat()
		err = t.WriteHeader(&tar.Header{Name: s.File, Mode: 0o644, Size: st.Size(), ModTime: when})
		if err == nil {
			_, err = io.Copy(t, r)
		}
		r.Close()
		if err != nil {
			return err
		}
	}
	if err := t.Close(); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	h, err := sum(path)
	if err != nil {
		return err
	}
	st, _ := os.Stat(path)
	fmt.Printf("%s: %.0f MB, sha256 %s\n", sourcesArchive, float64(st.Size())/1e6, h)
	return os.WriteFile(path+".sha256", []byte(h+"  "+sourcesArchive+"\n"), 0o644)
}

// pack writes a zip of a dictionary's folder, the same bytes every time (fixed dates, a fixed order).
func pack(path, name, dir, readme string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	z := zip.NewWriter(f)
	when := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	add := func(n string, r io.Reader, method uint16) error {
		w, err := z.CreateHeader(&zip.FileHeader{Name: name + "/" + n, Method: method, Modified: when})
		if err != nil {
			return err
		}
		_, err = io.Copy(w, r)
		return err
	}
	for _, ext := range []string{".ifo", ".idx", ".syn", ".dict.dz"} {
		p := filepath.Join(dir, name+ext)
		in, err := os.Open(p)
		if os.IsNotExist(err) && ext == ".syn" {
			continue
		}
		if err != nil {
			return err
		}
		method := zip.Deflate
		if ext == ".dict.dz" {
			method = zip.Store // already compressed
		}
		err = add(name+ext, in, method)
		in.Close()
		if err != nil {
			return err
		}
	}
	if err := add("README.txt", strings.NewReader(readme), zip.Deflate); err != nil {
		return err
	}
	if err := z.Close(); err != nil {
		return err
	}
	return f.Close()
}
