# Third-party software

| Component | License | Where | Notes |
|---|---|---|---|
| [wireguard-android](https://git.zx2c4.com/wireguard-android) | Apache-2.0 | `android/engine-wireguard` | Config parser, key classes and the JNI bridge are copied and adapted. Original copyright headers are kept. |
| [wireguard-go](https://git.zx2c4.com/wireguard-go) | MIT | built into `libwg-go.so` | Fetched as a Go module. |
| Expo, React Native and their dependencies | MIT and others | `app` | Installed from npm; see `app/package-lock.json`. |
| Go | BSD-3-Clause | build time; runtime linked into `libwg-go.so` | Patched to use the boot time clock (patch from wireguard-android). |
| [Google code scanner](https://developers.google.com/ml-kit/vision/barcode-scanning/code-scanner) | Google terms (not open source) | `app/modules/libre-tunnel` | QR setup. Play services shows the scanning screen, so the app asks for no camera permission. |

The GPL-2.0 `wireguard-tools` that wireguard-android also builds is **not** included.

## Licensing rule for contributions

GPL and AGPL code is not accepted, including code rewritten by following a GPL source.
