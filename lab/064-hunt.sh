# timeout: 30m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
timeout 25m go run ./lab/hunt sibling-hibernate remove-point resize hibernate-cycles busy-capture worker-restart point-gone 2>&1 | grep -v "^go: down" | tail -40
