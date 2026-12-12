# Deploy

Scrum Jam runs on the Ubuntu Server mini (amd64) with Docker Compose ([compose.yaml](../compose.yaml)): the app in an empty image, and `cloudflared` beside it for public access. The server needs Docker, the Compose plugin and git; nothing needs Go.

The containers restart at boot by themselves. Keep the checkout and `/etc/cloudflared` on the OS disk, not under `/srv`, so the site comes back without `/srv` being unlocked.

## First install

On the server. Port 8380 must be free (`sudo ss -ltnp 'sport = :8380'` prints only a header), and no other Docker network may use `172.30.83.0/24`.

```bash
git clone https://github.com/liljimmyk99/Scrum-Jam.git
```

```bash
cd Scrum-Jam && docker compose up -d --build
```

```bash
curl http://127.0.0.1:8380/healthz
```

The port is reachable only from the server itself. To try it from your machine, run `ssh -L 8380:127.0.0.1:8380 macmini` and open <http://localhost:8380>.

## Updating

In the checkout on the server:

```bash
git pull && docker compose up -d --build
```

New or changed puzzles are inside the image, so they need this too.

## Status and logs

```bash
docker compose ps
docker compose logs scrumjam        # add -f to follow
docker compose restart scrumjam
```

Both containers restart after any exit, so a crash loop shows as `Restarting` in `ps`.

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

The site is published with a Cloudflare Tunnel: `cloudflared` on the server makes outbound connections to Cloudflare, which terminates TLS. No router port is opened.

```
browser --HTTPS--> Cloudflare --tunnel--> cloudflared --HTTP--> scrumjam:8080   (both containers)
```

`cloudflared` goes straight to Scrum Jam, **not** through the LAN-only Caddy edge proxy, so no public route leads near the other apps on the server. Its one ingress rule is this hostname; everything else gets 404. Keep it that way: do not add other services, private network routes or WARP routing to this tunnel.

Below, replace `scrumjam.example.com` with the real hostname. Commands run on the server unless noted.

### 1. Before you start

- A domain that is active on Cloudflare (added to your account, nameservers pointing at Cloudflare). Turn on two-factor authentication for that account: whoever controls it controls the public site.
- Scrum Jam running and healthy (above). `compose.yaml` sets `TRUST_CLOUDFLARE=1` and `TRUSTED_PROXY` so the rate limit sees each visitor's address; `docker compose logs scrumjam` shows `"trustCloudflare":true`.
- Set the Cloudflare settings in [step 7](#7-cloudflare-settings) before sharing the address.

### 2. Get cloudflared

Nothing to install: the commands below run it from its image. In the checkout on the server:

```bash
mkdir -p ~/.cloudflared
cf() { docker run --rm -it --user "$(id -u):$(id -g)" -v "$HOME/.cloudflared:/home/nonroot/.cloudflared" cloudflare/cloudflared:2026.12.0 "$@"; }
```

`cf` lasts for this shell session; define it again if you log out.

### 3. Log in and create the tunnel

```bash
cf tunnel login             # open the printed URL in a browser and pick the domain
cf tunnel create scrumjam   # prints the tunnel UUID
```

`login` saves `~/.cloudflared/cert.pem`, which can manage **every** tunnel in the account. `create` writes `~/.cloudflared/<TUNNEL-UUID>.json`, which can only run this one tunnel.

### 4. Config and credential

With the UUID from step 3. The container runs as user 65532, which must own the files:

```bash
UUID=<TUNNEL-UUID>
NAME=scrumjam.example.com   # the real hostname
sudo install -d -m 0700 -o 65532 -g 65532 /etc/cloudflared
sudo install -m 0600 -o 65532 -g 65532 deploy/cloudflared-config.example.yml /etc/cloudflared/config.yml
sudo install -m 0600 -o 65532 -g 65532 ~/.cloudflared/$UUID.json /etc/cloudflared/$UUID.json
sudo sed -i "s/<TUNNEL-UUID>/$UUID/g; s/scrumjam\.example\.com/$NAME/" /etc/cloudflared/config.yml
rm ~/.cloudflared/$UUID.json
docker compose run --rm --no-deps cloudflared tunnel --config /etc/cloudflared/config.yml ingress validate
docker compose run --rm --no-deps cloudflared tunnel --config /etc/cloudflared/config.yml ingress rule https://$NAME   # matches the scrumjam:8080 rule
```

### 5. DNS route

```bash
cf tunnel route dns scrumjam $NAME
rm ~/.cloudflared/cert.pem
```

This creates a proxied CNAME to the tunnel. Running the tunnel does not need `cert.pem`, so do not leave an account-wide credential on the server; `cf tunnel login` gets a new one when needed.

### 6. Start the tunnel

`COMPOSE_PROFILES=tunnel` in the checkout's `.env` makes every `docker compose` command include it:

```bash
echo 'COMPOSE_PROFILES=tunnel' >> .env
docker compose up -d
docker compose logs cloudflared    # look for registered tunnel connections
```

After editing `/etc/cloudflared/config.yml`, validate it and `docker compose restart cloudflared`.

### 7. Cloudflare settings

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

### 8. Verify from outside

From a machine off the home network (a phone hotspot is fine), in the repo at the deployed commit:

```bash
H=scrumjam.example.com
curl https://$H/healthz                      # ok
curl -sI http://$H/                          # 301 to https
curl -sI https://$H/                         # CSP and strict-transport-security; no nel or report-to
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

Finally reboot the server and, without unlocking `/srv`, check `docker compose ps` and `curl https://$H/healthz`.

### 9. WebSocket check

Room games will need WebSockets, and the app has none yet. `tools/wscheck` is a test server that accepts one upgrade, sends a text frame and closes. It stands in for the Scrum Jam container for a minute; it is not part of the app's image.

In the checkout on the server (the site is down until you start it again):

```bash
docker build --target wscheck -t scrumjam-wscheck .
docker compose stop scrumjam
docker run --rm --init --network scrumjam_default --network-alias scrumjam scrumjam-wscheck -addr 0.0.0.0:8080
```

Ctrl-C when done. From outside (`--http1.1` is required, the upgrade does not exist in HTTP/2):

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

### Updating cloudflared

The version is pinned in `compose.yaml`; Dependabot proposes newer ones. After merging one, `git pull && docker compose up -d`.

### Taking it offline, revoking and deleting

To take the site off the internet at once: `docker compose stop cloudflared`. The app keeps running. To keep it off across later `up` commands, also remove the `COMPOSE_PROFILES` line from `.env`.

To delete the tunnel for good (which also makes its credential useless, for instance after it leaked), with `cf` from step 2:

```bash
docker compose rm -sf cloudflared
cf tunnel login                  # a new cert.pem
cf tunnel cleanup scrumjam       # drop leftover connections
cf tunnel delete scrumjam
rm ~/.cloudflared/cert.pem
sudo rm -r /etc/cloudflared
```

If the server is lost or compromised, run the `login`, `cleanup` and `delete` commands from another machine. Then, in the dashboard, delete the hostname's CNAME under DNS > Records (deleting the tunnel does not remove it), and delete the Cloudflare Tunnel API token under My Profile > API Tokens to revoke the `cert.pem` tokens.
