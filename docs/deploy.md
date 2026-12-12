# Deploy

Scrum Jam runs on the Ubuntu Server mini (amd64) as the systemd service `scrumjam`, listening on `127.0.0.1:8380` only. It is one static binary: it needs no Go, Docker or `/srv` on the server, so it comes back after a reboot without `/srv` being unlocked.

| On the server | Path |
|---|---|
| Binary (and the one before it) | `/usr/local/bin/scrumjam` (`scrumjam.prev`) |
| Unit | `/etc/systemd/system/scrumjam.service` |
| Tunnel config and credential (root only, see Public access) | `/etc/cloudflared/` |

The binary and unit come from this repo and are overwritten by every deploy, so change `deploy/scrumjam.service` here, not on the server. For a local override use `sudo systemctl edit scrumjam`.

## First install

Needs Go (the version in `go.mod`) on your machine, and SSH access to the server as a user who can `sudo`. The server needs `curl`, and port 8380 must be free (`sudo ss -ltnp 'sport = :8380'` prints only a header).

```bash
make deploy SSH_HOST=macmini
```

This builds, copies the binary, unit and `deploy/install.sh` to a fresh temporary directory on the server, runs the script with `sudo` (it may ask for your password) and removes the directory. The script enables the service at boot, restarts it and fails if `http://127.0.0.1:8380/healthz` does not answer.

The port is reachable only from the server itself. To try it from your machine, run `ssh -L 8380:127.0.0.1:8380 macmini` and open <http://localhost:8380>.

## Updating

Pull the new code and run the same command. New or changed puzzles are inside the binary, so they need a deploy too. The restart takes a few seconds.

## Status and logs

On the server:

```bash
systemctl status scrumjam
journalctl -u scrumjam              # all logs; add -f to follow, -b for this boot
curl http://127.0.0.1:8380/healthz
ss -ltn 'sport = :8380'             # must show 127.0.0.1 only
sudo systemctl restart scrumjam
```

The service restarts 5 seconds after any exit and never gives up, so a crash loop shows as repeated entries in the journal.

## Rollback

When a deploy replaces a healthy binary, that one is kept (one step only, binary only). On the server:

```bash
sudo install -m 0755 /usr/local/bin/scrumjam.prev /usr/local/bin/scrumjam
sudo systemctl restart scrumjam
```

To go back further, or to undo a unit change, check out the older commit and `make deploy` again.

## Reboot check

After the first install, reboot the server and, without unlocking `/srv`:

```bash
systemctl is-enabled scrumjam       # enabled
systemctl is-active scrumjam        # active
curl http://127.0.0.1:8380/healthz
```

## Public access

The site is published with a Cloudflare Tunnel: `cloudflared` on the server makes outbound connections to Cloudflare, which terminates TLS. No router port is opened.

```
browser --HTTPS--> Cloudflare --tunnel--> cloudflared --HTTP--> 127.0.0.1:8380 (scrumjam)
```

`cloudflared` goes straight to Scrum Jam, **not** through the LAN-only Caddy edge proxy, so no public route leads near the other apps on the server. Its one ingress rule is this hostname; everything else gets 404. Keep it that way: do not add other services, private network routes or WARP routing to this tunnel.

Below, replace `scrumjam.example.com` with the real hostname. Commands run on the server unless noted.

### 1. Before you start

