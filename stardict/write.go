package stardict

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"

	"github.com/ianlewis/go-dictzip"
)

// Builder collects a dictionary's headwords, articles and other forms, then writes its files.
type Builder struct {
	Info     Info
	articles map[string][]byte
	syns     map[string]map[string]bool // form -> headwords
}

// NewBuilder starts a dictionary.
func NewBuilder(info Info) *Builder {
	return &Builder{Info: info, articles: map[string][]byte{}, syns: map[string]map[string]bool{}}
}

// Add puts a headword in with its article; a headword added again has the new article appended to its first.
// Headwords may not be empty or contain a NUL.
func (b *Builder) Add(headword string, article []byte) {
	b.articles[headword] = append(b.articles[headword], article...)
}

// Has reports whether a headword is in.
func (b *Builder) Has(headword string) bool { _, ok := b.articles[headword]; return ok }

// AddForm puts in another form of a headword (the .syn): looking it up finds the headword's article. A form equal to
// its headword, or for a headword not added, is left out when written.
func (b *Builder) AddForm(form, headword string) {
	if form == headword || form == "" {
		return
	}
	if b.syns[form] == nil {
		b.syns[form] = map[string]bool{}
	}
	b.syns[form][headword] = true
}

// Len is the number of headwords.
func (b *Builder) Len() int { return len(b.articles) }

// Write writes dir/name.ifo, .idx, .syn (when there are other forms) and .dict.dz, and returns the Info as written.
func (b *Builder) Write(dir, name string) (Info, error) {
	info := b.Info
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return info, err
	}
	base := filepath.Join(dir, name)
	words := make([]string, 0, len(b.articles))
	for w := range b.articles {
		if w == "" || slices.Contains([]byte(w), 0) {
			return info, fmt.Errorf("headword %q: empty or with a NUL", w)
		}
		words = append(words, w)
	}
	slices.SortFunc(words, Compare)
	index := make(map[string]uint32, len(words))

	// the articles, in the .idx's order
	dz, err := os.Create(base + ".dict.dz")
	if err != nil {
		return info, err
	}
	defer dz.Close()
	zw, err := dictzip.NewWriterLevel(dz, dictzip.BestCompression, dictzip.DefaultChunkSize)
	if err != nil {
		return info, err
	}
	idx := newFile(base + ".idx")
	var off uint64
	for i, w := range words {
		a := b.articles[w]
		if off+uint64(len(a)) > math.MaxUint32 {
			return info, fmt.Errorf("%s: over 4 GB of articles", name)
		}
		if _, err := zw.Write(a); err != nil {
			return info, err
		}
		idx.word(w)
		idx.u32(uint32(off))
		idx.u32(uint32(len(a)))
		off += uint64(len(a))
		index[w] = uint32(i)
	}
	if err := zw.Close(); err != nil {
		return info, err
	}
	if err := dz.Close(); err != nil {
		return info, err
	}
	if info.IdxFileSize, err = idx.close(); err != nil {
		return info, err
	}
	info.WordCount = len(words)

	// the other forms, each pointing at its headwords, in the same order
	type syn struct {
		form string
		to   uint32
	}
	var syns []syn
	for f, hs := range b.syns {
		for h := range hs {
			if i, ok := index[h]; ok && f != h {
				syns = append(syns, syn{f, i})
			}
		}
	}
	slices.SortFunc(syns, func(x, y syn) int {
		if c := Compare(x.form, y.form); c != 0 {
			return c
		}
		return int(x.to) - int(y.to)
	})
	os.Remove(base + ".syn")
	if len(syns) > 0 {
		s := newFile(base + ".syn")
		for _, x := range syns {
			s.word(x.form)
			s.u32(x.to)
		}
		if _, err := s.close(); err != nil {
			return info, err
		}
	}
	info.SynWordCount = len(syns)
	return info, os.WriteFile(base+".ifo", []byte(info.ifo()), 0o644)
}

// file writes a .idx or .syn: words, each ended by a NUL, followed by big-endian numbers.
type file struct {
	f   *os.File
	w   *bufio.Writer
	n   int
	err error
}

func newFile(path string) *file {
	f, err := os.Create(path)
	return &file{f: f, w: bufio.NewWriter(f), err: err}
}

func (f *file) word(s string) {
	if f.err == nil {
		_, f.err = f.w.WriteString(s + "\x00")
		f.n += len(s) + 1
	}
}

func (f *file) u32(v uint32) {
	if f.err == nil {
		f.err = binary.Write(f.w, binary.BigEndian, v)
		f.n += 4
	}
}

func (f *file) close() (int, error) {
	if f.err != nil {
		return 0, f.err
	}
	if err := f.w.Flush(); err != nil {
		return 0, err
	}
	return f.n, f.f.Close()
}
