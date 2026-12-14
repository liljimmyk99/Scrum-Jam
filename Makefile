.PHONY: check run scan genpuzzles teams teams-icons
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

# The Microsoft Teams app package for sideloading (deploy/teams/README.md).
# HOST is the public hostname, e.g. make teams HOST=scrumjam.example.com
teams:
	@test -n "$(HOST)" || { echo "usage: make teams HOST=scrumjam.example.com"; exit 1; }
	go run ./tools/teamsapp -host "$(HOST)" -out bin/scrumjam-teams.zip

# Redraw deploy/teams/color.png and outline.png (a test checks they match).
teams-icons:
	go run ./tools/teamsapp -icons deploy/teams
