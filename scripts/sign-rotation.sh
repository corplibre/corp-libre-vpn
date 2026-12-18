#!/bin/sh
# Re-signs a release APK so that it updates, without losing data, a copy installed with the debug key
# (Android 9 and later). Usage: KEY_PASSWORD=... sh scripts/sign-rotation.sh <key directory> <in.apk> <out.apk>
set -eu
keys=$1 in=$2 out=$3
repo=$(cd "$(dirname "$0")/.." && pwd)
bt=$(ls -d "${ANDROID_HOME:-$HOME/Library/Android/sdk}"/build-tools/* | sort -V | tail -1)
"$bt/apksigner" sign --lineage "$keys/lineage.bin" --rotation-min-sdk-version 28 --out "$out" \
  --ks "$repo/app/android/app/debug.keystore" --ks-key-alias androiddebugkey --ks-pass pass:android \
  --next-signer --ks "$keys/app-signing.jks" --ks-key-alias app-signing --ks-pass env:KEY_PASSWORD \
  "$in"
"$bt/apksigner" verify --print-certs "$out" | grep -m3 -E "SHA-256|Signer"
