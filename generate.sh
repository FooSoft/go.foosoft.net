#!/usr/bin/env bash
set -euo pipefail

projects=(
    goldsmith
    goldsmith-samples
    mex
)

out=build
rm -rf "$out"

for p in "${projects[@]}"; do
    mkdir -p "$out/$p"
    cat > "$out/$p/index.html" <<EOF
<!DOCTYPE html>
<html>
    <head>
        <meta name="go-import" content="go.foosoft.net/$p git https://github.com/FooSoft/$p">
        <meta http-equiv="refresh" content="0; url=https://github.com/FooSoft/$p">
    </head>
    <body>
        Redirecting to <a href="https://github.com/FooSoft/$p">https://github.com/FooSoft/$p</a>
    </body>
</html>
EOF
done
