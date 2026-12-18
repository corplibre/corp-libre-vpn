#!/bin/sh
# Creates the release keys of Corp Libre VPN, and the lineage from the old debug key to the new one.
# Usage: sh scripts/release-keys.sh <new directory outside the repository>
# Asks for one password (not echoed). Never overwrites anything.
set -eu
out=${1:?usage: release-keys.sh <directory>}
repo=$(cd "$(dirname "$0")/.." && pwd)
debug=$repo/app/android/app/debug.keystore
case "$(mkdir -p "$out" && cd "$out" && pwd)/" in "$repo"/*) echo "keep the keys outside the repository"; exit 1 ;; esac
for f in app-signing.jks upload.jks lineage.bin; do [ ! -e "$out/$f" ] || { echo "$out/$f exists"; exit 1; }; done
bt=$(ls -d "${ANDROID_HOME:-$HOME/Library/Android/sdk}"/build-tools/* | sort -V | tail -1)
if [ -z "${KEY_PASSWORD:-}" ]; then
  stty -echo; printf 'Password for the new keys (12 characters or more): '; read -r KEY_PASSWORD; echo
  printf 'Again: '; read -r again; echo; stty echo
  [ "$KEY_PASSWORD" = "$again" ] || { echo "they differ"; exit 1; }
fi
[ ${#KEY_PASSWORD} -ge 12 ] || { echo "too short"; exit 1; }
export KEY_PASSWORD
umask 077
for name in app-signing upload; do
  keytool -genkeypair -keystore "$out/$name.jks" -storetype PKCS12 -alias "$name" \
    -keyalg RSA -keysize 4096 -validity 10950 -dname "CN=Corp Libre VPN, O=RE-X K.K., C=JP" \
    -storepass:env KEY_PASSWORD -keypass:env KEY_PASSWORD 2>/dev/null
done
"$bt/apksigner" rotate --out "$out/lineage.bin" \
  --old-signer --ks "$debug" --ks-key-alias androiddebugkey --ks-pass pass:android \
  --new-signer --ks "$out/app-signing.jks" --ks-key-alias app-signing --ks-pass env:KEY_PASSWORD
echo "created in $out: app-signing.jks upload.jks lineage.bin"
echo "Keep a copy of the three files and the password somewhere else; without them updates stop."
