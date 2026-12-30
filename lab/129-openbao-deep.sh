# timeout: 120m
# A deeper run on openbao: the full fault set against a 3-member cluster with 18
# clients writing through the standby n2, blame and why on each break, to probe
# for a fault beyond the known forwarding one. Output sealed to out/.
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
plat version 2>&1 | head -1
mkdir -p out; CGO_ENABLED=0 go build -o out/scry ./cmd/scry || exit 1
cat > /tmp/lab.pub <<'KEY'
-----BEGIN PUBLIC KEY-----
MIIBojANBgkqhkiG9w0BAQEFAAOCAY8AMIIBigKCAYEAuwM7MAjQ8V49eayqi4dn
ZGBFLyE4DCKbkq1gaP0s5V7/0cD6E892T4pxV1+/K578iNrSdhqXdNMf1J+fXOAC
nqLJdRXlJ4hrWeb+b8EmfecwAMf3S+w4alQbTuAiv1ZUuBGHQ3Uk4DKVcjiuv3aZ
hdwAyfcMfV8Rmp/0trUcCKFTv1ASVCQ3WqLgCkIN1s3ZuRnb8/fa1equzHPF95rK
jKyvtlYrvnt+nLuf+TRkGMo/E73I2EKjz2mN8/vJ5JWYbkd8OakOZhkLgx855VlF
MsmZqGJ6EI43SQr39+IDqGU+Zo3VC5F6fUFfeKONz50fwgMbsiq6GFyFhBRho+et
t4OTJTe6TbAYm/CMKrB6yhCcc1wMSeOTCrJi2VhHb+bmFLKiYY3a1WVyuXXrjG7e
0IJ9tfWjr5jsit0rO1cBetYwoNZAocCcC3ehsxiezDFgcV/7yOFoAojjQ2vtSLtl
ZUXZmnPe3dHB6/BHcYSiuQf2YMpwcCN6jhGTpll1RORDAgMBAAE=
-----END PUBLIC KEY-----
KEY
run() { # label outdir args...
  echo "--- $1"
  out/scry run --target openbao --memory 512M --register-processes 18 --register-via n2 \
    --settle 0 --replay 1 --out "out/$2" "${@:3}" 2>&1 | tee "/tmp/$2.log" \
    | grep --line-buffered -E '^sweep copy|^blame|^why|^cut|Cleanup|scry:|lost|FIND' \
    | sed -u -E 's/[0-9]+ stale reads[^;]*(; )?//'
}
run "every fault kind, 22 copies, blame+why" a --faults all --sweep 22 --sweep-parallel 4 --blame 3 --blame-runs 12 --why --why-runs 24 --why-window 250ms
run "cut n1 every 3s, 16 copies (the known shape), blame+why" b --faults cut --fault-members n1 --every 3s --duration 40s --seed 70 --sweep 16 --sweep-parallel 6 --blame 1 --blame-runs 16 --why --why-channels=false --why-runs 24 --why-window 250ms
run "pause/isolate/deafen/slow of n1 while writing through n2, 18 copies" c --faults pause,isolate,deafen,slow --fault-members n1 --every 4s --duration 45s --seed 12 --sweep 18 --sweep-parallel 6 --blame 2 --blame-runs 12
find out -type d -name store -prune -exec rm -rf {} +
KK=$(openssl rand -hex 32)
tar czf - out/a out/b out/c /tmp/a.log /tmp/b.log /tmp/c.log 2>/dev/null | openssl enc -aes-256-cbc -pbkdf2 -pass pass:$KK -out out/sealed-129.tgz.enc
printf %s $KK | openssl pkeyutl -encrypt -pubin -inkey /tmp/lab.pub -out out/sealed-129.key.enc
echo "sealed:"; ls -l out/sealed-129.*
find out -maxdepth 1 -name 'a' -o -maxdepth 1 -name 'b' -o -maxdepth 1 -name 'c' | xargs -r rm -rf
