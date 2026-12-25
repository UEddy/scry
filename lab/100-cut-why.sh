# timeout: 290m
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
# Results are sealed to a key kept off this repository; only the cause found is printed.
# Results are sealed to a key kept off this repository; counts, the cause and the why step are printed.
echo "--- secrets store: an instant cut of one member's connections every 8 s; name the cause of the first copy that breaks, then which messages it takes"
timeout 280m out/scry run --target openbao --memory 512M --register-processes 9 --faults cut --every 8s --seed 51 --settle 0 --sweep 12 --sweep-parallel 4 --replay 0 --blame 1 --blame-runs 12 --why --why-window 250ms --out out/k > /tmp/run.log 2>&1
grep -E '^sweep copy' /tmp/run.log | sed -E 's/[0-9]+ stale reads[^;]*(; )?//'
grep -E '^blame|^why|Cleanup|scry:' /tmp/run.log | sed -E 's/ (saw|stale).*//'
rm -rf out/k/store
K=$(openssl rand -hex 32)
tar czf - out/k /tmp/run.log 2>/dev/null | openssl enc -aes-256-cbc -pbkdf2 -pass pass:$K -out out/sealed-100.tgz.enc
printf %s $K | openssl pkeyutl -encrypt -pubin -inkey /tmp/lab.pub -out out/sealed-100.key.enc
rm -rf out/k /tmp/run.log
