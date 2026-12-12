.PHONY: check run scan genpuzzles
# The PR checks, locally. CI (.github/workflows/ci.yml) runs the same steps.
check:
	go vet ./...
	go test -race ./...
	node --test web/test/*.test.js

run:
	go run ./cmd/scrumjam

scan:
	go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./...

# Queue a year of puzzles. Never overwrites existing files.
# Override: make genpuzzles GAME=guess-the-word START=2026-12-11 DAYS=365
GAME ?= guess-the-word
START ?= $(shell date +%F)
DAYS ?= 365
genpuzzles:
	go run ./tools/genpuzzles -game $(GAME) -start $(START) -days $(DAYS) -out puzzles
