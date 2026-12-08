package source

import (
	"slices"
	"strings"
	"testing"

	"github.com/ardeshirj/soheildict/farsi"
	"github.com/ardeshirj/soheildict/internal/article"
)

func TestUnwiki(t *testing.T) {
	for in, want := range map[string]string{
		"[[کتاب]] و [[دفتر|دفترها]].":          "کتاب و دفترها",
		"'''واژه''' {{الگو|x}}<ref>منبع</ref>": "واژه",
		"[[پرونده:x.png|40px]]اسم":             "اسم",
		"a &amp; b <!-- note -->":              "a & b",
	} {
		if got := unwiki(in); got != want {
			t.Errorf("unwiki(%q) = %q, want %q", in, got, want)
		}
	}
}

// A made-up page: an Academy term whose definition uses معین ("fixed") is not Moein's.
const academy = `== فارسی ==
=== اسم ===
# مدتی [[معین]] از زمان
#: مثالی
* {{یادکرد-فرهنگستان}}
[[رده:واژگان مصوب فرهنگستان زبان و ادب فارسی]]
== عربی ==
# کلمه دیگر`

const moein = `== فارسی ==
=== صفت ===
# نیکو
# زیبا
=== منابع ===
# فهرست
* فرهنگ معین`

func entries(title, text string) []Entry {
	var out []Entry
	page(title, text, func(e Entry) { out = append(out, e) })
	return out
}

func TestPage(t *testing.T) {
	es := entries("زمان\u200cبازه", academy)
	if len(es) != 1 {
		t.Fatalf("%d entries", len(es))
	}
	e := es[0]
	if e.Group.POS != "اسم" || e.POS != farsi.Noun || !slices.Equal(e.Group.Defs, []article.Def{{Text: "مدتی معین از زمان"}}) {
		t.Errorf("entry %+v", e)
	}
	if slices.Contains(e.Named, "Moein") || !slices.Contains(e.Named, "Academy") {
		t.Errorf("named %q: the Academy's, not Moein's", e.Named)
	}
	es = entries("خوب", moein)
	if len(es) != 1 || !slices.Contains(es[0].Named, "Moein") || es[0].POS != farsi.Adjective || len(es[0].Group.Defs) != 2 {
		t.Errorf("Moein's entry: %+v", es)
	}
	if es[0].Group.Source != "فرهنگ معین" {
		t.Errorf("source %q", es[0].Group.Source)
	}
	if es := entries("x", "== عربی ==\n# y"); len(es) != 0 {
		t.Errorf("no Persian section: %+v", es)
	}
}

func TestArticle(t *testing.T) {
	got := article.HTML([]article.Group{{POS: "noun", Defs: []article.Def{{Text: "a <b>", Example: "x"}}, Source: "s"}}, true)
	want := `<div dir="rtl"><p class="pos">noun</p><ol class="senses"><li>a &lt;b&gt; <span class="example">x</span></li></ol><p class="source">s</p></div>`
	if got != want {
		t.Errorf("HTML:\n%s\nwant\n%s", got, want)
	}
}

// Made-up lexemes as the dump writes them, one a line: a Persian noun citing the Academy, one citing Moein's
// dictionary, one under New Persian, one with no gloss, an Arabic one and an Urdu one filed under Hindustani.
const lexemes = `[
{"id":"L1","language":"Q9168","lexicalCategory":"Q1084","lemmas":{"fa":{"language":"fa","value":"کتاب"}},"claims":{"P1343":[{"mainsnak":{"datavalue":{"value":{"id":"Q115665905"}}}}]},"forms":[{"representations":{"fa":{"language":"fa","value":"کتابها"}}}],"senses":[{"id":"L1-S1","glosses":{"fa":{"language":"fa","value":"نوشته"},"en":{"language":"en","value":"book"}}}]},
{"id":"L2","language":"Q9168","lexicalCategory":"Q34698","lemmas":{"fa":{"language":"fa","value":"خوب"}},"claims":{"P1343":[{"mainsnak":{"datavalue":{"value":{"id":"Q3462918"}}}}],"P11328":[{"mainsnak":{"datavalue":{"value":"1"}}}]},"senses":[{"id":"L2-S1","glosses":{"fa":{"language":"fa","value":"نیک"}}}]},
{"id":"L3","language":"Q56356571","lexicalCategory":"Q24905","lemmas":{"fa":{"language":"fa","value":"رفتن"}},"senses":[{"id":"L3-S1","glosses":{"en":{"language":"en","value":"to go"}}}]},
{"id":"L4","language":"Q9168","lexicalCategory":"Q1084","lemmas":{"fa":{"language":"fa","value":"بی"}},"senses":[]},
{"id":"L5","language":"Q13955","lexicalCategory":"Q1084","lemmas":{"ar":{"language":"ar","value":"كتاب"}},"senses":[{"id":"L5-S1","glosses":{"en":{"language":"en","value":"book"}}}]},
{"id":"L6","language":"Q11051","lexicalCategory":"Q1084","lemmas":{"ur":{"language":"ur","value":"کتاب"},"hi":{"language":"hi","value":"किताब"}},"senses":[{"id":"L6-S1","glosses":{"en":{"language":"en","value":"book"}}}]}
]
`

func readTest(t *testing.T, lang, glossLang string) []Entry {
	t.Helper()
	var es []Entry
	if err := readLexemes(strings.NewReader(lexemes), Languages[lang], wikidataEntries(lang, glossLang, func(e Entry) {
		es = append(es, e)
	})); err != nil {
		t.Fatal(err)
	}
	return es
}

func TestWikidata(t *testing.T) {
	fa := readTest(t, "fa", "fa")
	if len(fa) != 2 || fa[0].Word != "کتاب" || fa[1].Word != "خوب" {
		t.Fatalf("Persian glossed in Persian: %+v", fa)
	}
	if g := fa[0].Group; g.POS != "اسم" || g.Defs[0].Text != "نوشته" || g.Source != "فرهنگستان زبان و ادب فارسی" {
		t.Errorf("group %+v", g)
	}
	if !slices.Equal(fa[0].Forms, []string{"کتابها"}) || fa[0].POS != farsi.Noun {
		t.Errorf("forms %v, pos %v", fa[0].Forms, fa[0].POS)
	}
	if !slices.Equal(fa[1].Named, []string{"Moein"}) {
		t.Errorf("named %v, want Moein (a Dehkhoda ID leaves nothing out)", fa[1].Named)
	}
	en := readTest(t, "fa", "en")
	if len(en) != 2 || en[1].Word != "رفتن" || en[1].Group.POS != "verb" || en[1].POS != farsi.Verb {
		t.Errorf("Persian glossed in English, New Persian included: %+v", en)
	}
	if ur := readTest(t, "ur", "en"); len(ur) != 1 || ur[0].Word != "کتاب" {
		t.Errorf("Urdu, filed under Hindustani: %+v", ur)
	}
}
