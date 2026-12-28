#!/usr/bin/env bash
# One command on a fresh Ubuntu server with KVM (kernel 6.17+): install what
# scry needs, set the host up, build, run, and leave the report in
# ~/scry/scry-out. Safe to run again; it pulls the latest code first.
#
#   curl -fsSL https://raw.githubusercontent.com/UEddy/scry/main/ci/server-run.sh | bash
#
# Two servers: run it on the first with the second's private address, after
# adding the first's ssh key to the second (the script prints the line):
#
#   curl -fsSL https://raw.githubusercontent.com/UEddy/scry/main/ci/server-run.sh | PEER=10.x.y.z bash
#
# The login user needs passwordless sudo; on the second server the same user
# is used over ssh unless PEER_SSH says otherwise. To look at a host first
# without changing anything:
#
#   curl -fsSL https://raw.githubusercontent.com/UEddy/scry/main/ci/host-check.sh | bash -s -- [OTHER_ADDRESS]
#
# Extra arguments go to `scry run`.
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
S=""; [ "$(id -u)" -eq 0 ] || S=sudo
$S apt-get update -qq
$S apt-get install -y -qq git jq curl python3 openssh-server >/dev/null
if [ -d ~/scry/.git ]; then git -C ~/scry pull -q; else git clone -q https://github.com/UEddy/scry.git ~/scry; fi
cd ~/scry
. ci/go.sh
ci/host-setup.sh
. ~/.scry/env
CGO_ENABLED=0 go build -o scry ./cmd/scry
./scry run "$@" 2>&1 | tee run.log
echo
cat scry-out/report.md
