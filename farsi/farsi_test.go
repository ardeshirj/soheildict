package farsi

import (
	"slices"
	"testing"
)

func TestNormalize(t *testing.T) {
	for in, want := range map[string]string{
		"كتاب":              "کتاب",         // Arabic kaf
		"علي":               "علی",          // Arabic yeh
		"مُحَمَّد":          "محمد",         // short vowels and shadda
		"كـــتاب":           "کتاب",         // tatweel
		"  دو \u00a0 کلمه ": "دو کلمه",      // spaces trimmed, made one
		"\u200fسلام\u200e":  "سلام",         // marks of direction
		"کتاب\u200cها":      "کتاب\u200cها", // the non-joiner kept
		"مدرسة":             "مدرسه",        // teh marbuta
		"book":              "book",
	} {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWords(t *testing.T) {
	got := Words("و او، كتاب\u200cها را (۱۲) به\u200c خانه برد. x")
	want := []string{"و", "او", "کتاب\u200cها", "را", "به", "خانه", "برد"}
	if !slices.Equal(got, want) {
		t.Errorf("Words = %q, want %q", got, want)
	}
}

func level(w, form string) (Level, bool) {
	for _, c := range Candidates(w) {
		if c.Word == form {
			return c.Level, true
		}
	}
	return 0, false
}

func TestCandidates(t *testing.T) {
	for _, c := range []struct {
		word, form string
		level      Level
	}{
		{"کتاب", "کتاب", Exact},
		{"کتاب\u200cها", "کتابها", Joined},
		{"کتاب\u200cها", "کتاب", Joined},
		{"کتابهایشان", "کتاب", Affixes},
		{"بزرگترین", "بزرگ", Affixes},
		{"بندگان", "بنده", Affixes},
		{"می\u200cرفتند", "رفتن", Affixes},
		{"نمیخورد", "خوردن", Affixes},
		{"برسد", "رسیدن", Affixes},
		{"رفتیم", "رفتن", Affixes},
		{"گفت", "گفتن", Affixes},
	} {
		l, ok := level(c.word, c.form)
		if !ok || l != c.level {
			t.Errorf("Candidates(%q): %q at %v (found %v), want at %v", c.word, c.form, l, ok, c.level)
		}
	}
	// the word itself first, and each form once
	cs := Candidates("کتاب\u200cهایشان")
	if cs[0] != (Candidate{"کتاب\u200cهایشان", Exact}) {
		t.Errorf("first candidate %v", cs[0])
	}
	seen := map[string]bool{}
	for _, c := range cs {
		if seen[c.Word] {
			t.Errorf("%q twice", c.Word)
		}
		seen[c.Word] = true
	}
	// nothing shorter than two letters is tried
	for _, c := range Candidates("ها") {
		if runes(c.Word) < 2 {
			t.Errorf("Candidates(ها) gives %q", c.Word)
		}
	}
}

func TestInflections(t *testing.T) {
	has := func(head string, pos POS, forms ...string) {
		t.Helper()
		got := Inflections(head, pos)
		for _, f := range forms {
			if !slices.Contains(got, f) {
				t.Errorf("Inflections(%q) lacks %q: %q", head, f, got)
			}
		}
		if slices.Contains(got, Normalize(head)) {
			t.Errorf("Inflections(%q) has the headword", head)
		}
	}
	has("کتاب", Noun, "کتاب\u200cها", "کتابها", "کتاب\u200cهای", "کتابی")
	has("خانه", Noun, "خانه\u200cها", "خانه\u200cای", "خانه\u200cای")
	has("در", Noun, "درها")
	has("بزرگ", Adjective, "بزرگ\u200cتر", "بزرگترین")
	has("رفتن", Verb, "رفتم", "رفت", "می\u200cرفتند", "میرفتند", "نرفتیم", "نمی\u200cرفتی")
	has("رسیدن", Verb, "می\u200cرسم", "برسد", "نرسند", "رسیدیم")
	if got := Inflections("در", Noun); slices.Contains(got, "در\u200cها") {
		t.Errorf("در: no non-joiner after a letter that never joins: %q", got)
	}
	if got := Inflections("آب دادن", Verb); got != nil {
		t.Errorf("a phrase: %q", got)
	}
	if got := Inflections("کتاب", Other); got != nil {
		t.Errorf("Other: %q", got)
	}
	// every inflection of a headword is found again by taking it apart
	for _, h := range []struct {
		w string
		p POS
	}{{"کتاب", Noun}, {"بزرگ", Adjective}, {"رفتن", Verb}, {"رسیدن", Verb}} {
		for _, f := range Inflections(h.w, h.p) {
			if _, ok := level(f, h.w); !ok {
				t.Errorf("%q, a form of %q, is not taken back to it", f, h.w)
			}
		}
	}
}
