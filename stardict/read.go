package stardict

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/ianlewis/go-dictzip"
)

// Dict is a dictionary open for lookups: its .idx and .syn held in memory with where each entry starts, its articles
// read from the .dict.dz when looked up. The lookup ShamsaInk's reader/dict was made from (experiment 20), kept here
// to check what Write writes and to measure coverage.
type Dict struct {
	Info     Info
	idx, syn []byte
	words    []uint32 // where each .idx entry starts
	syns     []uint32 // where each .syn entry starts
	f        *os.File
	dz       *dictzip.Reader
}

// Open opens dir/name.ifo's dictionary (the path to the .ifo).
func Open(ifo string) (*Dict, error) {
	base := strings.TrimSuffix(ifo, ".ifo")
	text, err := os.ReadFile(ifo)
	if err != nil {
		return nil, err
	}
	d := &Dict{Info: parseInfo(string(text))}
	if strings.Contains(string(text), "\nidxoffsetbits=64") {
		return nil, fmt.Errorf("%s: 64-bit offsets not handled", ifo)
	}
	if d.idx, err = os.ReadFile(base + ".idx"); err != nil {
		return nil, err
	}
	d.words = starts(d.idx, 8) // word, NUL, offset u32, size u32
	if d.syn, err = os.ReadFile(base + ".syn"); err == nil {
		d.syns = starts(d.syn, 4) // word, NUL, index u32
	}
	if d.f, err = os.Open(base + ".dict.dz"); err != nil {
		return nil, err
	}
	if d.dz, err = dictzip.NewReader(d.f); err != nil {
		d.f.Close()
		return nil, err
	}
	return d, nil
}

// Close closes the .dict.dz.
func (d *Dict) Close() error { return d.f.Close() }

func starts(b []byte, tail int) []uint32 {
	var s []uint32
	for i := 0; i < len(b); {
		s = append(s, uint32(i))
		n := bytes.IndexByte(b[i:], 0)
		if n < 0 {
			break
		}
		i += n + 1 + tail
	}
	return s
}

func word(b []byte, at uint32) []byte { return b[at : at+uint32(bytes.IndexByte(b[at:], 0))] }

// Len is the number of headwords.
func (d *Dict) Len() int { return len(d.words) }

// Headword is the i-th headword in the .idx's order.
func (d *Dict) Headword(i int) string { return string(word(d.idx, d.words[i])) }

// Forms is the number of other forms (.syn entries).
func (d *Dict) Forms() int { return len(d.syns) }

// Form is the i-th other form and the index of its headword.
func (d *Dict) Form(i int) (string, int) {
	w := word(d.syn, d.syns[i])
	return string(w), int(binary.BigEndian.Uint32(d.syn[d.syns[i]+uint32(len(w))+1:]))
}

// Find returns the indexes of a word's headwords: the word itself, or one of its other forms, exactly as written.
func (d *Dict) Find(w string) []int {
	q := []byte(w)
	var hits []int
	i, _ := slices.BinarySearchFunc(d.words, q, func(at uint32, q []byte) int { return compareBytes(word(d.idx, at), q) })
	for ; i < len(d.words) && bytes.Equal(word(d.idx, d.words[i]), q); i++ {
		hits = append(hits, i)
	}
	j, _ := slices.BinarySearchFunc(d.syns, q, func(at uint32, q []byte) int { return compareBytes(word(d.syn, at), q) })
	for ; j < len(d.syns) && bytes.Equal(word(d.syn, d.syns[j]), q); j++ {
		at := d.syns[j] + uint32(len(q)) + 1
		if h := int(binary.BigEndian.Uint32(d.syn[at:])); !slices.Contains(hits, h) {
			hits = append(hits, h)
		}
	}
	return hits
}

// Article reads the i-th headword's article.
func (d *Dict) Article(i int) ([]byte, error) {
	at := d.words[i]
	at += uint32(bytes.IndexByte(d.idx[at:], 0)) + 1
	off, size := binary.BigEndian.Uint32(d.idx[at:]), binary.BigEndian.Uint32(d.idx[at+4:])
	b := make([]byte, size)
	if _, err := d.dz.ReadAt(b, int64(off)); err != nil {
		return nil, err
	}
	return b, nil
}

// Lookup returns the articles of a word, found as Find finds it.
func (d *Dict) Lookup(w string) ([][]byte, error) {
	var out [][]byte
	for _, h := range d.Find(w) {
		a, err := d.Article(h)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, nil
}
