package stardict

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCompare(t *testing.T) {
	// ASCII case ignored first, then bytes; a prefix before the longer word; Farsi by its bytes
	in := []string{"b", "B", "a", "Ab", "ab", "آب", "ا", "اب", "a-b", "z"}
	slices.SortFunc(in, Compare)
	want := []string{"a", "a-b", "Ab", "ab", "B", "b", "z", "آب", "ا", "اب"}
	if !slices.Equal(in, want) {
		t.Errorf("sorted %q, want %q", in, want)
	}
}

func build(t *testing.T, dir string) Info {
	t.Helper()
	b := NewBuilder(Info{Name: "Test", Type: "h", Lang: "fa-fa", License: "CC-BY-SA-4.0", Credit: "Someone"})
	b.Add("کتاب", []byte("<p>book</p>"))
	b.Add("Apple", []byte("<p>apple</p>"))
	b.Add("apple", []byte("<p>an apple</p>"))
	b.Add("خانه", []byte("<p>house</p>"))
	b.Add("خانه", []byte("<p>home</p>"))
	b.AddForm("کتاب\u200cها", "کتاب")
	b.AddForm("کتابها", "کتاب")
	b.AddForm("کتاب", "کتاب")   // its own headword: left out
	b.AddForm("نیست", "هست")    // no such headword: left out
	b.AddForm("Apple", "apple") // another headword's word: both found
	// a big article, to cross dictzip's chunks
	b.Add("بلند", []byte(strings.Repeat("<p>long</p>", 20000)))
	info, err := b.Write(dir, "test")
	if err != nil {
		t.Fatal(err)
	}
	return info
}

func TestWriteRead(t *testing.T) {
	dir := t.TempDir()
	info := build(t, dir)
	if info.WordCount != 5 || info.SynWordCount != 3 {
		t.Errorf("counts %d, %d", info.WordCount, info.SynWordCount)
	}
	d, err := Open(filepath.Join(dir, "test.ifo"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if d.Info.Name != "Test" || d.Info.Lang != "fa-fa" || d.Info.License != "CC-BY-SA-4.0" || d.Info.WordCount != 5 {
		t.Errorf("info %+v", d.Info)
	}
	for i := 1; i < d.Len(); i++ {
		if Compare(d.Headword(i-1), d.Headword(i)) >= 0 {
			t.Errorf("%q before %q", d.Headword(i-1), d.Headword(i))
		}
	}
	for w, want := range map[string]string{
		"کتاب":         "<p>book</p>",
		"کتاب\u200cها": "<p>book</p>",
		"کتابها":       "<p>book</p>",
		"خانه":         "<p>house</p><p>home</p>",
		"apple":        "<p>an apple</p>",
		"Apple":        "<p>apple</p>|<p>an apple</p>",
		"بلند":         strings.Repeat("<p>long</p>", 20000),
		"نیست":         "",
		"کتابی":        "",
	} {
		as, err := d.Lookup(w)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, a := range as {
			got = append(got, string(a))
		}
		if strings.Join(got, "|") != want {
			t.Errorf("Lookup(%q) = %.60q, want %.60q", w, strings.Join(got, "|"), want)
		}
	}
}

func TestSameEveryTime(t *testing.T) {
	sum := func() string {
		dir := t.TempDir()
		build(t, dir)
		h := sha256.New()
		for _, ext := range []string{".ifo", ".idx", ".syn", ".dict.dz"} {
			b, err := os.ReadFile(filepath.Join(dir, "test"+ext))
			if err != nil {
				t.Fatal(err)
			}
			h.Write(b)
		}
		return fmt.Sprintf("%x", h.Sum(nil))
	}
	if a, b := sum(), sum(); a != b {
		t.Error("two builds differ")
	}
}
