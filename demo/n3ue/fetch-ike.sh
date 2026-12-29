#!/bin/sh
# Puts free5gc/ike v1.2.1 into src/third_party/ike with the one local change. See README.md.
set -eu
src=$(cd "$(dirname "$0")/src" && pwd)
dst=$src/third_party/ike
[ -f "$dst/.ready" ] && exit 0
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
printf 'module fetch\n\ngo 1.26\n' > "$tmp/go.mod"
dir=$(cd "$tmp" && go mod download -json github.com/free5gc/ike@v1.2.1 | sed -n 's/^[[:space:]]*"Dir": "\(.*\)",$/\1/p')
rm -rf "$dst"
mkdir -p "$src/third_party"
cp -R "$dir" "$dst"
chmod -R u+w "$dst"
# A CERTREQ with an empty authority list is valid (libreswan sends one): drop the length check.
f=$dst/message/payload_certificaterequest.go
sed -e '/if len(b) <= 1 {/,/}/d' -e '/"github.com\/pkg\/errors"/d' "$f" > "$tmp/f" && cp "$tmp/f" "$f"
! grep -q 'len(b) <= 1' "$f"
touch "$dst/.ready"
