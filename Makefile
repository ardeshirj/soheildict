# Common commands. `make` alone lists them. Everything runs in Docker (Go's own image; nothing to install).

.DEFAULT_GOAL := help
.PHONY: help fetch dictionaries coverage lookup check test dist tag github-release

GO_IMAGE = golang:1.26
DOCKER = docker run --rm -v "$(CURDIR)":/src -w /src -v soheildict-gomod:/go/pkg/mod \
	-v soheildict-gocache:/root/.cache/go-build $(DOCKER_ARGS) $(GO_IMAGE)
RUN = $(DOCKER) go run ./cmd/soheildict

# The version: the tag on this commit, else git's description of it (v0.1.0-3-gabc1234)
VERSION = $(shell git describe --tags --match 'v[0-9]*' --dirty --always 2>/dev/null || echo dev)
DATE = $(shell git log -1 --format=%cd --date=format:%Y.%m.%d 2>/dev/null)

# The books coverage reads: FarsiEPUB's, local only and read only; each folder's own EPUB (NAME/NAME.epub)
BOOKS ?= $(HOME)/Github/farsiepub/pipeline/.work/books
BOOK_FILES = $(foreach d,$(wildcard $(BOOKS)/*/),$(wildcard $(d)$(notdir $(patsubst %/,%,$(d))).epub))

help: ## List the commands
	@awk 'BEGIN {FS = ":.*## "} /^[a-z0-9-]+:.*## / {printf "  make %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

fetch: ## The sources (sources.yaml) into out/src, each checked against its sha256
	$(RUN) fetch

dictionaries: fetch ## The dictionaries into out/dict/NAME/ (StarDict); MOEIN=1 also makes each Farsi one with Moein's entries
	$(RUN) build -version $(VERSION) -date "$(DATE)" $(if $(MOEIN),-moein)

coverage: DOCKER_ARGS = -v "$(BOOKS)":/books:ro
coverage: ## How much of FarsiEPUB's books each Farsi dictionary finds, numbers only (BOOKS=a folder of NAME/NAME.epub; EN=1: English books, en-en)
	@test -n "$(BOOK_FILES)" || { echo "No books in $(BOOKS): BOOKS=..."; exit 1; }
	$(RUN) coverage $(if $(EN),-lang en) $(patsubst $(BOOKS)/%,/books/%,$(BOOK_FILES))

lookup: ## A word in a dictionary, as a reader finds it: make lookup D=fa-en W="..."
	$(RUN) lookup out/dict/soheildict-$(D)/soheildict-$(D).ifo $(W)

check: ## What CI runs: gofmt, go vet, the tests
	$(DOCKER) sh -c 'test -z "$$(gofmt -l .)" || { gofmt -l .; echo "gofmt: run gofmt -w"; exit 1; }; go vet ./... && go test ./...'

test: ## The tests
	$(DOCKER) go test ./...

dist: ## The release's files in out/dist: a zip per dictionary, its .sha256, dictionaries.json (V=X.Y.Z; SOURCES=1: the sources archive too)
	@test -n "$(V)" || { echo "make dist V=X.Y.Z"; exit 1; }
	$(RUN) dist -version $(V) $(if $(SOURCES),-sources)

tag: ## Tag this commit vX.Y.Z (make tag V=0.1.0 NOTE="…"); push it yourself, and CI releases it
	tools/release tag $(V) "$(NOTE)"

github-release: ## By hand, if CI's release job failed: a tag's GitHub Release from out/dist (V=0.1.0)
	tools/release github $(V)
