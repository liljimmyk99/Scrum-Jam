# Security

Every measure, where it lives, and what is planned. A change that adds, removes or weakens a measure updates this file in the same change.

## In place

| Measure | Where | Checked by |
|---|---|---|
| Server timeouts: header 5 s, read 10 s, write 15 s, idle 2 min; header size cap | `cmd/scrumjam/main.go` | review |
| Logs are JSON, event types and ids only, never user content | `cmd/scrumjam/main.go` | review |
| `govulncheck` fails CI on reachable vulnerabilities; Dependabot weekly for Go and Actions | `.github/workflows/ci.yml`, `.github/dependabot.yml` | CI |
| Request body cap (1 KiB, `http.MaxBytesReader`, 413), JSON content type required (415), unknown fields and trailing data rejected | `internal/server/guesstheword.go` | `internal/server/guesstheword_test.go` |
| Per-IP token bucket on the game APIs (30 requests/minute, burst 10, 429 with `Retry-After`); idle buckets evicted. Client IP is the TCP peer (`RemoteAddr`) unless the next row applies; `X-Forwarded-For` is ignored; IPv6 clients share a bucket per /64 (IPv4-mapped counts as IPv4) | `internal/ratelimit`, `internal/server/guesstheword.go` | `internal/ratelimit/ratelimit_test.go`, `guesstheword_test.go`, `clientip_test.go` |
| `CF-Connecting-IP` is used for the rate limit only when `TRUST_CLOUDFLARE=1` (off by default, set in the unit) **and** the TCP peer is loopback; a missing, repeated, unparseable or zoned value falls back to the peer address | `internal/server/guesstheword.go`, `internal/config`, `deploy/scrumjam.service` | `internal/server/clientip_test.go`, `internal/config/config_test.go` |
| Public access only through a Cloudflare Tunnel: outbound connections, no open router port; locally managed ingress with one hostname to `127.0.0.1:8380` and a catch-all 404, bypassing the LAN edge proxy so no public route leads to the other apps | `deploy/cloudflared-config.example.yml`, `/etc/cloudflared/` on the server | `ingress validate` and `ingress rule`, `docs/deploy.md` |
| Tunnel credential and config readable by root only; the account-wide `cert.pem` is removed after setup | server, `docs/deploy.md` | manual |
| TLS ends at Cloudflare, with Always Use HTTPS and HSTS (max-age 1 month, no `includeSubDomains`, no preload) | Cloudflare dashboard, `docs/deploy.md` | `curl` from outside |
| Cloudflare features that inject or rewrite page content (Rocket Loader, Web Analytics, email obfuscation, Cloudflare Fonts, Bot Fight Mode, Zaraz) and Network Error Logging are off; caching is bypassed for the hostname | Cloudflare dashboard, `docs/deploy.md` | manual: diff of served HTML, response headers |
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

## Accepted risks

- **The service can reach other loopback services.** `IPAddressAllow=localhost` cannot filter by port, so code execution in Scrum Jam could connect to other apps listening on the server's loopback, and read world-readable files outside `/srv` and home directories. Closing this needs a Unix socket to the proxy and `PrivateNetwork=yes`.
- **Client-supplied attempt number.** The server is stateless in M1, so the client reports `attempt` (1-6) and the answer is revealed on attempt 6 or when solved. A client can lie and read the answer after one guess. Acceptable for a casual team game; fixing it needs server-side sessions.
- **Unauthenticated daily-answer probing.** Anyone who can reach the server can submit guesses for today's (or any past) puzzle and, within the rate limit, narrow down the answer or brute-force it, since there are no accounts. Mitigated by the per-IP rate limit and future dates being 404; not eliminated. Since M2 the site is on the public internet, so "anyone" means anyone; the client-supplied attempt number above is open to them too.
- **Public exposure.** There is no authentication: everyone who learns the hostname can play, and hostnames are discoverable (certificate transparency logs). Cloudflare terminates TLS, so it sees all traffic, including visitor addresses and guesses, and the Cloudflare account controls the public DNS name (protect it with two-factor authentication).
- **Tunnel credential on an unencrypted disk.** `/etc/cloudflared/<UUID>.json` sits on the OS disk, not under `/srv`, so the site comes back after a reboot without unlocking. Someone with the disk could run the tunnel and serve their own content on the hostname until it is revoked by deleting the tunnel (`docs/deploy.md`).
- **Local processes can spoof `CF-Connecting-IP`.** Anything on the server that can connect to `127.0.0.1:8380` (another app on the host network, a user with an SSH forward) is trusted like `cloudflared` and can pick its rate-limit bucket. Acceptable: it needs a foothold on the server and only weakens the rate limit.
- **The tunnel publishes whatever listens on port 8380.** While Scrum Jam is stopped or restarting, another process on the server that binds it would be public. The port is reserved for Scrum Jam on this host.
- **cloudflared runs as root** with the unit its own installer writes, unsandboxed, and is updated by hand through apt.

## Notes

- **Strict CSP means no inline script or style.** The front end must keep all JavaScript in `/js/*.js` and all CSS in `/css/*.css` (plus the Google Fonts stylesheet). No `<script>` bodies, `<style>` blocks, `style=` attributes or `on*=` handlers; the test above fails if one appears. Adding a host (analytics, CDN) means changing the CSP and this file, and is against AGENTS.md.
- **No HSTS from the app.** The app speaks plain HTTP and Cloudflare terminates TLS, so the app cannot know the connection is secure without trusting `X-Forwarded-Proto`, and a wrong HSTS header is hard to undo. HSTS is set in the Cloudflare dashboard instead, with a modest max-age and without `includeSubDomains` (other names on the domain are not ours to commit) or preload (`docs/deploy.md`).
- **Referrer-Policy `no-referrer`**: the app has no need to send referrers anywhere, including to Google Fonts.
