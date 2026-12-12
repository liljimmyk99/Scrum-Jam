# Security

Every measure, where it lives, and what is planned. A change that adds, removes or weakens a measure updates this file in the same change.

## In place

| Measure | Where | Checked by |
|---|---|---|
| Server timeouts: header 5 s, read 10 s, write 15 s, idle 2 min; header size cap | `cmd/scrumjam/main.go` | review |
| Logs are JSON, event types and ids only, never user content | `cmd/scrumjam/main.go` | review |
| `govulncheck` fails CI on reachable vulnerabilities; Dependabot weekly for Go and Actions | `.github/workflows/ci.yml`, `.github/dependabot.yml` | CI |
| Request body cap (1 KiB, `http.MaxBytesReader`, 413), JSON content type required (415), unknown fields and trailing data rejected | `internal/server/guesstheword.go` | `internal/server/guesstheword_test.go` |
| Per-IP token bucket on the game APIs (30 requests/minute, burst 10, 429 with `Retry-After`); idle buckets evicted. Client IP is the host of `RemoteAddr` only, `X-Forwarded-For` is ignored | `internal/ratelimit`, `internal/server/guesstheword.go` | `internal/ratelimit/ratelimit_test.go`, `guesstheword_test.go` |
| Dates validated with `puzzles.ValidDate`, paths built only by the loader; future dates are 404 so tomorrow's answer cannot be probed | `internal/server/guesstheword.go`, `internal/puzzles` | `guesstheword_test.go` |
| Guess input validated (five letters A-Z, in the word list); JSON errors carry a code only, no internals, no guess content logged | `internal/games/guesstheword`, `internal/server/guesstheword.go` | `score_test.go`, `guesstheword_test.go` |
| The answer is sent only when the guess solves the puzzle or the client reports the final attempt | `internal/server/guesstheword.go` | `guesstheword_test.go` |
| Security headers on every response: strict CSP (`default-src 'none'`, scripts/connect/images from self, styles from self + `fonts.googleapis.com`, fonts from `fonts.gstatic.com`, no `unsafe-inline`/`unsafe-eval`, `frame-ancestors 'none'`), `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`, `Permissions-Policy` denying camera, microphone, geolocation, payment, usb and other sensors, COOP and CORP `same-origin`; `Cache-Control: no-store` on `/api/` | `internal/server/headers.go` | `internal/server/headers_test.go` |
| Default 4 KiB cap on every non-GET/HEAD request body (`http.MaxBytesReader`; handlers may be stricter), 10 s per-request `http.TimeoutHandler` (under the 15 s server write timeout); static routes answer only GET/HEAD (405) | `internal/server/headers.go`, `internal/server/server.go` | `internal/server/headers_test.go` |
| Front end has no `innerHTML`/`outerHTML`/`insertAdjacentHTML`/`document.write`/`eval`/`new Function`, no inline script, `<style>`, `style=` or `on*=` handlers, no external script or stylesheet except Google Fonts | `web/` | `TestFrontEndHasNoUnsafePatterns` in `internal/server/headers_test.go` |
| The deployed service listens on loopback only (`HOST=127.0.0.1`), and systemd additionally drops all non-loopback IP traffic for it (`IPAddressDeny=any`, `IPAddressAllow=localhost`); `HOST` accepts only an IP address or `localhost`. Running the binary by hand without `HOST` still listens on all interfaces | `deploy/scrumjam.service`, `internal/config` | `internal/config/config_test.go` (`HOST` validation); the unit by review and `ss -ltn` after install (`docs/deploy.md`) |
| The service is sandboxed: throwaway unprivileged user (`DynamicUser`), no capabilities, `NoNewPrivileges`, read-only filesystem (`ProtectSystem=strict`, `ProtectHome`, private `/tmp` and devices), `/srv` hidden, kernel, clock, hostname and cgroup protections, other processes hidden, IPv4/IPv6 sockets only, no new namespaces, no writable-executable memory, native `@system-service` system calls without `@privileged` | `deploy/scrumjam.service` | review; `systemd-analyze security scrumjam` on the server |
| Resource limits, so a flood cannot starve the other apps on the host: `MemoryMax=256M`, `TasksMax=128`, `CPUQuota=50%` | `deploy/scrumjam.service` | review |

## Planned (M1)

Nothing outstanding.

## Revisit in M2

- Rate limiting keys on the TCP peer address. Behind the tunnel/reverse proxy planned for the Mac mini deployment every request will appear to come from the proxy, so the limit would apply to everyone at once. Decide then which forwarded header to trust, and only from the proxy's address.

## Accepted risks

- **The service can reach other loopback services.** `IPAddressAllow=localhost` cannot filter by port, so code execution in Scrum Jam could connect to other apps listening on the server's loopback, and read world-readable files outside `/srv` and home directories. Closing this needs a Unix socket to the proxy and `PrivateNetwork=yes`.
- **Client-supplied attempt number.** The server is stateless in M1, so the client reports `attempt` (1-6) and the answer is revealed on attempt 6 or when solved. A client can lie and read the answer after one guess. Acceptable for a casual team game; fixing it needs server-side sessions.
- **Unauthenticated daily-answer probing.** Anyone who can reach the server can submit guesses for today's (or any past) puzzle and, within the rate limit, narrow down the answer or brute-force it, since there are no accounts. Mitigated by the per-IP rate limit and future dates being 404; not eliminated.

## Notes

- **Strict CSP means no inline script or style.** The front end must keep all JavaScript in `/js/*.js` and all CSS in `/css/*.css` (plus the Google Fonts stylesheet). No `<script>` bodies, `<style>` blocks, `style=` attributes or `on*=` handlers; the test above fails if one appears. Adding a host (analytics, CDN) means changing the CSP and this file, and is against AGENTS.md.
- **No HSTS from the app.** The app speaks plain HTTP and TLS is terminated by the tunnel/reverse proxy in M2, so the app cannot know the connection is secure without trusting `X-Forwarded-Proto`, and a wrong HSTS header is hard to undo. Enable HSTS at the proxy in M2.
- **Referrer-Policy `no-referrer`**: the app has no need to send referrers anywhere, including to Google Fonts.
