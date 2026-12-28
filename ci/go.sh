# Sourced by try.sh and server-run.sh: puts a Go at least as new as go.mod
# asks for on the PATH, fetching the newest stable release from go.dev (and
# checking its published SHA-256) when the one here is missing or too old.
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
