package source

import (
	"slices"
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
