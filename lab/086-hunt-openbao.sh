# timeout: 120m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
for seed in 1 2; do echo "--- openbao 2.7.4, every request served by the active member, seed $seed"; timeout 55m out/scry run --target openbao --memory 512M --faults none,pause,crash,hibernate,shrink,isolate,deafen,slow,clock,diskfull,kill --seed $seed --settle 0 --sweep 11 --sweep-parallel 4 --replay 0 --blame 0 --out out/b$seed 2>&1 | grep -E '^sweep copy|^cut|Cleanup|scry:|^---|probe:'; done
