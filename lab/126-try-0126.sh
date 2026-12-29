# timeout: 120m
# The one-command run on the newest platform release, as it is and with blame.
plat version 2>&1 | head -1
t=$(date +%s); OUT=/tmp/t1 ./try.sh 2>&1 | grep --line-buffered -E '^== |^sweep copy|^replay|^cut|Cleanup|scry:|error|Error' ; echo "as it is: $(( $(date +%s) - t )) s"; tail -30 /tmp/t1/run/report.md
t=$(date +%s); OUT=/tmp/t2 SETTLE=0 BLAME=1 ./try.sh 2>&1 | grep --line-buffered -E '^== |^sweep copy|^replay|^blame|^cut|Cleanup|scry:|error|Error' ; echo "with blame: $(( $(date +%s) - t )) s"; sed -n '/^## Which fault/,$p' /tmp/t2/run/report.md | head -30
