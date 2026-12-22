# timeout: 60m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
timeout 55m go run ./lab/hunt sibling-hibernate remove-point resize hibernate-cycles busy-capture worker-restart 2>&1 | grep -v '"level"'
