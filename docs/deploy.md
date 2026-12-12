# Deploy

Scrum Jam runs on the Ubuntu Server mini (amd64) as the systemd service `scrumjam`, listening on `127.0.0.1:8380` only. It is one static binary: it needs no Go, Docker or `/srv` on the server, so it comes back after a reboot without `/srv` being unlocked.

| On the server | Path |
|---|---|
| Binary (and the one before it) | `/usr/local/bin/scrumjam` (`scrumjam.prev`) |
| Unit | `/etc/systemd/system/scrumjam.service` |

Both come from this repo and are overwritten by every deploy, so change `deploy/scrumjam.service` here, not on the server. For a local override use `sudo systemctl edit scrumjam`.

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

Not set up yet: the service is loopback only. The Cloudflare Tunnel setup will be documented here.
