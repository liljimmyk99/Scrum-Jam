#!/bin/sh
# Installs or updates Scrum Jam as a systemd service. Run on the server with
# sudo, from a directory holding scrumjam, scrumjam.service and this script
# (`make deploy` does that). Safe to run again. See docs/deploy.md.
set -eu

src=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
bin=/usr/local/bin/scrumjam
unit=/etc/systemd/system/scrumjam.service
url=http://127.0.0.1:8380/healthz

die() {
	echo "install.sh: $*" >&2
	exit 1
}

[ "$(id -u)" -eq 0 ] || die "run with sudo"
command -v systemctl >/dev/null || die "systemctl not found"
command -v curl >/dev/null || die "curl not found (apt install curl)"
for f in scrumjam scrumjam.service; do
	[ -f "$src/$f" ] || die "missing $src/$f"
done

# Keep the binary being replaced, for rollback, but only if it is working: a
# failed deploy must not push the last good one out of .prev.
if [ -f "$bin" ] && ! cmp -s "$src/scrumjam" "$bin" &&
	systemctl is-active --quiet scrumjam.service &&
	curl -fsS --noproxy '*' --max-time 2 "$url" >/dev/null 2>&1; then
	cp -p "$bin" "$bin.prev"
fi
install -m 0755 "$src/scrumjam" "$bin.new"
mv -f "$bin.new" "$bin"
install -m 0644 "$src/scrumjam.service" "$unit"

systemctl daemon-reload
systemctl enable scrumjam.service
systemctl restart scrumjam.service

main_pid() {
	systemctl show -p MainPID --value scrumjam.service
}

# Healthy means /healthz answers and the same process is still running a moment
# later: if something else holds the port, ours exits and the answer is not ours.
i=0
while [ "$i" -lt 20 ]; do
	pid=$(main_pid)
	if [ "$pid" != 0 ] && curl -fsS --noproxy '*' --max-time 2 "$url" >/dev/null 2>&1; then
		sleep 2
		if [ "$(main_pid)" = "$pid" ] && systemctl is-active --quiet scrumjam.service; then
			echo "install.sh: scrumjam is running and healthy at $url"
			exit 0
		fi
	fi
	i=$((i + 1))
	sleep 1
done

systemctl --no-pager status scrumjam.service >&2 || true
journalctl --no-pager -u scrumjam.service -n 30 >&2 || true
die "FAILED: scrumjam is not healthy at $url (see the log above; previous binary, if any: $bin.prev)"
