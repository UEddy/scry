# timeout: 55m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
timeout 50m go run ./lab/mem 2>&1 | grep -v '"level"'
plat --version 2>/dev/null; uname -r
