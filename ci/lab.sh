#!/usr/bin/env bash
# Development lab for CI: keep one host alive and run each new script
# pushed to the `lab` branch (lab/NNN-name.sh), in order, once. Each script's
# output is pushed to the `lab-out` branch as lab/NNN-name.sh.log.
#
# Stops when no new script has arrived for IDLE_MIN minutes, when the session
# has run MAX_MIN minutes, or when a script's name ends in -stop.sh.
set -uo pipefail

export SCRY_LAB=1
IDLE_MIN="${IDLE_MIN:-20}"
MAX_MIN="${MAX_MIN:-150}"
SCRY_HOME="${SCRY_HOME:-$HOME/.scry}"
REPO="$(git rev-parse --show-toplevel)"
WORK="$RUNNER_TEMP/lab-work"
OUT="$RUNNER_TEMP/lab-out"
. "$SCRY_HOME/env"

cd "$REPO"
git config user.name "Eddy"
git config user.email "108327203+UEddy@users.noreply.github.com"

rm -rf "$OUT"
if git fetch -q origin lab-out 2>/dev/null; then
  git worktree add -q -f "$OUT" origin/lab-out
  git -C "$OUT" checkout -q -B lab-out
else
  git worktree add -q --detach "$OUT"
  git -C "$OUT" checkout -q --orphan lab-out
  git -C "$OUT" rm -rq --cached . ; find "$OUT" -mindepth 1 -maxdepth 1 ! -name .git -exec rm -rf {} +
fi
mkdir -p "$OUT/lab"

push_out() {
  git -C "$OUT" add -A
  git -C "$OUT" commit -qm "$1" || return 0
  for _ in 1 2 3; do
    git -C "$OUT" push -q origin lab-out && return 0
    git -C "$OUT" pull -q --rebase origin lab-out || true
  done
}

beat() {
  {
    date -u +%FT%TZ
    echo "session started $START_ISO, last script finished $(date -u -d "@$last" +%FT%TZ)"
    free -m | sed -n 2p
    plat machine list --json 2>/dev/null | jq -r '.machines | length' 2>/dev/null | sed 's/^/machines: /'
  } > "$OUT/heartbeat.txt"
  push_out "heartbeat"
}

START=$(date +%s); START_ISO=$(date -u +%FT%TZ)
last=$START; next_beat=0
cp -r "$SCRY_HOME/logs" "$OUT/setup-logs" 2>/dev/null || true
push_out "lab session $START_ISO up"

while :; do
  now=$(date +%s)
  (( now - START > MAX_MIN * 60 )) && { echo "max session time reached"; break; }
  (( now - last > IDLE_MIN * 60 )) && { echo "idle for $IDLE_MIN minutes"; break; }
  (( now > next_beat )) && { beat; next_beat=$(( now + 300 )); }

  git fetch -q origin lab 2>/dev/null || { sleep 20; continue; }
  stop=0
  for f in $(git ls-tree --name-only origin/lab lab/ 2>/dev/null | grep -E '^lab/[0-9]+-[^/]*\.sh$' | sort); do
    name=$(basename "$f")
    [ -e "$OUT/lab/$name.log" ] && continue
    rm -rf "$WORK"; git worktree prune
    git worktree add -q --detach "$WORK" origin/lab
    limit=$(sed -n 's/^# timeout: *//p' "$WORK/$f" | head -1); limit="${limit:-40m}"
    echo "running $name (timeout $limit)"
    t0=$(date +%s)
    ( cd "$WORK" && timeout --kill-after=30s "$limit" bash "$f" ) > "$OUT/lab/$name.log" 2>&1 &
    pid=$!
    # Push the log as it grows, so a long or stuck script can be read early.
    while kill -0 "$pid" 2>/dev/null; do
      for _ in $(seq 1 45); do kill -0 "$pid" 2>/dev/null || break; sleep 1; done
      kill -0 "$pid" 2>/dev/null && push_out "running $name ($(( $(date +%s) - t0 ))s)"
      git fetch -q origin lab 2>/dev/null
      if git ls-tree --name-only origin/lab lab/ 2>/dev/null | grep -qx "lab/$name.kill"; then
        echo "[killed on request]" >> "$OUT/lab/$name.log"; pkill -TERM -P "$pid"; kill "$pid"
      fi
    done
    wait "$pid"; code=$?
    printf '\n[exit %s after %ss]\n' "$code" "$(( $(date +%s) - t0 ))" >> "$OUT/lab/$name.log"
    [ -d "$WORK/out" ] && { mkdir -p "$OUT/lab/$name.out"; cp -r "$WORK/out/." "$OUT/lab/$name.out/"; }
    push_out "ran $name: exit $code"
    last=$(date +%s)
    [[ "$name" == *-stop.sh ]] && stop=1
  done
  (( stop )) && { echo "stop script ran"; break; }
  sleep 20
done
beat
