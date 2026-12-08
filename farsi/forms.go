package farsi

import "strings"

// Level is how far a word was taken apart to give a form to look up.
type Level int

const (
	// Exact is the word as written (normalised).
	Exact Level = iota
	// Joined is the word without its zero-width non-joiner, or its first part (کتاب\u200cها: کتابها, کتاب).
	Joined
	// Affixes is the word without an attached ending or a verb prefix, a verb as its infinitive (رفتند: رفتن). A
	// ceiling more than a guarantee: a stripped word can match another headword by chance.
	Affixes
)

func (l Level) String() string {
	switch l {
	case Exact:
		return "exact"
	case Joined:
		return "zwnj"
	case Affixes:
		return "affixes"
	}
	return "?"
}

// Candidate is a form to look a word up by, and how far the word was taken apart to give it.
type Candidate struct {
	Word  string
	Level Level
}

// suffixes are the attached endings Candidates takes off a word, longest first: the plural (ها, ان, گان), the
// indefinite and the ezafe (ی, ای), the possessives (ام, ات, اش, مان, تان, شان), the comparative and superlative
// (تر, ترین), a verb's person (م, ی, د, یم, ید, ند) and "is" (است, ست).
var suffixes = longestFirst("ها", "های", "هایی", "هایم", "هایت", "هایش", "هایمان", "هایتان", "هایشان", "ان", "گان",
	"یان", "ی", "ای", "یی", "ام", "ات", "اش", "مان", "تان", "شان", "م", "ت", "ش", "تر", "ترین", "یم", "ید", "ند", "د",
	"ست", "است", "ستی", "یش", "یت")

// prefixes are a verb's prefixes: the continuous (می), its negative (نمی), the subjunctive and imperative (ب), the
// negative (ن); and بی ("without"), which makes adjectives.
var prefixes = []string{"نمی", "می", "ن", "ب", "بی"}

// persons are a verb's endings by person, and none (the third person singular of the past).
var persons = []string{"م", "ی", "د", "یم", "ید", "ند", ""}

// Candidates gives the forms to look a word up by, in the order to try them: the word itself (Exact), then without
// its zero-width non-joiner (Joined), then without its endings and prefixes (Affixes), a verb also as its infinitive
// (the past stem with ن, or a present stem with دن or یدن: رفت, رفتن; خور, خوردن; رس, رسیدن). Each form once, at
// its first level. The word is taken as Normalize gives it.
func Candidates(w string) []Candidate {
	var out []Candidate
	seen := map[string]bool{}
	add := func(l Level, f string) {
		if f != "" && !seen[f] {
			seen[f] = true
			out = append(out, Candidate{f, l})
		}
	}
	add(Exact, w)
	if strings.Contains(w, ZWNJ) {
		add(Joined, strings.ReplaceAll(w, ZWNJ, ""))
		add(Joined, strings.SplitN(w, ZWNJ, 2)[0])
	}
	bases := []string{w}
	if j := strings.ReplaceAll(w, ZWNJ, ""); j != w {
		bases = append(bases, j)
	}
	for _, base := range bases {
		n := runes(base)
		for _, s := range suffixes {
			if strings.HasSuffix(base, s) && n-runes(s) >= 2 {
				stem := strings.TrimRight(strings.TrimSuffix(base, s), ZWNJ)
				add(Affixes, stem)
				if strings.HasSuffix(stem, "گ") { // بندگان: بنده
					add(Affixes, strings.TrimSuffix(stem, "گ")+"ه")
				}
			}
		}
		for _, p := range prefixes {
			if !strings.HasPrefix(base, p) || n-runes(p) < 2 {
				continue
			}
			v := strings.TrimLeft(strings.TrimPrefix(base, p), ZWNJ)
			for _, e := range persons {
				if !strings.HasSuffix(v, e) {
					continue
				}
				st := strings.TrimSuffix(v, e)
				if runes(st) >= 2 {
					add(Affixes, st+"ن")   // a past stem: رفت, رفتن
					add(Affixes, st+"دن")  // a present stem: خور, خوردن
					add(Affixes, st+"یدن") // رس, رسیدن
					add(Affixes, st)
				}
			}
		}
		for _, e := range []string{"م", "ی", "یم", "ید", "ند"} { // a past verb without a prefix: رفتم, رفتن
			if st := strings.TrimSuffix(base, e); st != base && n-runes(e) >= 2 && endsInTD(st) {
				add(Affixes, st+"ن")
			}
		}
		if endsInTD(base) && n >= 3 { // رفت: رفتن
			add(Affixes, base+"ن")
		}
	}
	return out
}

