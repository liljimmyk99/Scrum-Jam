# Development

How to run, configure and change Scrum Jam. Scope, layout and rules are in [AGENTS.md](../AGENTS.md); deployment is in [deploy.md](deploy.md); security notes are in [security.md](security.md).

## Commands

You need Go (the version in [go.mod](../go.mod)). Node is only used to run the front-end unit tests.

| Command | What it does |
|---|---|
| `make run` | Runs the app at <http://localhost:8080> (same as `go run ./cmd/scrumjam`) |
| `make check` | `go vet`, `go test -race` and the node tests, as in CI |
| `make scan` | `govulncheck` |
| `make genpuzzles GAME=guess-the-word` | Queues a year of puzzles; never overwrites existing files (`START` and `DAYS` override the range) |
| `docker compose up -d --build` | Runs the container as on the server, at <http://localhost:8380> |

## Settings

All settings are environment variables, and all are optional.

| Variable | Default | What it does |
|---|---|---|
| `PORT` | `8080` | Port to listen on |
| `HOST` | all interfaces | Address to listen on: an IP address or `localhost` |
| `TZ` | `America/New_York` | Decides which day's puzzle is "today" |
| `PUZZLES_DIR` | embedded copy | Reads puzzles from this folder instead; it must hold the full set |
| `DATA_DIR` | off | Turns on team history and streaks, stored in `DATA_DIR/scrumjam.db` (SQLite). The folder must exist |
| `AUTHOR_TOKEN` | off | Turns on the puzzle authoring page, `/author.html`. At least 24 characters; needs `PUZZLES_DIR` ([setup](deploy.md#puzzle-authoring-optional)) |
| `ROOMS_DEMO` | off | `1` adds a tap-the-button test room game |
| `TRUST_CLOUDFLARE` | off | `1` takes the rate-limit client IP from `CF-Connecting-IP` |
| `TRUSTED_PROXY` | loopback | The only address `TRUST_CLOUDFLARE` believes |

## Puzzles

There is one JSON file per game and day: `puzzles/<game>/YYYY-MM-DD.json`. They are embedded in the binary, along with the front end and the time zone database, so added or changed puzzles need a rebuild (unless `PUZZLES_DIR` is set).

## Deploying

The server runs the app as a Docker container from `/opt/stacks/Scrum-Jam`. The checkout needs a `.env` (copy [.env.example](../.env.example)), or the server's `srv-unlock` script skips it. [compose.yaml](../compose.yaml) keeps the team history on a named volume. The full runbook is [deploy.md](deploy.md).
