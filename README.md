# SoheilDict

Open Farsi and English dictionaries, made so a book's words are actually found, released as plain StarDict files any
reader can use (KOReader, GoldenDict, ShamsaInk).

*Soheil* (سهیل) is Canopus, the bright star of the southern sky in Persian poetry. In code: `soheildict`.

This repository holds everything needed to **make** the dictionaries, never the made files: they are attached to
each [release](https://github.com/ardeshirj/soheildict/releases), one zip per dictionary.

> **Note:** This project was designed and written by **Claude Opus 5.5** (Anthropic) in
> [Claude Code](https://claude.com/claude-code). See [Credits](#credits).

## The dictionaries

| dictionary | words, articles' language | sources, in order | licence | headwords | other forms (`.syn`) | zip | a book's words found |
|---|---|---|---|---|---|---|---|
| `soheildict-fa-fa` | Persian, in Persian | Persian Wiktionary, Wikidata | CC BY-SA 4.0 | 52,916 | 153,295 | 3.7 MB | 65–72% taken apart |
| `soheildict-fa-en` | Persian, in English | English Wiktionary (its Persian entries), Wikidata | CC BY-SA 4.0 | 27,861 | 163,053 | 1.3 MB | 90–97% taken apart |
| `soheildict-en-en` | English, in English | Open English WordNet, Wikidata | CC BY 4.0, and the WordNet 3.0 licence (Wikidata's part CC0) | 142,169 | 47,854 | 8.7 MB | 97–98% |

Words found: of FarsiEPUB's books and of six English novels (below, "Coverage"); "taken apart": a word also looked
up without its endings and prefixes, as ShamsaInk does.

**Each dictionary's sources,** in the order their meanings appear in an article:

- **`soheildict-fa-fa`:** the [Persian Wiktionary](https://fa.wiktionary.org/) (dump of 2026-12-01), then
  [Wikidata's lexemes](https://www.wikidata.org/wiki/Wikidata:Lexicographical_data), their Persian glosses (dump of
  2026-12-02).
- **`soheildict-fa-en`:** the [English Wiktionary](https://en.wiktionary.org/)'s Persian entries, as
  [wiktextract](https://github.com/tatuylonen/wiktextract) extracted them (kaikki.org, 2026-10-30), then Wikidata's
  lexemes, their English glosses (dump of 2026-12-02).
- **`soheildict-en-en`:** [Open English WordNet](https://en-word.net/) (2025 edition), then Wikidata's lexemes,
  their English glosses (dump of 2026-12-02). A word Open English WordNet has keeps its article; Wikidata gives the
  words it lacks (function words such as *the*) and its forms for every word (*went* finds *go*).

Every source is pinned in [`sources.yaml`](sources.yaml) (its address, version or dump date, sha256), named in each
dictionary's `.ifo` and `README.txt`, and archived with each release (below).

Each zip holds a folder with the four StarDict files (`.ifo`, `.idx`, `.syn`, `.dict.dz`) and a `README.txt` of its
source, licence and credit. Put the folder where your reader keeps dictionaries (KOReader: `koreader/data/dict/`).

**Farsi headwords are normalised:** Arabic ي ى ك as Persian ی ک, ة as ه, short vowels, other marks and the tatweel
dropped. The form as the source wrote it, when different, is in the `.syn`.

**And found in their common forms:** each Farsi headword's common inflections are in the `.syn`, so a reader that
looks a word up only as written finds کتاب under کتاب‌ها: a noun's plural with ها (with the non-joiner and joined)
and with the indefinite or ezafe ی; an adjective's comparative and superlative; a verb's past by person with می and
نمی and without, and the present of verbs in یدن. The sources' own forms of a word (Wiktionary's plurals and other
spellings, Wikidata's forms) are there too, in en-en as well. A reader that takes words apart itself (ShamsaInk, with
the `farsi` package below) finds more.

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
  <p class="source">ویکی‌واژه، فرهنگستان زبان و ادب فارسی</p>   <!-- the group's source, and the work it names -->
  <!-- the next group: pos, senses, source -->
</div>
```

| class | element | what |
|---|---|---|
| `pos` | `p` | the part of speech of the group that follows (noun, verb; اسم, صفت), as the source writes it |
| `senses` | `ol` | the group's meanings, each an `li` |
| `example` | `span`, in an `li` | an example of the meaning's use (en-en) |
| `source` | `p`, after a group | where the group is from: its source (Wiktionary, Wikidata, Open English WordNet), then the work the source names, when it names one (the Academy of Persian Language and Literature) |

## Sources

Free sources only, each pinned in `sources.yaml` by its version or dump date and sha256; each dictionary's are listed
above.

- **Wikidata under every dictionary:** its lexemes (CC0) add the words the stronger source lacks and link the
  languages (one record per word, glossed in many). On top: the Wiktionaries for Persian, Open English WordNet for
  English. The English Wiktionary would find more English words still (below), but makes en-en 49 MB: it waits
  until its entries are trimmed.
- **Each article names each meaning's source** (`<p class="source">`).
- **Left out:** entries copied from Moein's dictionary (Wiktionary entries naming it, Wikidata lexemes citing it or
  the Persian synonyms and antonyms book), until the maintainer decides; entries from Dehkhoda's or Amid's
  dictionary, always. A Dehkhoda ID on a Wikidata lexeme is only a link. Nothing is taken from Dehkhoda, Amid,
  Vajehyab, Abadis or their copies.

## Coverage of FarsiEPUB's books

How many of a book's words each Farsi dictionary finds (`make coverage`): words found / distinct words found, by how
far a word is taken apart first (`farsi.Candidates`): **as written** (normalised; the headwords and the `.syn`, what
KOReader or GoldenDict find), then also **without its zero-width non-joiner**, then also **without its endings and
prefixes**, a verb as its infinitive (what ShamsaInk finds). The last is a ceiling: a stripped word can match another
headword by chance.

| book | words | fa-fa as written | fa-fa taken apart | fa-en as written | fa-en taken apart | fa-fa with Moein, taken apart |
|---|---|---|---|---|---|---|
| Buried Alive (Hedayat) | 23,564 | 60.1% / 37.9% | 71.1% / 57.3% | 85.2% / 63.8% | 94.3% / 84.6% | 94.4% / 85.9% |
| Three Drops of Blood (Hedayat) | 33,045 | 60.2% / 39.9% | 69.4% / 57.7% | 86.1% / 65.4% | 93.6% / 83.9% | 94.6% / 87.8% |
| Charand-o-Parand (Dehkhoda) | 33,786 | 54.9% / 32.1% | 65.3% / 50.4% | 81.6% / 54.8% | 89.8% / 75.3% | 92.1% / 81.3% |
| Golestan (Saadi) | 41,855 | 55.5% / 29.8% | 65.6% / 49.0% | 81.3% / 48.6% | 90.5% / 72.5% | 93.7% / 81.2% |
| Gentle Spirit | 14,849 | 60.4% / 45.0% | 71.5% / 66.2% | 88.2% / 69.3% | 96.5% / 91.4% | 96.8% / 92.5% |
| Thought | 15,452 | 59.1% / 42.7% | 69.7% / 63.2% | 86.0% / 66.7% | 95.2% / 89.5% | 95.6% / 91.8% |

- **fa-en finds most of the books' words** (90–97% taken apart, 81–88% as written).
- **Wikidata doubles fa-fa:** without Moein's entries the Persian Wiktionary alone finds 35–36% taken apart
  (21–24% as written); with Wikidata, 65–72% (55–60%). Moein's entries would take it to 92–97%.
- **The forms in the `.syn` help a reader that looks words up as written;** taking words apart still finds more.
- The Wiktionary-only builds reproduce ShamsaInk's experiment 20 (its `NOTES.md`).

## Coverage of English books

The same for six English novels from Project Gutenberg (*Pride and Prejudice*, *Great Expectations*, *Sherlock
Holmes*, *Moby-Dick*, *Dracula*, *Frankenstein*; `make coverage EN=1 BOOKS=…`), looked up as written, then in lower
case:

| en-en made from | words found | distinct words found | headwords | zip |
|---|---|---|---|---|
| Open English WordNet alone | 54–57% | 61–72% | 128,009 | 7.9 MB |
| **Open English WordNet, then Wikidata (the dictionary)** | 96.6–98.4% | 86–96% | 142,169 | 8.7 MB |
| Open English WordNet, the English Wiktionary, Wikidata | 99.0–99.7% | 96–99% | 1,433,615 | 49 MB |

Open English WordNet alone finds half: it has no function words (*the*, *of*, *he*) and no inflected forms; Wikidata
adds both. The English Wiktionary finds nearly all, at six times the size.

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
make coverage         # the tables above, from FarsiEPUB's books (BOOKS=a folder of NAME/NAME.epub; local only; EN=1 English books)
make lookup D=fa-en W="کتاب‌ها"   # a word, as a reader finds it
make check            # gofmt, go vet, the tests (what CI runs)
make dist V=0.1.0     # the release's files in out/dist
```

`make` lists every command. Releases: CHANGELOG.md, "Versions and releases".

**A release's files:** a zip per dictionary, its `.sha256`, and `dictionaries.json`, which lists each dictionary
(name, title, languages, licence, credit, source, file, size, sha256, headwords, forms): what FarsiEPUB's own list,
from which ShamsaInk downloads them, is made from. And `soheildict-sources.tar.gz` (about 600 MB, not in
`dictionaries.json`): the sources as pinned, so a release can be made again after Wikimedia and kaikki.org drop them;
`make fetch` takes a source from the latest release's copy when its own address fails.

**CI** builds and packs the dictionaries on every push: the run's summary lists them (headwords, forms, sizes) and its
artifact holds the zips for two weeks, to try before tagging.

### Layout

| | |
|---|---|
| `sources.yaml` | the sources, pinned, and the dictionaries made from them |
| `cmd/soheildict` | the command: `fetch`, `build`, `coverage`, `lookup`, `dist`, `wikidata-stats` (lexemes and glosses per language) |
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
  [English](https://en.wiktionary.org/) and [Persian](https://fa.wiktionary.org/) Wiktionaries and to
  [Wikidata's lexemes](https://www.wikidata.org/wiki/Wikidata:Lexicographical_data),
  [wiktextract](https://github.com/tatuylonen/wiktextract) by Tatu Ylonen, and the
  [Academy of Persian Language and Literature](https://apll.ir/), whose approved terms the Persian Wiktionary carries.
- **Built on:** [go-dictzip](https://github.com/ianlewis/go-dictzip) by Ian Lewis (Apache-2.0) for the `.dict.dz`.
  Checked with [PyGlossary](https://github.com/ilius/pyglossary) and [sdcv](https://dushistov.github.io/sdcv/)
  (KOReader's lookup), never shipped.

## Licence

The code: Apache-2.0 (`LICENSE`, `NOTICE`). The dictionaries: each its sources' licence (above): the Farsi ones CC
BY-SA 4.0, as the Wiktionaries are; en-en CC BY 4.0, as Open English WordNet is, with the WordNet 3.0 licence;
Wikidata's part is CC0. Each source is credited in each dictionary's `.ifo` and `README.txt`.
