# Scrum Jam

Daily team games for a shared-screen call. One Go binary, embedded plain web front end.

```bash
go run ./cmd/scrumjam     # http://localhost:8080 (PORT and TZ override the defaults)
make check                # go vet, go test -race and the node tests
docker compose up -d --build   # as on the server: http://localhost:8380
```

## Deploy

The server runs the app as a Docker container from `/opt/stacks/Scrum-Jam`; see [docs/deploy.md](docs/deploy.md). The checkout needs a `.env` (copy [.env.example](.env.example)), or the server's `srv-unlock` script skips it. The image holds the front end, the puzzles and the time zone database, so puzzles added or changed under `puzzles/` need a rebuild. `PUZZLES_DIR` reads them from disk instead, and with `AUTHOR_TOKEN` also set, `/author.html` writes hand-written puzzles there (docs/deploy.md); `HOST` sets the listen address (default: all interfaces). `DATA_DIR` turns on team history and streaks (SQLite, `DATA_DIR/scrumjam.db`); `compose.yaml` keeps it on a named volume. `TEAMS_TAB=1` lets Microsoft Teams frame the site, for the Teams app in [deploy/teams](deploy/teams/README.md).

Rules, layout and scope: [AGENTS.md](AGENTS.md). Security notes: [docs/security.md](docs/security.md).
