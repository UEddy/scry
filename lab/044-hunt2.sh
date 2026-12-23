# timeout: 40m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
timeout 35m go run ./lab/hunt point-gone 2>&1 | grep -v '"level"'
