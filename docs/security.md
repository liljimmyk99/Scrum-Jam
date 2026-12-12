# Security

Every measure, where it lives, and what is planned. A change that adds, removes or weakens a measure updates this file in the same change.

## In place

| Measure | Where | Checked by |
|---|---|---|
| Server timeouts: header 5 s, read 10 s, write 15 s, idle 2 min; header size cap | `cmd/scrumjam/main.go` | review |
| Logs are JSON, event types and ids only, never user content | `cmd/scrumjam/main.go` | review |
| `govulncheck` fails CI on reachable vulnerabilities; Dependabot weekly for Go and Actions | `.github/workflows/ci.yml`, `.github/dependabot.yml` | CI |

## Planned (M1)

- Content-Security-Policy and other security headers; body size limits on every handler; per-IP rate limit (issues #6, #10).

## Accepted risks

None.
