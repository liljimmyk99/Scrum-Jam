# Deploy

Scrum Jam runs on the Ubuntu Server mini (amd64) with Docker Compose ([compose.yaml](../compose.yaml)): the app in an empty image. Public access is through the Cloudflare Tunnel the server already runs in its edge stack (`/opt/stacks/edge`, outside this repo). The server needs Docker, the Compose plugin and git; nothing needs Go.

The container restarts at boot by itself. Keep the checkout on the OS disk, not under `/srv`. The edge stack keeps its data under `/srv`, so the public site may need `/srv` unlocked after a reboot even though the app does not.

## First install

On the server. Port 8380 must be free (`sudo ss -ltnp 'sport = :8380'` prints only a header), and no other Docker network may use `172.30.83.0/24`.

The checkout goes in `/opt/stacks/Scrum-Jam`, beside the server's other stacks:

```bash
sudo mkdir -p /opt/stacks/Scrum-Jam && sudo chown "$USER" /opt/stacks/Scrum-Jam
```

```bash
git clone https://github.com/liljimmyk99/Scrum-Jam.git /opt/stacks/Scrum-Jam
```

```bash
cd /opt/stacks/Scrum-Jam && cp .env.example .env
```

```bash
docker compose up -d --build
```

```bash
curl http://127.0.0.1:8380/healthz
```

The port is reachable only from the server itself. To try it from your machine, run `ssh -L 8380:127.0.0.1:8380 macmini` and open <http://localhost:8380>.

## The unlock script

Scrum Jam needs nothing from `/srv`. To have the host's `srv-unlock` start it with the other apps, add `Scrum-Jam` (the folder name, same capitals) to its list. The script skips a stack whose `.env` is missing, which is why the file is there even when it sets nothing.

## Updating

In the checkout on the server:

```bash
git pull && docker compose up -d --build
```

New or changed puzzles are inside the image, so they need this too.

This restarts the server, and **open rooms are dropped**: they live in memory only. Players see "Reconnecting" and then "This room has ended"; the host starts a new room and shares the new link. Do not update during a team call. The same applies to `docker compose restart`, a rollback and a reboot.

## Room play-through (test game)

The only room game so far is a tap-the-button test game, offered with `ROOMS_DEMO=1`. Turn it on for the play-through without editing `compose.yaml`:

```bash
printf 'services:\n  scrumjam:\n    environment:\n      ROOMS_DEMO: "1"\n' | docker compose -f compose.yaml -f - up -d
```

The home page then has an "In a room" list. On a real call, through the public hostname, with at least three people (one on a phone on mobile data):

- create a room, share the link, join, start and finish a round;
- put the phone to sleep and wake it: it returns to its seat;
- leave the lobby open for a few minutes: no "Reconnecting" notice;
- join during a round (watching), then Play again and play once more;
- close the host's tab for over a minute: another player gets the host buttons.

Turn it off afterwards (this also drops open rooms). Until then it stays on, restarts and reboots included.

```bash
docker compose up -d
```

## Puzzle authoring (optional)

The authoring page (`/author.html`) writes hand-written puzzles for Group the Words, Crack the Brackets, Find the Theme and Mini Crossword. It is off unless `AUTHOR_TOKEN` is set, and it needs `PUZZLES_DIR`, because the image's own copy is read-only. With `PUZZLES_DIR` set, **all** puzzles are read from that folder, so it must hold the full set. On the server, give the container a writable copy owned by its user (65532) and keep the token in `.env` (never in `compose.yaml`):

```bash
sudo mkdir -p /srv/scrumjam/puzzles && sudo cp -R puzzles/* /srv/scrumjam/puzzles/ && sudo chown -R 65532:65532 /srv/scrumjam/puzzles
echo "AUTHOR_TOKEN=$(openssl rand -base64 33 | tr -d '/+=')" >> .env
printf 'services:\n  scrumjam:\n    environment:\n      PUZZLES_DIR: /puzzles\n      AUTHOR_TOKEN: ${AUTHOR_TOKEN}\n    volumes:\n      - /srv/scrumjam/puzzles:/puzzles\n' | docker compose -f compose.yaml -f - up -d
```

Open `/author.html`, paste the token (it stays in that browser tab only), pick a game and a day. Saved puzzles are live at once, no restart. Puzzles generated later with `make genpuzzles` must be written into the same folder (`-out /srv/scrumjam/puzzles`), and puzzles written on the page should be copied back into the repo now and then (they are not in git). To turn authoring off, run `docker compose up -d` without the override; the page and its API then answer 404.

