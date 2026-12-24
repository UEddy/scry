# timeout: 25m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
for i in 1 2 3; do timeout 8m go run ./lab/hunt remove-point 2>&1 | grep -v "^go: down" | grep -E "^==|^  round|^FIND|^  get|^  start|fork refused"; done
