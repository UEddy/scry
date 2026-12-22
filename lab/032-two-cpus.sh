# timeout: 50m
# The whole run with the sizes picked for a 2-CPU server: take two of the
# runner's four CPUs offline first.
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
mkdir -p out
CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
for c in 2 3; do echo 0 | sudo tee /sys/devices/system/cpu/cpu$c/online >/dev/null; done
echo "online: $(cat /sys/devices/system/cpu/online), nproc $(nproc)"
timeout 45m out/scry run --out out/two 2>&1 | grep --line-buffered -v '"level"'
rm -rf out/two/store
for c in 2 3; do echo 1 | sudo tee /sys/devices/system/cpu/cpu$c/online >/dev/null; done
uptime
