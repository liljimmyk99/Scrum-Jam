# AGENTS.md — Scrum Jam

Read this first. It is the source of truth for scope and rules; if a task conflicts with it, stop and ask, and update this file in the same change when requirements change. Issues and milestones live on GitHub (`liljimmyk99/Scrum-Jam`).

## 1. Purpose

Scrum Jam is a set of short daily team games (word, logic and room games) played on a shared screen during a team call. One daily puzzle per game, the same for everyone.

Built from the shared template (`Docker-App-Template`) for its repo hygiene: CI, security hardening, docs and agent rules. Its stack choices are deliberately **not** used: this app is one Go binary with an embedded plain HTML/CSS/JS front end, run on a 2012 Mac mini with Ubuntu Server (amd64) from M2, so there is no React or OpenAPI codegen (SQLite came later, for team history only, via a pure Go driver); Docker is used only for deployment (from M2).

## 2. Layout

```
cmd/scrumjam/        main.go: wiring only
internal/config/     HOST, PORT, TZ, PUZZLES_DIR, TRUST_CLOUDFLARE, TRUSTED_PROXY, ROOMS_DEMO, AUTHOR_TOKEN, DATA_DIR, TEAMS_TAB
internal/server/     the HTTP handler (static files + game APIs)
internal/puzzles/    daily puzzle file loader
internal/history/    team results and streaks in SQLite (DATA_DIR/scrumjam.db; schema migrations run on start)
internal/rooms/      in-memory multiplayer rooms (no networking); doc.go is the wire protocol and the room game interface; demo/ is a test game
internal/games/      Game interface and registry; all/ imports every game, worksafe/ is the word denylist; room games (rooms.Game) live here too, with their content
internal/games/<g>/  per-game rules (scoring etc.)
internal/games/wordvec/  trimmed word vectors (GloVe, PDDL), rebuilt by tools/buildwordvec
internal/games/daily/    what the daily-game room modes share: one Adapter per daily game (moves checked with its own rules) and Pick (game and day)
internal/games/race/     Race mode, a room game over the daily games (internal/games/daily); the server adds it when it has puzzles
internal/games/vote/     Team vote, a room game over the daily games: one shared board, the most voted guess is played each turn; also added with puzzles
puzzles/<game>/      one JSON file per day: YYYY-MM-DD.json (embedded by puzzles/embed.go)
tools/               generators (tools/genpuzzles); tools/wscheck (tunnel test server, not part of the app); tools/teamsapp (Teams package and icons)
web/                 embedded front end: *.html, css/, js/ (ES modules; shared/ is the common frame, pure logic in *-logic.js and gtw-*.js)
                     hub: index.html (js/home.js) and wheel.html, "Pick for us" (js/wheel.js; #room opens on room games)
                     archive.html, "Past puzzles" (js/archive.js, archive-logic.js; GET /api/archive): any game page
                     takes ?date=YYYY-MM-DD for a past day (never a future one); saved progress is keyed by game and date
                     hub: index.html, js/home.js, js/hub-logic.js, css/hub.css; css/chrome.css (header, brand, footer, mode toggle),
                     js/shared/mode-toggle.js and catalog.js (both game lists) are for any hub page.
                     The list comes from the API (Title and Blurb), so a new game needs no hub edit
                     authoring: author.html, js/author.js, js/author-logic.js, css/author.css (served only with AUTHOR_TOKEN;
                     the APIs are internal/server/author.go)
                     history: history.html, js/history.js, history-logic.js (score units, streak text), css/history.css;
                     js/shared/record.js sends a finished game's result (shell.showEnding({result}));
                     APIs: GET /api/history, POST /api/{game}/{date}/result (internal/server/history.go)
                     rooms: room.html (also served at /r/{code}), js/room.js, room-logic.js, room-socket.js, room-views/ (one per screen),
                     rooms/<slug>.js (one renderer per room game, with setup() for host choices; the contract is in js/room-views/round.js),
                     rooms/daily-boards.js and daily-logic.js (boards and host choices shared by race and vote; css/rooms/daily.css),
                     rooms/common.js (shared by them), css/rooms/<slug>.css (loaded by the renderer)
web/test/            node --test unit tests for the pure JS modules (not embedded)
docs/                security notes, deploy runbook
deploy/teams/        Microsoft Teams app: manifest.json ({{HOST}} placeholder), icons, sideloading README; make teams HOST=...
```

## 3. Stack

Go standard library `net/http` (no framework), plus `github.com/coder/websocket` for the room sockets and `modernc.org/sqlite` (pure Go, builds with `CGO_ENABLED=0`) for team history; these are the only approved dependencies, ask before adding another; static files from `embed.FS`; vanilla JS modules, no build step. `HOST` (default empty: all interfaces), `PORT` (default 8080) and `TZ` (default America/New_York, decides "today's puzzle"). `PUZZLES_DIR` reads puzzles from disk instead of the embedded copy. `DATA_DIR` (set to `/data`, a named volume, in `compose.yaml`) turns on team history and streaks in `DATA_DIR/scrumjam.db`; unset, they are off and the UI hides them. `ROOMS_DEMO=1` offers the tap-the-button test room game (not set in `compose.yaml`). `AUTHOR_TOKEN` (24+ printable ASCII, needs `PUZZLES_DIR`) turns on the puzzle authoring page and its token-protected APIs, which write puzzle files into `PUZZLES_DIR`; unset, they 404. Rooms live in memory only; a restart drops them. `TRUST_CLOUDFLARE=1` (set in `compose.yaml`) takes the rate-limit client IP from `CF-Connecting-IP` for connections from `TRUSTED_PROXY` (unset: loopback). `TEAMS_TAB=1` (set in `compose.yaml`) lets the Microsoft Teams and Microsoft 365 hosts frame the pages (CSP `frame-ancestors`; the authoring page never), for the Teams app in `deploy/teams`; unset, nothing may frame them. The Teams tab uses no Teams SDK (no third-party scripts).

Deployment (M2): Docker Compose on the Ubuntu Mac mini (`Dockerfile`: one static binary in an empty image), exposed through the Cloudflare Tunnel already running on that server.

## 4. Rules for agents

- Prefer small, reviewable changes. Run `make check` before finishing.
- Only build what an open issue asks for; propose scope changes instead.
- Colors and spacing come from CSS custom properties in `web/css/theme.css`; dark mode only.
- Front end: no inline `<script>`, `<style>`, `style=""` or inline event handlers (a strict CSP is coming); keep logic that needs no DOM in separate modules with tests in `web/test/`.
- User-visible text is written with `textContent`, never `innerHTML`. No third-party scripts or trackers.
- Never build file paths from raw request input; validate dates.
- The puzzle answer never reaches the browser until the game ends.
- Never log user content; log event types and ids only.
- SQL uses parameterized queries only. The history database stores game slug, date, solved and one number per result; never names or other user content. Schema changes are new entries in the migration list, never edits to old ones.
- A change that adds, removes or weakens a security measure updates `docs/security.md` in the same change.
- Work is delivered as a stack of PRs, one per issue, each based on the previous one; the first targets `master`.

## 5. Testing

Every PR runs `go vet`, `go test -race` and `node --test web/test/*.test.js` plus `govulncheck` (`.github/workflows/ci.yml`), under 2 minutes. Each milestone ends with a manual play-through before the next starts.

## 6. Milestones

M1 Foundations + Guess the Word · M2 Deploy to the Ubuntu Mac mini · M3 Shared-screen games · M4 Rooms · M5 Room games · M6 Hub and polish · Later.
