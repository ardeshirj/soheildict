// Package stardict writes and reads StarDict dictionaries: a .ifo (what the dictionary is), a .idx (its headwords,
// sorted, each pointing at its article), a .syn (other forms, each pointing at a headword) and a .dict.dz (the
// articles, compressed in chunks with dictzip so one can be read from the middle). The format:
// huzheng001/stardict-3, dict/doc/StarDictFileFormat.
//
// Only what SoheilDict uses: version 3.0.0, 32-bit offsets, articles of one type (sametypesequence).
package stardict

import (
	"bytes"
	"strconv"
	"strings"
)

// Compare is StarDict's order for the .idx and .syn (stardict_strcmp): ASCII letters' case ignored, then bytes.
func Compare(a, b string) int {
	for i := 0; i < len(a) && i < len(b); i++ {
		x, y := lower(a[i]), lower(b[i])
		if x != y {
			return int(x) - int(y)
		}
	}
	if len(a) != len(b) {
		return len(a) - len(b)
	}
	return strings.Compare(a, b)
}

func compareBytes(a, b []byte) int {
	for i := 0; i < len(a) && i < len(b); i++ {
		x, y := lower(a[i]), lower(b[i])
		if x != y {
			return int(x) - int(y)
		}
	}
	if len(a) != len(b) {
		return len(a) - len(b)
	}
	return bytes.Compare(a, b)
}

func lower(c byte) byte {
	if 'A' <= c && c <= 'Z' {
		return c + 32
	}
	return c
}

// Info is a dictionary's .ifo: StarDict's own fields, and SoheilDict's (Lang, License, Credit), which other readers
// ignore.
type Info struct {
	Name        string // bookname
	Author      string
	Website     string
	Description string // one line; StarDict shows <br> as a line break
	Date        string // YYYY.MM.DD, StarDict's own format
	Type        string // sametypesequence: h for HTML

	// SoheilDict's own lines: lang=fa-en (the words' language, then the articles'), license= (SPDX, or the names of
	// the licences), credit= (whom to credit, as the licence asks).
	Lang    string
	License string
	Credit  string

	// Set by Write and Open.
	WordCount, SynWordCount, IdxFileSize int
}

// ifo is the file's text, its lines in a fixed order.
func (i Info) ifo() string {
	var b strings.Builder
	b.WriteString("StarDict's dict ifo file\nversion=3.0.0\n")
	line := func(k, v string) {
		if v != "" {
			b.WriteString(k + "=" + strings.ReplaceAll(v, "\n", "<br>") + "\n")
		}
	}
	line("bookname", i.Name)
	line("wordcount", itoa(i.WordCount))
	if i.SynWordCount > 0 {
		line("synwordcount", itoa(i.SynWordCount))
	}
	line("idxfilesize", itoa(i.IdxFileSize))
	line("author", i.Author)
	line("website", i.Website)
	line("description", i.Description)
	line("date", i.Date)
	line("sametypesequence", i.Type)
	line("lang", i.Lang)
	line("license", i.License)
	line("credit", i.Credit)
	return b.String()
}

func parseInfo(s string) Info {
	var i Info
	for _, l := range strings.Split(s, "\n") {
		k, v, ok := strings.Cut(strings.TrimRight(l, "\r"), "=")
		if !ok {
			continue
		}
		switch k {
		case "bookname":
			i.Name = v
		case "author":
			i.Author = v
		case "website":
			i.Website = v
		case "description":
			i.Description = v
		case "date":
			i.Date = v
		case "sametypesequence":
			i.Type = v
		case "lang":
			i.Lang = v
		case "license":
			i.License = v
		case "credit":
			i.Credit = v
		case "wordcount":
			i.WordCount = atoi(v)
		case "synwordcount":
			i.SynWordCount = atoi(v)
		case "idxfilesize":
			i.IdxFileSize = atoi(v)
		}
	}
	return i
}

func itoa(n int) string { return strconv.Itoa(n) }

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }
