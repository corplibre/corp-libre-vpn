#!/bin/sh
# Usage: build.sh <ndk> <jniLibs>. arm64 only. The UE stack is in demo/n3ue;
# set N3UE_SRC to build from another place.
set -eu
ndk=$1 out=$2
here=$(cd "$(dirname "$0")" && pwd)
src=${N3UE_SRC:-$here/../../../demo/n3ue/src}
bin=$(echo "$ndk"/toolchains/llvm/prebuilt/*/bin)
mkdir -p "$out/arm64-v8a"
[ -n "${N3UE_SRC:-}" ] || sh "$src/../fetch-ike.sh"
cd "$src"
CGO_ENABLED=1 GOOS=android GOARCH=arm64 CC="$bin/aarch64-linux-android24-clang" \
  go build -buildmode=c-shared -trimpath -ldflags="-s -w -extldflags=-Wl,-z,max-page-size=16384" -o "$out/arm64-v8a/liblibren3iwf.so" ./cmd/libn3iwf
rm -f "$out/arm64-v8a/liblibren3iwf.h"
