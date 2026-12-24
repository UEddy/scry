# timeout: 10m
# An independent timestamp of record/2026-12-24.txt: only its hash is sent to public timestamp calendars.
python3 -m pip install -q opentimestamps-client >/dev/null 2>&1
mkdir -p out && cp record/2026-12-24.txt out/ && sha256sum out/2026-12-24.txt
ots stamp out/2026-12-24.txt && ls -l out/2026-12-24.txt.ots
