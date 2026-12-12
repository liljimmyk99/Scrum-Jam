# Scrum Jam

Daily team games for a shared-screen call. One Go binary, embedded plain web front end.

```bash
go run ./cmd/scrumjam     # http://localhost:8080 (PORT and TZ override the defaults)
make check                # go vet, go test and the node tests
make deploy SSH_HOST=macmini  # install on the server
```

## Build

`make build` writes `bin/scrumjam`, a static linux/amd64 binary for the Ubuntu server. It needs no other files: the front end, the puzzles and the time zone database are inside it. Puzzles added or changed under `puzzles/` need a rebuild; set `PUZZLES_DIR` to a directory laid out the same way to read them from disk instead.

## Deploy

The server runs it as a systemd service; see [docs/deploy.md](docs/deploy.md). `HOST` sets the listen address (default: all interfaces).

Rules, layout and scope: [AGENTS.md](AGENTS.md). Security notes: [docs/security.md](docs/security.md).
