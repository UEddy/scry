# timeout: 75m
# Whether a fork's memory comes from one instant, while every page is being written.
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
plat version 2>&1 | head -1
CGO_ENABLED=0 go build -o /tmp/tearguest ./lab/tear/guest || exit 1
timeout 70m go run ./lab/tear /tmp/tearguest control capture paused started chain early hibernate siblings busy-host 2>&1 | grep --line-buffered -v "^go: downloading"
