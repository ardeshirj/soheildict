# SoheilDict

Open Farsi and English dictionaries, made so Farsi words are actually found, released as plain StarDict files any
reader can use (KOReader, GoldenDict, ShamsaInk).

*Soheil* (سهیل) is Canopus, the bright star of the southern sky in Persian poetry. In code: `soheildict`.

This repository holds everything needed to **make** the dictionaries, never the made files: they are attached to
each [release](https://github.com/ardeshirj/soheildict/releases), one zip per dictionary.

> **Note:** This project was designed and written by **Claude Opus 5.5** (Anthropic) in
> [Claude Code](https://claude.com/claude-code). See [Credits](#credits).

## The dictionaries

| dictionary | words, articles' language | source | licence | headwords | other forms (`.syn`) | zip |
|---|---|---|---|---|---|---|
| `soheildict-fa-fa` | Persian, in Persian | the Persian Wiktionary, dump of 2026-12-01 | CC BY-SA 4.0 | 46,278 | 59,725 | 2.9 MB |
| `soheildict-fa-en` | Persian, in English | the English Wiktionary's Persian entries, as wiktextract extracted them (kaikki.org) | CC BY-SA 4.0 | 17,518 | 115,341 | 0.9 MB |
| `soheildict-en-en` | English, in English | Open English WordNet, 2025 edition | CC BY 4.0, and the WordNet 3.0 licence | 128,009 | – | 7.8 MB |

Each zip holds a folder with the four StarDict files (`.ifo`, `.idx`, `.syn`, `.dict.dz`) and a `README.txt` of its
source, licence and credit. Put the folder where your reader keeps dictionaries (KOReader: `koreader/data/dict/`).

**Farsi headwords are normalised:** Arabic ي ى ك as Persian ی ک, ة as ه, short vowels, other marks and the tatweel
dropped. The form as the source wrote it, when different, is in the `.syn`.

**And found in their common forms:** each Farsi headword's common inflections are in the `.syn`, so a reader that
looks a word up only as written finds کتاب under کتاب‌ها: a noun's plural with ها (with the non-joiner and joined)
and with the indefinite or ezafe ی; an adjective's comparative and superlative; a verb's past by person with می and
نمی and without, and the present of verbs in یدن. The English Wiktionary's own forms of a word (plurals, other
spellings) are there too. A reader that takes words apart itself (ShamsaInk, with the `farsi` package below) finds
more.

### The `.ifo`'s own lines

Besides StarDict's fields, each `.ifo` has three lines other readers ignore: `lang=fa-en` (the words' language, then
the articles'), `license=` and `credit=`. The description repeats the credit and licence for readers that show it.

## Articles

Every article is small, plain HTML (`sametypesequence=h`), the same in every dictionary. These classes are the
contract: a reader may style them or pick parts out of them, and they change only in a new middle version
(CHANGELOG.md).

```html
<div dir="rtl">                      <!-- only when the articles are in Persian -->
  <p class="pos">اسم</p>             <!-- a part of speech, as the source names it; one group of meanings follows -->
  <ol class="senses">                <!-- the meanings, in the source's order -->
    <li>a meaning <span class="example">an example of its use</span></li>
  </ol>
  <p class="source">فرهنگستان زبان و ادب فارسی</p>   <!-- the work the meanings are from, when the source names one -->
  <!-- the next group: pos, senses, source -->
</div>
```

| class | element | what |
|---|---|---|
| `pos` | `p` | the part of speech of the group that follows (noun, verb; اسم, صفت), as the source writes it |
| `senses` | `ol` | the group's meanings, each an `li` |
| `example` | `span`, in an `li` | an example of the meaning's use (en-en) |
| `source` | `p`, after a group | the work the group is from, when the source names one: the Persian Wiktionary's entries from the Academy of Persian Language and Literature |

## Sources

Free sources only, each pinned in `sources.yaml` by its version or dump date and the sha256 of the file:

- **Open English WordNet** 2025 (en-en): CC BY 4.0, built on Princeton WordNet 3.0 (the WordNet 3.0 licence).
- **The English Wiktionary's Persian entries** (fa-en), as [wiktextract](https://github.com/tatuylonen/wiktextract)
  extracted them ([kaikki.org](https://kaikki.org/dictionary/Persian/)): CC BY-SA 4.0. Persian-script entries only.
- **The Persian Wiktionary** (fa-fa), from its dump: CC BY-SA 4.0. Our own extraction (kaikki.org does not extract
  this edition): each article's Persian section, its definitions under each heading.

**Moein's dictionary: left out, for now.** About a third of the Persian Wiktionary's entries name Moein's dictionary
(فرهنگ معین) as their source, and they are its common words: 29,678 headwords. Moein died in 1971; Wikisource reads
Iran's copyright law as leaving the works of authors who died before September 1980 in the public domain there, but
the editions in print are revised by their publishers and other countries' terms differ. Until that is decided they
are left out (`moein: false` in `sources.yaml`; `make dictionaries MOEIN=1` makes `soheildict-fa-fa-moein` beside it,
to compare). Entries naming Dehkhoda's or Amid's dictionary are always left out (213 headwords), and nothing is taken
from Dehkhoda, Amid, Vajehyab, Abadis or other copies of them: they are not openly licensed.

## Coverage of FarsiEPUB's books

How many of a book's words each Farsi dictionary finds (`make coverage`): words found / distinct words found, by how
far a word is taken apart first (`farsi.Candidates`): **as written** (normalised; the headwords and the `.syn`, what
KOReader or GoldenDict find), then also **without its zero-width non-joiner**, then also **without its endings and
prefixes**, a verb as its infinitive (what ShamsaInk finds). The last is a ceiling: a stripped word can match another
headword by chance.

| book | words | fa-fa as written | fa-fa taken apart | fa-en as written | fa-en taken apart | fa-fa with Moein, taken apart |
|---|---|---|---|---|---|---|
| Buried Alive (Hedayat) | 23,564 | 22.8% / 12.1% | 36.0% / 26.0% | 84.6% / 62.7% | 93.9% / 83.9% | 87.6% / 82.7% |
| Three Drops of Blood (Hedayat) | 33,045 | 23.5% / 12.1% | 36.0% / 26.4% | 85.6% / 64.3% | 93.4% / 83.1% | 87.8% / 84.3% |
| Charand-o-Parand (Dehkhoda) | 33,786 | 24.3% / 10.6% | 36.0% / 24.8% | 81.2% / 54.0% | 89.6% / 74.7% | 85.0% / 78.0% |
| Golestan (Saadi) | 41,855 | 23.7% / 8.8% | 35.2% / 22.4% | 80.9% / 47.8% | 90.2% / 71.9% | 85.7% / 77.9% |
| Thought | 15,452 | 21.1% / 11.2% | 36.1% / 29.7% | 85.5% / 65.1% | 94.9% / 88.7% | 88.0% / 87.6% |

- **fa-en is the Farsi dictionary that finds the books' words** (89–95% taken apart, 81–86% as written); fa-fa without
  Moein's entries finds a third, mostly the Academy's technical terms.
- **The forms in the `.syn` help a reader that looks words up as written:** fa-en 3–5 points more than without them,
  fa-fa 2–3 (with Moein's entries, 6–10); taking words apart still finds more.
- These reproduce ShamsaInk's experiment 20 (its `NOTES.md`), which measured the same sources: built as it did
  (without the inflections), fa-fa with Moein's entries finds 63.8–68.6% of the words as written and 84.6–87.7% taken
  apart (the experiment: 64.1–69.2% and 85.4–88.3%; the difference is the Dehkhoda and Amid entries, now left out).
  fa-fa without Moein finds more than the experiment's 32%: it took an entry using the word معین ("fixed") in a
  definition for Moein's.

## The `farsi` package

`github.com/ardeshirj/soheildict/farsi`: Farsi words taken apart for a lookup, with no dependencies and a stable API
(ShamsaInk imports it).

| | |
|---|---|
| `Normalize(s)` | a word as the headwords are written |
| `Words(text)` | a text's Farsi words, normalised |
| `Candidates(w)` | the forms to look a word up by, in order, each with its `Level`: `Exact`, `Joined` (without the non-joiner), `Affixes` (endings ها ی ام ان تر ... and verb prefixes می نمی ب ن taken off, a verb to its infinitive) |
| `Inflections(headword, pos)` | a headword's common forms (`Noun`, `Adjective`, `Verb`), for a `.syn` |

The rules are a first draft, measured above; a change to them is measured with `make coverage` before it is kept.

## Building

You need [Docker](https://docs.docker.com/get-docker/); everything runs in Go's image.

```bash
make dictionaries     # the sources into out/src (checked against sources.yaml), the dictionaries into out/dict
make coverage         # the table above, from FarsiEPUB's books (BOOKS=a folder of NAME/NAME.epub; local only)
make lookup D=fa-en W="کتاب‌ها"   # a word, as a reader finds it
make check            # gofmt, go vet, the tests (what CI runs)
make dist V=0.1.0     # the release's files in out/dist
```

`make` lists every command. Releases: CHANGELOG.md, "Versions and releases".

**A release's files:** a zip per dictionary, its `.sha256`, and `dictionaries.json`, which lists each dictionary
(name, title, languages, licence, credit, source, file, size, sha256, headwords, forms): what FarsiEPUB's own list,
from which ShamsaInk downloads them, is made from.

### Layout

| | |
|---|---|
| `sources.yaml` | the sources, pinned, and the dictionaries made from them |
| `cmd/soheildict` | the command: `fetch`, `build`, `coverage`, `lookup`, `dist` |
| `farsi/` | Farsi word forms (above) |
| `stardict/` | StarDict's files, written and read (its order: ASCII case ignored, then bytes) |
| `internal/source/` | each source read into entries |
| `internal/article/` | the articles' HTML (above) |
| `tools/release` | tags and GitHub Releases |

## Credits

- **Code and design:** written by Claude Opus 5.5 (Anthropic) using Claude Code, with the project maintainer making
  the decisions.
- **The dictionaries' words** are their sources' contributors': [Open English WordNet](https://en-word.net/) (John P.
  McCrae and its contributors, on Princeton WordNet), the contributors to the
  [English](https://en.wiktionary.org/) and [Persian](https://fa.wiktionary.org/) Wiktionaries,
  [wiktextract](https://github.com/tatuylonen/wiktextract) by Tatu Ylonen, and the
  [Academy of Persian Language and Literature](https://apll.ir/), whose approved terms the Persian Wiktionary carries.
- **Built on:** [go-dictzip](https://github.com/ianlewis/go-dictzip) by Ian Lewis (Apache-2.0) for the `.dict.dz`.
  Checked with [PyGlossary](https://github.com/ilius/pyglossary) and [sdcv](https://dushistov.github.io/sdcv/)
  (KOReader's lookup), never shipped.

## Licence

The code: Apache-2.0 (`LICENSE`, `NOTICE`). The dictionaries: each its source's licence (above); those from the
Wiktionaries are shared under CC BY-SA 4.0, as their sources are.
