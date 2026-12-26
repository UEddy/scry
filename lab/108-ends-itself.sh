# timeout: 60m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
plat version 2>&1 | head -1
echo "--- machines that end on their own"
timeout 20m go run ./lab/hunt ends-itself 2>&1 | grep --line-buffered -v "^go: downloading"
echo "--- a small run: 6 copies settle, then the identical-start check"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
timeout 30m out/scry run --settle 6 --settle-parallel 3 --sweep 0 --replay 0 --blame 0 --out out/r108 2>&1 | grep --line-buffered -E "^settle|^cut|identical|Cleanup"
python3 -c "import json; r=json.load(open('out/r108/report.json')); print(json.dumps(r['settle']['identical'])[:3000])"
