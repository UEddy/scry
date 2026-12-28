# timeout: 90m
# New platform probes: a capture just after a fork is made, writes not yet
# synced, a capture while a writer syncs records, and the storage service
# restarted during a capture and during forks.
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
plat version 2>&1 | head -1
export PLATFORM_NAME=$(base64 -d <<<dmlydGF4)
timeout 85m go run ./lab/hunt capture-new-run unsynced capture-during-io storage-restart 2>&1 | grep --line-buffered -v "^go: downloading"
