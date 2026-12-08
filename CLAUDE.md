# SoheilDict: notes for AI assistants and contributors

SoheilDict (سهیل, Canopus; `soheildict` in code; decided by the maintainer 2026-12-07) is open Farsi and English
dictionaries, built so Farsi words are actually found, released as plain StarDict files any reader can use. ShamsaInk
(`~/Github/shamsaink`, the maintainer's e-ink reader) is its first client: it imports the `farsi` package and
downloads the dictionaries. It began as ShamsaInk's experiment 20 (`experiments/20-dictionaries/NOTES.md` there),
whose numbers it reproduces. `README.md` is what it makes and how; `CHANGELOG.md` is versions and releases.

## Running things
- Everything runs in Docker (`golang:1.26`, Go module caches in the volumes `soheildict-gomod` and
  `soheildict-gocache`); `make` lists the commands: `dictionaries`, `coverage`, `lookup`, `check`, `test`, `dist`,
  `tag`, `github-release`.
- **Claude's sandbox:** the committed `.claude/settings.json` (rtlbook's, with the sources' hosts added).

## Conventions
- **Nothing made is committed:** the sources (`out/src`) and the dictionaries (`out/dict`, `out/dist`) stay out of
  git, and out of R2: the dictionaries are GitHub release assets only, with the sources archive
  (`soheildict-sources.tar.gz`). No JSON output of the dictionaries either: the structure is in the articles' HTML
  classes (README.md, "Articles"), a contract changed only in a new middle version.
- **No book text in git:** the coverage check reads FarsiEPUB's books (`~/Github/farsiepub/pipeline/.work/books`,
  read only, mounted read only) and prints numbers only; anything committed has numbers only. `-missing` writes the
  words not found to a local file, never committed.
- **Free sources only,** each pinned in `sources.yaml` (version or dump date, sha256); a new version taken on purpose
  and measured. Never Dehkhoda, Amid, Vajehyab, Abadis or other copies. **Open, the maintainer's decision:** the
  Persian Wiktionary's entries naming Moein's dictionary, and Wikidata's lexemes citing it or the Persian synonyms and
  antonyms book, are left out (`moein: false`) until the maintainer decides.
- **The `farsi` package has no dependencies and a stable API** (ShamsaInk imports it). A change to its rules is
  measured with `make coverage` first; the numbers go in README.md.
- **Persian in the maintainer's terminal renders reversed:** describe Persian text in English there. In Go sources,
  write the zero-width non-joiner and other invisible characters as escapes (`‌`), never raw.
- Plain language in docs and messages; recommend one option; measure before building.
- Small commits with a clear message explaining why, once the maintainer has looked; no GitHub repository, push, tag
  or release without asking.
