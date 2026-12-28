#!/usr/bin/env bash
# One command on a spare Linux server: install the VM platform as a one-host
# cluster, build scry, and run a small fork-and-break run of a 3-member etcd
# cluster. Takes about 20 minutes on 4 CPUs and 16 GiB.
#
# Needs: x86_64, /dev/kvm, kernel 6.17 or newer, passwordless sudo, about
# 30 GiB of free disk. Meant for a server you can throw away afterwards: it
# installs packages, the platform and its kernel module.
#
#   git clone https://github.com/UEddy/scry && cd scry && ./try.sh
#
# Env: COPIES (fault copies, default 4), SETTLE (copies whose settling is
# timed, default 6), OUT (default ./try-out).
set -euo pipefail
cd "$(dirname "$0")"
COPIES="${COPIES:-4}"; SETTLE="${SETTLE:-6}"; OUT="${OUT:-$PWD/try-out}"
say() { printf '\n== %s\n' "$*"; }

say "go"
want=$(sed -n 's/^go \([0-9.]*\).*/\1/p' go.mod)
have=$(go env GOVERSION 2>/dev/null | sed 's/^go//' || true)
if [ -z "$have" ] || [ "$(printf '%s\n%s\n' "$want" "$have" | sort -V | head -1)" != "$want" ]; then
  json=$(curl -fsSL 'https://go.dev/dl/?mode=json')
  read -r file sum < <(python3 -c '
import json, sys
for r in json.loads(sys.stdin.read()):
    if r["stable"]:
        for f in r["files"]:
            if f["os"] == "linux" and f["arch"] == "amd64" and f["kind"] == "archive":
                print(f["filename"], f["sha256"]); sys.exit()' <<<"$json")
  [ -n "${file:-}" ] || { echo "no Go release found at go.dev"; exit 1; }
  tmp=$(mktemp -d)
  curl -fsSL -o "$tmp/$file" "https://go.dev/dl/$file"
  echo "$sum  $tmp/$file" | sha256sum -c -
  sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf "$tmp/$file" && rm -rf "$tmp"
  export PATH="/usr/local/go/bin:$PATH"
fi
go version

say "platform"
if [ -f "$HOME/.scry/env" ] && ( . "$HOME/.scry/env" && plat machine list >/dev/null 2>&1 ); then
  echo "already installed"
else
  ci/host-setup.sh
fi
. "$HOME/.scry/env"
plat version | head -1

say "build"
CGO_ENABLED=0 go build -o "$OUT/scry" ./cmd/scry

say "run"
"$OUT/scry" run --settle "$SETTLE" --settle-parallel 3 --sweep "$COPIES" --sweep-parallel 2 \
  --replay 1 --blame 0 --out "$OUT/run" 2>&1 | tee "$OUT/run.log"

say "done"
echo "report: $OUT/run/report.md"
echo "every machine, disk and network the run made is removed; the platform stays installed"
