.PHONY: check build deploy run scan genpuzzles
# The PR checks, locally. CI (.github/workflows/ci.yml) runs the same steps.
check:
	go vet ./...
	go test ./...
	node --test web/test/*.test.js

# The deploy binary (Ubuntu Server, amd64): static, with site and puzzles embedded.
build:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o bin/scrumjam ./cmd/scrumjam

# Install on the server over ssh (docs/deploy.md): make deploy SSH_HOST=macmini
# Files go to a fresh temp directory there, removed afterwards; sudo may prompt.
deploy:
	@test -n "$(SSH_HOST)" || { echo "SSH_HOST is not set. Usage: make deploy SSH_HOST=macmini" >&2; exit 1; }
	$(MAKE) build
	@set -eu; \
	dir=$$(ssh "$(SSH_HOST)" mktemp -d); \
	test -n "$$dir"; \
	trap 'ssh "$(SSH_HOST)" "cd $$dir && rm -f scrumjam scrumjam.service install.sh && rmdir $$dir"' EXIT; \
	scp bin/scrumjam deploy/scrumjam.service deploy/install.sh "$(SSH_HOST):$$dir/"; \
	ssh -t "$(SSH_HOST)" "sudo sh $$dir/install.sh"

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
