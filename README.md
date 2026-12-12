# Scrum Jam

Daily team games for a shared-screen call. One Go binary, embedded plain web front end.

```bash
go run ./cmd/scrumjam     # http://localhost:8080 (PORT and TZ override the defaults)
make check                # go vet + go test
```

Rules, layout and scope: [AGENTS.md](AGENTS.md). Security notes: [docs/security.md](docs/security.md).
