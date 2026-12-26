# timeout: 90m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
plat version 2>&1 | head -1
timeout 85m go run ./lab/hunt clock-steps clock fork-size hibernated-capture race-capture sibling-hibernate remove-point hibernate-cycles busy-capture point-gone instant 2>&1 | grep --line-buffered -v "^go: downloading"
