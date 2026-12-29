# Third-party software

| Component | License | Where | Notes |
|---|---|---|---|
| [wireguard-android](https://git.zx2c4.com/wireguard-android) | Apache-2.0 | `android/engine-wireguard` | Config parser, key classes and the JNI bridge are copied and adapted. Original copyright headers are kept. |
| [wireguard-go](https://git.zx2c4.com/wireguard-go) | MIT | built into `libwg-go.so` | Fetched as a Go module. |
| [free5gc/n3iwue](https://github.com/free5gc/n3iwue) | Apache-2.0 | `demo/n3ue/src` | IKEv2 / N3IWF engine, changed. See `demo/n3ue/README.md`. |
| ursp | Apache-2.0 | `demo/n3ue/ursp` | Written by corp-libre. |
| [free5gc/ike](https://github.com/free5gc/ike) v1.2.1 | **no license file** | fetched at build time | Not redistributed in this repository. Internal test builds only. |
| Expo, React Native and their dependencies | MIT and others | `app` | Installed from the npm registry with pnpm; see `app/pnpm-lock.yaml`. |
| Go | BSD-3-Clause | build time; runtime linked into `libwg-go.so` | Patched to use the boot time clock (patch from wireguard-android). |
| [Google code scanner](https://developers.google.com/ml-kit/vision/barcode-scanning/code-scanner) | Google terms (not open source) | `app/modules/libre-tunnel` | QR setup. Play services shows the scanning screen, so the app asks for no camera permission. |

Full license texts of everything compiled into the native libraries: [`THIRD_PARTY_LICENSES.txt`](THIRD_PARTY_LICENSES.txt), also shown in the app (menu, "Open-source licenses"). Regenerate with `node scripts/licenses.mjs`.

The GPL-2.0 `wireguard-tools` that wireguard-android also builds is **not** included.

## strongSwan edition (planned)

strongSwan is not part of this repository. A separate edition that links it will be distributed under the GPL, because strongSwan is GPL-2.0-or-later. With an IKEv2 implementation other than strongSwan, a non-GPL form is possible. See [Licensing](README.md#licensing).

## Licensing rule for contributions

GPL and AGPL code is not accepted, including code rewritten by following a GPL source.