func endsInTD(s string) bool { return strings.HasSuffix(s, "ت") || strings.HasSuffix(s, "د") }

// POS is a headword's part of speech, as far as Inflections needs it.
type POS int

const (
	Other POS = iota
	Noun
	Adjective
	Verb
)

// Inflections gives a headword's common written forms, for a dictionary's .syn: a reader that looks a word up only
// as written (KOReader, GoldenDict) then finds کتاب\u200cها under کتاب. A noun: its plural with ها (کتاب\u200cها, کتاب\u200cهای,
// joined and with the non-joiner) and with the indefinite or ezafe ی (کتابی; after a vowel ای or یی). An adjective:
// also its comparative and superlative (بزرگ\u200cتر, بزرگ\u200cترین). A verb (its infinitive): its past by person, with
// می and نمی (with the non-joiner and joined) and without (رفتم, می\u200cرفتم, نرفتم), and for a verb in یدن its present too (می\u200cرسم, برسد). Each form
// once, never the headword itself; nothing for a phrase (a space in it).
func Inflections(headword string, pos POS) []string {
	w := Normalize(headword)
	if w == "" || strings.Contains(w, " ") {
		return nil
	}
	var out []string
	seen := map[string]bool{w: true}
	add := func(f string) {
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	// a part attached with the non-joiner and joined; after a letter that never joins the next, joined only
	attach := func(stem, part string) {
		if !nonJoining(stem) {
			add(stem + ZWNJ + part)
		}
		add(stem + part)
	}
	switch pos {
	case Noun, Adjective:
		for _, s := range []string{"ها", "های"} {
			attach(w, s)
		}
		switch {
		case strings.HasSuffix(w, "ه"):
			add(w + ZWNJ + "ای")
			add(w + "ای")
		case strings.HasSuffix(w, "ا") || strings.HasSuffix(w, "و"):
			add(w + "یی")
		case !strings.HasSuffix(w, "ی"):
			add(w + "ی")
		}
		if pos == Adjective {
			for _, s := range []string{"تر", "ترین"} {
				attach(w, s)
			}
		}
	case Verb:
		past, ok := strings.CutSuffix(w, "ن")
		if !ok || !endsInTD(past) || runes(past) < 2 {
			return out
		}
		for _, e := range []string{"م", "ی", "", "یم", "ید", "ند"} { // the past: رفتم, رفتی, رفت ...
			add(past + e)
			add("ن" + past + e)
			for _, m := range []string{"می" + ZWNJ, "می", "نمی" + ZWNJ, "نمی"} {
				add(m + past + e)
			}
		}
		if present, ok := strings.CutSuffix(w, "یدن"); ok && runes(present) >= 2 {
			for _, e := range []string{"م", "ی", "د", "یم", "ید", "ند"} {
				for _, m := range []string{"می" + ZWNJ, "می", "نمی" + ZWNJ, "نمی"} {
					add(m + present + e)
				}
				add("ب" + present + e)
				add("ن" + present + e)
			}
		}
	}
	return out
}

// nonJoining reports a word ending in a letter that never joins the next (ا آ د ذ ر ز ژ و): کتاب\u200cها and کتابها are
// both written, but after these letters the non-joiner changes nothing on the page and is rarely typed (درها).
func nonJoining(w string) bool {
	for _, c := range []string{"ا", "آ", "د", "ذ", "ر", "ز", "ژ", "و"} {
		if strings.HasSuffix(w, c) {
			return true
		}
	}
	return false
}

func longestFirst(ss ...string) []string {
	out := make([]string, 0, len(ss))
	for _, s := range ss {
		i := len(out)
		for i > 0 && runes(out[i-1]) < runes(s) {
			i--
		}
		out = append(out[:i], append([]string{s}, out[i:]...)...)
	}
	return out
}
