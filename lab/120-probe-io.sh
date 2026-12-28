# timeout: 40m
# The capture-during-io probe again, now that it no longer stops its own shell.
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
plat version 2>&1 | head -1
timeout 35m go run ./lab/hunt capture-during-io 2>&1 | grep --line-buffered -v "^go: downloading"
