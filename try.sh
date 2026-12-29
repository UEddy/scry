#!/usr/bin/env bash
# One command on a spare Linux server: install the VM platform as a one-host
# cluster, build scry, and run a small fork-and-break run of a 3-member etcd
# cluster. Once the platform is installed it took 7.5 minutes on 4 CPUs and
# 16 GiB; BLAME=1 also names the faults behind one broken copy (34 minutes).
#
# Needs: x86_64, /dev/kvm, kernel 6.17 or newer, passwordless sudo, about
# 30 GiB of free disk. Meant for a server you can throw away afterwards: it
# installs packages, the platform and its kernel module.
#
#   git clone https://github.com/UEddy/scry && cd scry && ./try.sh
#
# Env: COPIES (fault copies, default 4), SETTLE (copies whose settling is
# timed, default 6), BLAME (broken copies narrowed down to their guilty
# faults, default 0), OUT (default ./try-out).
set -euo pipefail
cd "$(dirname "$0")"
COPIES="${COPIES:-4}"; SETTLE="${SETTLE:-6}"; BLAME="${BLAME:-0}"; OUT="${OUT:-$PWD/try-out}"
say() { printf '\n== %s\n' "$*"; }

say "go"
. ci/go.sh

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
  --replay 1 --blame "$BLAME" --blame-runs 4 --out "$OUT/run" 2>&1 | tee "$OUT/run.log"

say "done"
echo "report: $OUT/run/report.md"
echo "every machine, disk and network the run made is removed; the platform stays installed"
