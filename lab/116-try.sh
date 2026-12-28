# timeout: 60m
# try.sh as a newcomer runs it: no Go on the path, so it fetches Go itself.
export PATH=$(echo "$PATH" | tr ':' '\n' | grep -v -E 'hostedtoolcache/go|/usr/local/go' | paste -sd:)
command -v go || echo "no go on the path"
OUT=$PWD/out/try ./try.sh 2>&1 | grep -v "^go: downloading" | tail -c 60000
rm -f out/try/scry
