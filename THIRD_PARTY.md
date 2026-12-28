# Third-party software

| Component | License | Where | Notes |
|---|---|---|---|
| [wireguard-android](https://git.zx2c4.com/wireguard-android) | Apache-2.0 | `android/engine-wireguard` | Config parser, key classes and the JNI bridge are copied and adapted. Original copyright headers are kept. |
| [wireguard-go](https://git.zx2c4.com/wireguard-go) | MIT | built into `libwg-go.so` | Fetched as a Go module. |
| Expo, React Native and their dependencies | MIT and others | `app` | Installed from the npm registry with pnpm; see `app/pnpm-lock.yaml`. |
| Go | BSD-3-Clause | build time; runtime linked into `libwg-go.so` | Patched to use the boot time clock (patch from wireguard-android). |
| [Google code scanner](https://developers.google.com/ml-kit/vision/barcode-scanning/code-scanner) | Google terms (not open source) | `app/modules/libre-tunnel` | QR setup. Play services shows the scanning screen, so the app asks for no camera permission. |

The GPL-2.0 `wireguard-tools` that wireguard-android also builds is **not** included.

## strongSwan edition (planned)

strongSwan is not part of this repository. A separate edition that links it will be distributed under the GPL, because strongSwan is GPL-2.0-or-later. With an IKEv2 implementation other than strongSwan, a non-GPL form is possible. See [Licensing](README.md#licensing).

## Licensing rule for contributions

GPL and AGPL code is not accepted, including code rewritten by following a GPL source.
