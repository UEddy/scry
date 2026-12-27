# timeout: 345m
GOBIN_DIR=$(ls -d /opt/hostedtoolcache/go/*/x64/bin 2>/dev/null | sort -V | tail -1); [ -n "$GOBIN_DIR" ] && export PATH="$GOBIN_DIR:$PATH"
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
echo "--- second secrets store (Vault 2.2.3), one copy, no faults: does it come up and pass"
timeout 25m out/scry run --target vault --memory 512M --faults none --seed 1 --settle 0 --sweep 1 --sweep-parallel 1 --replay 0 --blame 0 --out out/s 2>&1 | tee /tmp/run0.log | grep --line-buffered -E '^sweep copy|^cut|^blame|Cleanup|scry:|probe:|^---' | sed -u -E 's/[0-9]+ stale reads[^;]*(; )?//; s/ (saw|stale).*//'
grep -q '^sweep copy' /tmp/run0.log || { echo "--- it did not come up; stopping here"; tail -40 /tmp/run0.log | sed -E 's/[0-9]+ stale reads[^;]*(; )?//; s/ (saw|stale).*//'; }
if grep -q '^sweep copy' /tmp/run0.log; then
for seed in 1 2; do echo "--- Vault 2.2.3, every kind of fault, seed $seed"
timeout 55m out/scry run --target vault --memory 512M --faults none,pause,crash,hibernate,shrink,isolate,deafen,slow,clock,diskfull,kill --seed $seed --settle 0 --sweep 11 --sweep-parallel 4 --replay 0 --blame 0 --out out/b$seed 2>&1 | tee /tmp/run$seed.log | grep --line-buffered -E '^sweep copy|^cut|^blame|Cleanup|scry:|probe:|^---' | sed -u -E 's/[0-9]+ stale reads[^;]*(; )?//; s/ (saw|stale).*//'
done
echo "--- Vault 2.2.3, pauses held 25 s, 12 copies"
timeout 45m out/scry run --target vault --memory 512M --faults pause --for 25s --every 8s --seed 22 --settle 0 --sweep 12 --sweep-parallel 4 --replay 0 --blame 0 --out out/p 2>&1 | tee /tmp/run3.log | grep --line-buffered -E '^sweep copy|^cut|^blame|Cleanup|scry:|probe:|^---' | sed -u -E 's/[0-9]+ stale reads[^;]*(; )?//; s/ (saw|stale).*//'
echo "--- Vault 2.2.3, hibernation held 25 s, 12 copies"
timeout 45m out/scry run --target vault --memory 512M --faults hibernate --for 25s --every 8s --seed 21 --settle 0 --sweep 12 --sweep-parallel 4 --replay 0 --blame 0 --out out/h 2>&1 | tee /tmp/run4.log | grep --line-buffered -E '^sweep copy|^cut|^blame|Cleanup|scry:|probe:|^---' | sed -u -E 's/[0-9]+ stale reads[^;]*(; )?//; s/ (saw|stale).*//'
echo "--- Vault 2.2.3, 18 clients all writing through n2 while n1's connections are cut every 3 s, 8 copies"
timeout 60m out/scry run --target vault --memory 512M --register-processes 18 --register-via n2 --faults cut --fault-members n1 --every 3s --duration 40s --seed 70 --settle 0 --sweep 8 --sweep-parallel 4 --replay 0 --blame 0 --out out/k 2>&1 | tee /tmp/run5.log | grep --line-buffered -E '^sweep copy|^cut|^blame|Cleanup|scry:|probe:|^---' | sed -u -E 's/[0-9]+ stale reads[^;]*(; )?//; s/ (saw|stale).*//'
fi
rm -rf out/*/store
K=$(openssl rand -hex 32)
tar czf - out/[a-z]* /tmp/run*.log 2>/dev/null | openssl enc -aes-256-cbc -pbkdf2 -pass pass:$K -out out/sealed-113.tgz.enc
printf %s $K | openssl pkeyutl -encrypt -pubin -inkey /tmp/lab.pub -out out/sealed-113.key.enc
rm -rf out/[a-z]* /tmp/run*.log