- A domain that is active on Cloudflare (added to your account, nameservers pointing at Cloudflare). Turn on two-factor authentication for that account: whoever controls it controls the public site.
- Scrum Jam deployed and healthy (`make deploy`). The unit sets `TRUST_CLOUDFLARE=1` so the rate limit sees each visitor's address; `journalctl -u scrumjam` shows `"trustCloudflare":true`.
- Set the Cloudflare settings in [step 7](#7-cloudflare-settings) before sharing the address.

### 2. Install cloudflared

From Cloudflare's apt repository ([pkg.cloudflare.com](https://pkg.cloudflare.com/)):

```bash
sudo mkdir -p --mode=0755 /usr/share/keyrings
curl -fsSL https://pkg.cloudflare.com/cloudflare-main.gpg | sudo tee /usr/share/keyrings/cloudflare-main.gpg >/dev/null
echo 'deb [signed-by=/usr/share/keyrings/cloudflare-main.gpg] https://pkg.cloudflare.com/cloudflared any main' | sudo tee /etc/apt/sources.list.d/cloudflared.list
sudo apt-get update && sudo apt-get install cloudflared
```

### 3. Log in and create the tunnel

Run these as your normal user, not with `sudo`:

```bash
cloudflared tunnel login             # open the printed URL in a browser and pick the domain
cloudflared tunnel create scrumjam   # prints the tunnel UUID
```

`login` saves `~/.cloudflared/cert.pem`, which can manage **every** tunnel in the account. `create` writes `~/.cloudflared/<TUNNEL-UUID>.json`, which can only run this one tunnel.

### 4. Config and credential

From your machine, in the repo:

```bash
scp deploy/cloudflared-config.example.yml macmini:
```

On the server, with the UUID from step 3:

```bash
UUID=<TUNNEL-UUID>
NAME=scrumjam.example.com   # the real hostname
sudo install -d -m 0700 /etc/cloudflared
sudo install -m 0600 ~/cloudflared-config.example.yml /etc/cloudflared/config.yml
sudo install -m 0600 ~/.cloudflared/$UUID.json /etc/cloudflared/$UUID.json
sudo sed -i "s/<TUNNEL-UUID>/$UUID/g; s/scrumjam\.example\.com/$NAME/" /etc/cloudflared/config.yml
rm ~/cloudflared-config.example.yml ~/.cloudflared/$UUID.json
sudo cloudflared tunnel --config /etc/cloudflared/config.yml ingress validate
sudo cloudflared tunnel --config /etc/cloudflared/config.yml ingress rule https://$NAME   # matches the 127.0.0.1:8380 rule
```

The service address is `127.0.0.1`, not `localhost`: the app listens on IPv4 loopback only, and `localhost` may resolve to `::1`.

### 5. DNS route

```bash
cloudflared tunnel route dns scrumjam scrumjam.example.com
rm ~/.cloudflared/cert.pem
```

This creates a proxied CNAME to the tunnel. Running the tunnel does not need `cert.pem`, so do not leave an account-wide credential on the server; `cloudflared tunnel login` gets a new one when needed.

### 6. Run it as a service

```bash
sudo cloudflared --config /etc/cloudflared/config.yml service install --no-update-service
sudo systemctl enable --now cloudflared
systemctl is-enabled cloudflared     # enabled
systemctl status cloudflared
journalctl -u cloudflared -n 30      # look for registered tunnel connections
```

`--no-update-service` leaves out cloudflared's self-update timer: apt manages this install. After editing `/etc/cloudflared/config.yml`, validate it and `sudo systemctl restart cloudflared`.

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

Finally reboot the server and, without unlocking `/srv`, check `systemctl is-active scrumjam cloudflared` and `curl https://$H/healthz`.

### 9. WebSocket check

Room games will need WebSockets, and the app has none yet. `tools/wscheck` is a test server that accepts one upgrade, sends a text frame and closes. It stands in for Scrum Jam on port 8380 for a minute; it is never deployed with the app.

On your machine:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o bin/wscheck ./tools/wscheck
scp bin/wscheck macmini:
```

On the server (the site is down until you start it again):

```bash
sudo systemctl stop scrumjam
./wscheck                    # listens on 127.0.0.1:8380; Ctrl-C when done
```

From outside (`--http1.1` is required, the upgrade does not exist in HTTP/2):

```bash
curl -i --http1.1 --max-time 10 --output - \
  -H 'Connection: Upgrade' -H 'Upgrade: websocket' \
  -H 'Sec-WebSocket-Version: 13' -H 'Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==' \
  https://scrumjam.example.com/
```

Expect `HTTP/1.1 101 Switching Protocols`, `Sec-WebSocket-Accept: s3pPLMBiTxaQ9kYGzzhZRbK+xOo=` and the text `wscheck ok`. Then, on the server, Ctrl-C and:

```bash
sudo systemctl start scrumjam
rm ~/wscheck
curl http://127.0.0.1:8380/healthz
```

### Updating cloudflared

`cloudflared` is not covered by `make deploy` or Dependabot. Update it now and then:

```bash
sudo apt-get update && sudo apt-get install --only-upgrade cloudflared
sudo systemctl restart cloudflared
```

### Taking it offline, revoking and deleting

To take the site off the internet at once: `sudo systemctl disable --now cloudflared`. The LAN side and the app keep running.

To delete the tunnel for good (which also makes its credential useless, for instance after it leaked):

```bash
sudo systemctl stop cloudflared
sudo cloudflared service uninstall
cloudflared tunnel login                  # a new cert.pem
cloudflared tunnel cleanup scrumjam       # drop leftover connections
cloudflared tunnel delete scrumjam
rm ~/.cloudflared/cert.pem
sudo rm -r /etc/cloudflared
```

If the server is lost or compromised, run the `login`, `cleanup` and `delete` commands from another machine with `cloudflared`. Then, in the dashboard, delete the hostname's CNAME under DNS > Records (deleting the tunnel does not remove it), and delete the Cloudflare Tunnel API token under My Profile > API Tokens to revoke the `cert.pem` tokens.
