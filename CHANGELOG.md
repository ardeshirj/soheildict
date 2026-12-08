# Changelog

SoheilDict's versions, newest first. A version is a git tag `vX.Y.Z`; pushing one builds the dictionaries and puts
them on GitHub's Releases page. A version's section here is its release's notes. How versions are numbered and
released is at the end, under "Versions and releases".

## 0.1.0 (2026-12-07)
- **Three dictionaries, as StarDict,** each article naming each meaning's source, each dictionary with its licence
  and credit in its `.ifo` and a README.txt:
  - `soheildict-fa-fa`: the Persian Wiktionary, then Wikidata's Persian lexemes glossed in Persian (52,916 headwords).
  - `soheildict-fa-en`: the English Wiktionary's Persian entries, then Wikidata's Persian lexemes glossed in English
    (27,861).
  - `soheildict-en-en`: Open English WordNet 2025, then Wikidata's English lexemes for the words it lacks (142,169):
    97–98% of six English novels' words found, against 54–57% from Open English WordNet alone.
- **Left out:** the entries and lexemes naming Moein's dictionary or the synonyms and antonyms book (until the
  maintainer decides), and those naming Dehkhoda's or Amid's.
- **The sources archive with each release** (`soheildict-sources.tar.gz`): the pinned sources, which `make fetch` falls
  back to when their own addresses are gone. CI packs the dictionaries on every push, to try before tagging.
- **Wikidata doubles fa-fa:** 65–72% of FarsiEPUB's books' words found taken apart, against 35–36% from the Persian
  Wiktionary alone (whose build reproduces ShamsaInk's experiment 20). fa-en finds 90–97%.
- **Farsi words found in more of their forms:** the `farsi` package (normalising, the forms to look a word up by,
  a headword's common inflections), and those inflections written into each Farsi dictionary's `.syn`, so a reader
  that looks a word up only as written (KOReader, GoldenDict) finds more of a book's words: 3–5 points more
  with fa-en, 2–3 with fa-fa (6–10 with Moein's entries in). They make the Farsi dictionaries 1.5–2.5 times as big.

## Versions and releases

The same pattern as rtlbook's and FarsiEPUB's, except that the version is only the tag: nothing in the code carries
the number, and `make dictionaries` writes git's description of the commit into each `.ifo`. So there is no bump.

### When the version changes

- **A new middle number** (0.1.0 → 0.2.0) for a change in what the dictionaries hold or how they're used: a source
  taken in a new version, a dictionary added or dropped, a change to the articles' classes (README.md, "Articles"), a
  change to the `farsi` package's API.
- **A new last number** (0.1.0 → 0.1.1) for a fix that changes none of that.
- **No change** for docs.

While the version is below 1.0, any release may break how the dictionaries are used; its section above says how.

### How to release

```bash
# add the version at the top of this file (its section is the release's notes)
git commit -am "…"
git push origin main               # then wait for CI to pass on it
make tag V=0.1.0 NOTE="What changed"   # tag v0.1.0: the note, then the commits since the last tag
git show v0.1.0                    # check it
git push origin v0.1.0             # CI runs the checks, builds the dictionaries and makes the GitHub Release
```

`make tag` (`tools/release`) only tags a clean `main` with no tag for that version yet, newer than the last, and
never pushes. A pushed `vX.Y.Z` tag runs CI (`.github/workflows/ci.yml`): once the checks pass, the `release` job
builds the dictionaries with the tag's version, packs them (`make dist`: a zip per dictionary, its `.sha256`,
`dictionaries.json`) and makes the GitHub Release with `tools/release github`, its notes the version's section. If
that fails, `make dist V=X.Y.Z` and `make github-release V=X.Y.Z` (needs gh) do the same by hand.
