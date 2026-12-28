# timeout: 30m
# Who answers at a running machine's address once a copy of it runs on the same network.
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
plat version 2>&1 | head -1
timeout 25m go run ./lab/hunt fork-address 2>&1 | grep --line-buffered -v "^go: downloading"