## Team history

The hub's "Solved N days running", the streak line on each game's end panel and `/history.html` come from a SQLite database, `scrumjam.db` in `DATA_DIR`. `compose.yaml` sets `DATA_DIR=/data` on the named volume `scrumjam-data`, so the history survives rebuilds, updates and rollbacks; `docker compose down -v` deletes it. Without `DATA_DIR` (as in `go run`), history is off and the pages hide it.

The first finished play of each puzzle is kept. Only plays on the puzzle's own day count toward streaks; past puzzles from the archive are listed but marked.

Back up or fix by hand with the app stopped (the image has no shell, so use a throwaway container):

```bash
docker compose stop scrumjam
docker run --rm -v scrumjam_scrumjam-data:/data -v "$PWD":/backup alpine cp /data/scrumjam.db /backup/scrumjam-$(date +%F).db
docker compose start scrumjam
```

To change a row, open the copy with `sqlite3`, then copy it back the same way (owned by 65532) before starting.

## Microsoft Teams

`compose.yaml` sets `TEAMS_TAB=1`, which lets Teams and Microsoft 365 frame the site (the CSP's `frame-ancestors`; see `docs/security.md`). The app package is built on any machine with Go, from the repo:

```bash
make teams HOST=scrumjam.example.com    # bin/scrumjam-teams.zip
```

Then upload it in Teams as a custom app; [deploy/teams/README.md](../deploy/teams/README.md) has the steps, the admin settings it needs and the known limits. Nothing in the Cloudflare settings below may add an `X-Frame-Options` header (no Transform Rule or Worker sets one), or Teams shows a blank tab. Not using Teams: set `TEAMS_TAB: "0"` and nothing may frame the site.

## Status and logs

```bash
docker compose ps
docker compose logs scrumjam        # add -f to follow
docker compose restart scrumjam
```

The container restarts after any exit, so a crash loop shows as `Restarting` in `ps`.

## Rollback

Check out the older commit and build it again:

```bash
git checkout <commit> && docker compose up -d --build
```

`git checkout master` returns to the latest.

## Reboot check

After the first install, reboot the server and, without unlocking `/srv`, check `docker compose ps` and `curl http://127.0.0.1:8380/healthz`.

## Replacing the systemd service

Only if the earlier `make deploy` install was run on this server:

```bash
sudo systemctl disable --now scrumjam
sudo rm /etc/systemd/system/scrumjam.service /usr/local/bin/scrumjam
sudo rm -f /usr/local/bin/scrumjam.prev
sudo systemctl daemon-reload
```

## Public access

```
browser --HTTPS--> Cloudflare --tunnel--> edge cloudflared (host network) --HTTP--> 127.0.0.1:8380
```

The tunnel is managed in the Cloudflare dashboard (it runs from a token), so there is nothing to install. In the tunnel's published application routes, add or edit the hostname:

| Field | Value |
|---|---|
| Hostname | the public name for Scrum Jam |
| Service | `http://127.0.0.1:8380` |

Point it at the app directly, not at the Caddy edge proxy. Use `127.0.0.1`, not `localhost`, which may resolve to `::1`, where nothing listens.

To take the site off the internet, delete the route. The app keeps running.

## LAN access

Optional: a site in the edge `Caddyfile` with its own port (the app does not work under a sub-path). Removing `CF-Connecting-IP` stops LAN clients choosing their rate-limit bucket.

```caddyfile
macmini:8444, 192.168.1.161:8444 {
	bind 192.168.1.161
	reverse_proxy 127.0.0.1:8380 {
		header_up -CF-Connecting-IP
	}
}
```

## Cloudflare settings

In the dashboard, for the domain. The app's CSP forbids injected and third-party scripts (AGENTS.md), so every feature that rewrites pages must be off. Menu names change; if one is not where listed, use the dashboard search. Some of these apply to the whole domain.

| Where | Setting | Value |
|---|---|---|
| SSL/TLS > Overview | Encryption mode | anything but Off |
| SSL/TLS > Edge Certificates | Always Use HTTPS | On |
| SSL/TLS > Edge Certificates | HTTP Strict Transport Security (HSTS) | Enable, after HTTPS works: Max Age **1 month**, includeSubDomains **Off**, Preload **Off** (No-Sniff is not needed, the app sends it) |
| Speed > Settings > Content Optimization | Rocket Loader | Off |
| Speed > Settings > Content Optimization | Cloudflare Fonts | Off (it inlines CSS, which the CSP blocks) |
| Security > Settings (Client-side abuse) | Email Address Obfuscation | Off |
| Security > Settings (Bot traffic) | Bot Fight Mode, and JavaScript detections | Off (they inject a script) |
| Web Analytics > your site > Manage Site | Automatic setup | Disable (on by default for proxied sites) |
| Zaraz | any tools | none |
| Network | WebSockets | On |
| Network | Network Error Logging | Off (it makes browsers report to Cloudflare) |
| Network | Pseudo IPv4 | Off |
| Rules | Transform Rules, Managed Transforms, Workers | nothing that changes or removes `CF-Connecting-IP` ("Remove visitor IP headers" off) |
| Caching > Cache Rules | new rule: Hostname equals `scrumjam.example.com` | **Bypass cache** |

The cache rule matters: by default Cloudflare caches `.js` and `.css` for two hours when the origin sends no cache headers, so a deploy would mix new pages with old scripts.

Start HSTS short. Browsers remember it for the whole max-age, so while it applies you cannot go back to plain HTTP; raise it after a few weeks without trouble.

## Verify from outside

From a machine off the home network (a phone hotspot is fine), in the repo at the deployed commit:

```bash
H=scrumjam.example.com
curl https://$H/healthz                      # ok
curl -sI http://$H/                          # 301 to https
curl -sI https://$H/                         # CSP and strict-transport-security; no nel or report-to
                                             # with TEAMS_TAB=1: frame-ancestors lists the Teams hosts, no x-frame-options
curl -sI https://$H/js/app.js                # cf-cache-status is BYPASS or DYNAMIC, not HIT or MISS
# No output from these two: nothing was injected into or rewritten in the pages.
curl -s -H 'Accept: text/html' -A 'Mozilla/5.0' https://$H/ | diff - web/index.html
curl -s -H 'Accept: text/html' -A 'Mozilla/5.0' https://$H/guess-the-word.html | diff - web/guess-the-word.html
```

Then open the site in a browser and check that the console shows no CSP errors and the network tab shows requests only to your hostname and Google Fonts.

Check that the rate limit is per visitor. Run this on one network until it prints 429, then load the game from another (phone on mobile data), which must still work:

```bash
for i in $(seq 1 15); do curl -s -o /dev/null -w '%{http_code}\n' https://$H/api/guess-the-word/$(date +%F); done
```

Finally reboot the server, run `srv-unlock` and check `curl https://$H/healthz`.

## WebSocket check

Rooms need WebSockets through the tunnel. From outside, without `ROOMS_DEMO` (`--http1.1` is required, the upgrade does not exist in HTTP/2; the room code is only checked after the upgrade, so any will do):

```bash
curl -i --http1.1 --max-time 5 --output - \
  -H 'Connection: Upgrade' -H 'Upgrade: websocket' \
  -H 'Sec-WebSocket-Version: 13' -H 'Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==' \
  https://scrumjam.example.com/api/rooms/ABCDEF/ws
```

Expect `HTTP/1.1 101 Switching Protocols` and `Sec-WebSocket-Accept: s3pPLMBiTxaQ9kYGzzhZRbK+xOo=`; curl then times out, which is fine.

If it fails, `tools/wscheck` tells the tunnel apart from the app. It is a test server that accepts one upgrade, sends a text frame and closes, standing in for the Scrum Jam container; it is not part of the app's image.

In the checkout on the server (the site is down until you start it again):

```bash
docker build --target wscheck -t scrumjam-wscheck .
docker compose stop scrumjam
docker run --rm --init -p 127.0.0.1:8380:8080 scrumjam-wscheck -addr 0.0.0.0:8080
```

Ctrl-C when done. From outside:

```bash
curl -i --http1.1 --max-time 10 --output - \
  -H 'Connection: Upgrade' -H 'Upgrade: websocket' \
  -H 'Sec-WebSocket-Version: 13' -H 'Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==' \
  https://scrumjam.example.com/
```

Expect `HTTP/1.1 101 Switching Protocols`, `Sec-WebSocket-Accept: s3pPLMBiTxaQ9kYGzzhZRbK+xOo=` and the text `wscheck ok`. Then, on the server, Ctrl-C and:

```bash
docker compose start scrumjam
docker image rm scrumjam-wscheck
curl http://127.0.0.1:8380/healthz
```
