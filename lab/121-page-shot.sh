# timeout: 10m
# Pictures of docs/index.html at two widths, with figures set only where they line up.
mkdir -p out
for w in 1280 390; do
  google-chrome --headless=new --no-sandbox --disable-gpu --hide-scrollbars --virtual-time-budget=4000 \
    --window-size=$w,2600 --screenshot=out/page-$w.png "file://$PWD/docs/index.html" 2>&1 | tail -1
done
ls -l out
