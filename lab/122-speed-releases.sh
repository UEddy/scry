# timeout: 120m
# The same host, three releases in turn, each upgraded in place from the one
# before: how long a boot, a capture and a fork take on each.
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
go build -o /tmp/hunt ./lab/hunt || exit 1
grep -m1 "model name" /proc/cpuinfo; nproc
for v in first 0.1.23 0.1.25; do
  if [ "$v" != first ]; then
    echo "--- upgrading to $v"
    t0=$(date +%s)
    PLATFORM_VERSION=$v timeout 30m ci/host-setup.sh > /tmp/setup-$v.log 2>&1; code=$?
    echo "setup exit $code after $(( $(date +%s) - t0 ))s"; tail -5 /tmp/setup-$v.log
    . ~/.scry/env
    [ $code -eq 0 ] || { tail -60 /tmp/setup-$v.log; break; }
  fi
  plat version | head -1
  for r in 1 2; do timeout 20m /tmp/hunt speed 2>&1 | grep -E "^SPEED|FIND|OK|ERROR|boot:|capture:|fork:|point wait:"; done
done
