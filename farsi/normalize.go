// Package farsi takes Farsi words apart for a dictionary lookup: letters normalised as SoheilDict's headwords are,
// the forms to look a word up by (its zero-width non-joiner, endings and verb prefixes taken off, a verb brought to
// its infinitive), and the other way round, a headword's common forms (written into a dictionary's .syn).
//
// The rules are a first draft, measured on FarsiEPUB's books (README.md, "Coverage"). The package has no
// dependencies, and its API stays stable: ShamsaInk imports it.
package farsi

import (
	"strings"
	"unicode"
)

// ZWNJ is the zero-width non-joiner (U+200C), the half-space between a word's parts (کتاب\u200cها, می\u200cرود).
const ZWNJ = "\u200c"

// letters are the replacements Normalize makes, a letter at a time: Arabic forms to Persian ones; marks of direction
// dropped; a no-break space to a space.
var letters = map[rune]rune{
	'ي':      'ی', // ARABIC LETTER YEH
	'ى':      'ی', // ARABIC LETTER ALEF MAKSURA
	'ك':      'ک', // ARABIC LETTER KAF
	'ة':      'ه', // ARABIC LETTER TEH MARBUTA
	'\u200f': -1,  // RIGHT-TO-LEFT MARK
	'\u200e': -1,  // LEFT-TO-RIGHT MARK
	'\u00a0': ' ',
}

// dropped reports a mark Normalize removes: short vowels, tanwin, shadda, sukun and the other marks above and below
// (U+064B–U+065F), the superscript alef (U+0670), and the tatweel (U+0640) that stretches a word.
func dropped(r rune) bool {
	return (r >= 0x064b && r <= 0x0670) || r == 0x0640
}

// Normalize writes a word as SoheilDict's Farsi headwords are written, the form to look it up by: Arabic yeh, alef
// maksura and kaf as Persian ی and ک, teh marbuta as ه; short vowels, other marks and the tatweel dropped; marks of
// direction dropped; spaces trimmed and runs of them made one. The zero-width non-joiner is kept (Candidates tries
// the word without it).
func Normalize(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	space := false
	for _, r := range s {
		if to, ok := letters[r]; ok {
			if to < 0 {
				continue
			}
			r = to
		}
		if dropped(r) {
			continue
		}
		if unicode.IsSpace(r) {
			space = b.Len() > 0
			continue
		}
		if space {
			b.WriteByte(' ')
			space = false
		}
		b.WriteRune(r)
	}
	return b.String()
}

// IsLetter reports a letter of a Farsi word as SoheilDict reads a text into words: the Arabic script's letters as
// Farsi uses them (U+0621–U+063A, U+0641–U+064A, پ چ ژ ک گ ی), its marks (U+064B–U+0670, which Normalize drops) and
// the zero-width non-joiner. Anything else (a space, punctuation, a digit, the tatweel) ends a word.
func IsLetter(r rune) bool {
	switch {
	case r >= 0x0621 && r <= 0x063a, r >= 0x0641 && r <= 0x064a, r >= 0x064b && r <= 0x0670:
		return true
	}
	switch r {
	case 'پ', 'چ', 'ژ', 'ک', 'گ', 'ی', '\u200c':
		return true
	}
	return false
}

// Words splits a text into its Farsi words, each normalised (Normalize) and without a zero-width non-joiner at
// either end. Single letters are left out, but for و ("and").
func Words(text string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(text, func(r rune) bool { return !IsLetter(r) }) {
		w = strings.Trim(Normalize(w), ZWNJ)
		if runes(w) > 1 || w == "و" {
			out = append(out, w)
		}
	}
	return out
}

func runes(s string) int { return len([]rune(s)) }
