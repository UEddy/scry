# timeout: 55m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
SCRY_TRACE= timeout 50m go run ./lab/points 2>&1 | grep -v '"level"'
