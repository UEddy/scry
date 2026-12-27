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
echo "--- Vault 2.2.3, pauses held 25 s, 24 copies (113 had 2 of 12 fit no order)"
timeout 80m out/scry run --target vault --memory 512M --faults pause --for 25s --every 8s --seed 22 --settle 0 --sweep 24 --sweep-parallel 4 --replay 0 --blame 0 --out out/p 2>&1 | tee /tmp/run1.log | grep --line-buffered -E '^sweep copy|^cut|Cleanup|scry:|probe:' | sed -u -E 's/[0-9]+ stale reads[^;]*(; )?//; s/ (saw|stale).*//'
echo "--- Vault 2.2.3, 18 clients all writing through n2 while n1's connections are cut every 3 s, 8 copies"
timeout 60m out/scry run --target vault --memory 512M --register-processes 18 --register-via n2 --faults cut --fault-members n1 --every 3s --duration 40s --seed 70 --settle 0 --sweep 8 --sweep-parallel 4 --replay 0 --blame 0 --out out/k 2>&1 | tee /tmp/run2.log | grep --line-buffered -E '^sweep copy|^cut|Cleanup|scry:|probe:' | sed -u -E 's/[0-9]+ stale reads[^;]*(; )?//; s/ (saw|stale).*//'
echo "--- the same 18 clients through n2, no faults, 4 copies (control)"
timeout 40m out/scry run --target vault --memory 512M --register-processes 18 --register-via n2 --faults none --duration 40s --seed 71 --settle 0 --sweep 4 --sweep-parallel 4 --replay 0 --blame 0 --out out/c 2>&1 | tee /tmp/run3.log | grep --line-buffered -E '^sweep copy|^cut|Cleanup|scry:|probe:' | sed -u -E 's/[0-9]+ stale reads[^;]*(; )?//; s/ (saw|stale).*//'
rm -rf out/p/store out/k/store out/c/store
K=$(openssl rand -hex 32)
tar czf - out/p out/k out/c /tmp/run1.log /tmp/run2.log /tmp/run3.log 2>/dev/null | openssl enc -aes-256-cbc -pbkdf2 -pass pass:$K -out out/sealed-114.tgz.enc
printf %s $K | openssl pkeyutl -encrypt -pubin -inkey /tmp/lab.pub -out out/sealed-114.key.enc
ls -l out/sealed-114.*
rm -rf out/p out/k out/c out/scry /tmp/run1.log /tmp/run2.log /tmp/run3.log
