# SoheilDict

Open Farsi and English dictionaries, made so a book's words are actually found, as plain StarDict files any reader
can use (KOReader, GoldenDict, ShamsaInk). *Soheil* (سهیل) is Canopus, the bright star of Persian poetry.

This repository makes the dictionaries; the made files are on the [releases](https://github.com/ardeshirj/soheildict/releases)
page, one zip per dictionary. Unzip it where your reader keeps dictionaries (KOReader: `koreader/data/dict/`).

> **Note:** designed and written by **Claude Opus 5.5** (Anthropic) in [Claude Code](https://claude.com/claude-code).
> See [Credits](#credits).

## The dictionaries

| dictionary | sources, in order | licence | headwords | zip | a book's words found |
|---|---|---|---|---|---|
| `soheildict-fa-fa` (Persian, in Persian) | Persian Wiktionary, Wikidata | CC BY-SA 4.0 | 52,916 | 3.7 MB | 55–60%, 65–72% taken apart |
| `soheildict-fa-en` (Persian, in English) | English Wiktionary, Wikidata | CC BY-SA 4.0 | 27,861 | 1.3 MB | 81–88%, 90–97% taken apart |
| `soheildict-en-en` (English, in English) | Open English WordNet, Wikidata | CC BY 4.0 | 142,169 | 8.7 MB | 97–98% |

**Sources** (each pinned in [`sources.yaml`](sources.yaml) by address, version and sha256, and archived with each
release):

- [Persian Wiktionary](https://fa.wiktionary.org/), dump of 2026-12-01.
- [English Wiktionary](https://en.wiktionary.org/)'s Persian entries, as
  [wiktextract](https://github.com/tatuylonen/wiktextract) extracted them (kaikki.org, 2026-10-30).
- [Wikidata's lexemes](https://www.wikidata.org/wiki/Wikidata:Lexicographical_data) (CC0), dump of 2026-12-02: the
  words the first source lacks, glossed in the articles' language.
- [Open English WordNet](https://en-word.net/), 2025 edition (with the WordNet 3.0 licence).

**Left out:** entries copied from Moein's dictionary or the Persian synonyms and antonyms book, until the maintainer
decides; anything from Dehkhoda, Amid, Vajehyab, Abadis or their copies, always.

## How words are found

- **Farsi headwords are normalised** (Arabic ي ك as Persian ی ک, short vowels and tatweel dropped); the form as
  written is in the `.syn`.
- **Common forms are in the `.syn`:** plurals, ezafe, comparatives, verbs by person, and the sources' own forms, so a
  reader that looks a word up as written finds کتاب under کتاب‌ها, and *go* under *went*.
- **"Taken apart"** is a word also looked up without its endings and prefixes, as ShamsaInk does with the `farsi`
  package (below).

## Coverage

`make coverage` (FarsiEPUB's books: Hedayat, Dehkhoda, Saadi and others) and `make coverage EN=1 BOOKS=…` (six
Project Gutenberg novels). Words found, as written / taken apart (English: in lower case):

| dictionary | as written | taken apart |
|---|---|---|
| fa-fa: Persian Wiktionary only | 21–24% | 35–36% |
| **fa-fa: Persian Wiktionary, Wikidata** | 55–60% | 65–72% |
| fa-fa with Moein's entries (not released) | 82–86% | 92–97% |
| **fa-en: English Wiktionary, Wikidata** | 81–88% | 90–97% |
| en-en: Open English WordNet only | 54–57% | |
| **en-en: Open English WordNet, Wikidata** | 97–98% | |
| en-en with the English Wiktionary (49 MB, waits for trimming) | 99% | |

## Articles

Small plain HTML (`sametypesequence=h`), the same in every dictionary; the classes are a contract, changed only in a
new middle version:

```html
<div dir="rtl">                                   <!-- Persian articles only -->
  <p class="pos">اسم</p>                          <!-- part of speech; a group of meanings follows -->
  <ol class="senses"><li>a meaning <span class="example">an example</span></li></ol>
  <p class="source">ویکی‌واژه، فرهنگستان</p>         <!-- the group's source, and the work it names -->
</div>
```

Each `.ifo` also has `lang=fa-en`, `license=` and `credit=` lines.

## The `farsi` package

`github.com/ardeshirj/soheildict/farsi`, no dependencies, stable API (ShamsaInk imports it): `Normalize`, `Words`,
`Candidates` (the forms to look a word up by: as written, without the non-joiner, without endings and prefixes) and
`Inflections` (a headword's common forms). A change to its rules is measured with `make coverage` first.

## Building

You need [Docker](https://docs.docker.com/get-docker/).

```bash
make dictionaries               # sources into out/src (checked against sources.yaml), dictionaries into out/dict
make coverage                   # the coverage table (local books only)
make lookup D=fa-en W="کتاب‌ها"   # a word, as a reader finds it
make check                      # gofmt, go vet, tests (what CI runs)
make dist V=0.1.0               # the release's files in out/dist
```

**CI** builds and packs the dictionaries on every push (summary table, zips kept two weeks). **A tag** (`make tag
V=x.y.z`, CHANGELOG.md) releases the zips, their `.sha256`, `dictionaries.json` (what FarsiEPUB lists) and
`soheildict-sources.tar.gz`, the pinned sources, which `make fetch` falls back to when an address is gone.

Code: `cmd/soheildict` (the command), `farsi/`, `stardict/`, `internal/source/` (one reader per source),
`internal/article/`, `tools/release`.

## Credits

- **Code and design:** Claude Opus 5.5 (Anthropic) in Claude Code; the maintainer made the decisions.
- **Words:** the contributors to [Open English WordNet](https://en-word.net/) (John P. McCrae and others, on Princeton
  WordNet), the [English](https://en.wiktionary.org/) and [Persian](https://fa.wiktionary.org/) Wiktionaries and
  [Wikidata](https://www.wikidata.org/); [wiktextract](https://github.com/tatuylonen/wiktextract) by Tatu Ylonen; the
  [Academy of Persian Language and Literature](https://apll.ir/), whose terms the Persian Wiktionary carries.
- **Built on:** [go-dictzip](https://github.com/ianlewis/go-dictzip) (Apache-2.0); checked with
  [PyGlossary](https://github.com/ilius/pyglossary) and [sdcv](https://dushistov.github.io/sdcv/).

## Licence

Code: Apache-2.0 (`LICENSE`, `NOTICE`). Dictionaries: their sources' licences (above), Wikidata's part CC0; each
dictionary's `.ifo` and `README.txt` credit every source.
