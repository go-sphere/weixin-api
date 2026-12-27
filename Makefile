GO ?= go
GOLANGCI_LINT ?= golangci-lint
NILAWAY ?= nilaway

# Build against the versions in go.mod, not a surrounding go.work.
export GOWORK := off

# The library plus the two out-of-tree modules (docs pipeline and example).
MODULES := . tools/docsync examples/gin-login

.DEFAULT_GOAL := check

.PHONY: deps-update tidy tidy-check fmt build test lint check docs-crawl docs-swagger docs-gen docs-sync docs-check docs-test docs-parity examples-test

# Runs a command in every module and stops at the first failure.
define each
@set -e; for dir in $(MODULES); do \
	echo "==> $$dir: $@"; \
	(cd $$dir && $(1)); \
done
endef

# GOPRIVATE skips the module proxy, which lags behind freshly pushed tags.
deps-update: export GOPRIVATE := github.com/go-sphere/*
deps-update:
	$(GO) mod tidy
	$(GO) list -m -f '{{if not (or .Main .Indirect .Replace)}}{{.Path}}{{end}}' all | xargs -r $(GO) get -u
	$(GO) mod tidy

tidy:
	$(call each,$(GO) mod tidy)

# Changes nothing: fails if a go.mod or go.sum is not tidy.
tidy-check:
	$(call each,$(GO) mod tidy -diff)

fmt:
	$(call each,$(GOLANGCI_LINT) fmt --no-config --enable gofmt --enable goimports)

# -o /dev/null: docsync and the example are main packages, and compiling them
# must not drop binaries into the tree.
build:
	$(call each,$(GO) build -o /dev/null ./...)

test:
	$(GO) test ./...

lint:
	$(call each,$(GOLANGCI_LINT) fmt --no-config --enable gofmt --enable goimports --diff && \
		$(GO) vet ./... && \
		$(GOLANGCI_LINT) run --no-config && \
		$(NILAWAY) -include-pkgs="$$($(GO) list -m)" ./...)

check: tidy-check lint test

# docsync mirrors the WeChat doc trees in a separate Go module so its
# dependency (golang.org/x/net) stays out of the library's go.mod.
#
# The pipeline is split into stages so the network crawl — the only slow and
# non-reproducible step — runs once into a gitignored local page cache, and the
# extractor and the generator can then be iterated offline against that cache:
#
#   docs-crawl     every page -> .docs-cache/ + manifest.json      (network)
#   docs-swagger   cached pages -> swagger/*.{json,yaml}           (offline)
#   docs-gen       cached pages -> miniprogram/, official/         (offline)
#   docs-sync      all three, in that order
#
# Set IGNORE_CACHE=1 to make an offline stage re-crawl from the network first:
#
#   IGNORE_CACHE=1 make docs-gen
DOCSYNC := cd tools/docsync && $(GO) run .

docs-crawl:
	$(DOCSYNC) -stage=crawl

docs-swagger:
	$(DOCSYNC) -stage=swagger

docs-gen:
	$(DOCSYNC) -stage=gen

docs-sync:
	$(DOCSYNC) -stage=all

docs-check:
	$(DOCSYNC) -check

docs-test:
	cd tools/docsync && $(GO) test ./...

# docs-parity replays the wire behaviour captured from the hand-written
# clients against the generated ones. The expected requests live in
# tools/docsync/parity/testdata/golden.json and are authored data: no test
# rewrites them, so a regression cannot redefine its own baseline.
docs-parity:
	cd tools/docsync && $(GO) test ./parity/...

# The example is its own module; the library module's test run does not reach it.
examples-test:
	cd examples/gin-login && $(GO) test ./...
