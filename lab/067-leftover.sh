# timeout: 25m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
plat machine list | grep -c . ; timeout 20m go run ./lab/hunt remove-point point-gone 2>&1 | grep -v "^go: down" | grep -v "^    \|^  \"\|^  }\|^{\|^}"
