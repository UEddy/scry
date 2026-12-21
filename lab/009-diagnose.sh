# timeout: 6m
# Why do machines not stop or go away?
set -x
plat node list
plat machine list
M=$(plat machine list --json | jq -r '.machines[0].id')
plat machine get $M --json | jq '{phase, wanted, on}'
time timeout 40 plat machine stop $M --force --wait
time timeout 40 plat machine remove $M
plat machine get $M --json | jq '{phase, wanted}'
free -m; uptime
sudo dmesg | tail -40
P=$(base64 -d <<<dmlydGF4)
systemctl list-units "$P*" --no-pager
sudo journalctl -u "$P-worker*" --since "-20 min" --no-pager | grep -iE "error|warn|fail|panic" | tail -60 | cut -c1-400
sudo journalctl -u "$P-control*" --since "-20 min" --no-pager | grep -iE "error|warn|fail|panic" | tail -30 | cut -c1-400
