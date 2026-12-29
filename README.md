# Corp Libre VPN

**The connection layer for rich communication, run by your MDM.** An Android VPN client built to work on its own, and to carry calls and messaging (RCS) as one part of a larger communication platform. Apache-2.0.

It stands on two pillars:

- **MDM support.** Connections, certificates and policy are delivered as managed configurations. Working today with WireGuard. This also makes it an ordinary company VPN client: distribute it from your MDM to your staff, with no RCS or other platform of ours needed.
- **IKEv2 support.** The way phones reach a carrier's network, with the device authenticated by certificate. In development; the engine is in `demo/n3ue`, and builds that include it are for internal testing only (see [THIRD_PARTY.md](THIRD_PARTY.md)).

Where this is heading: in a world after 5G, making a phone call, or running your own, should be something much closer to hand.

## Who it is for

| You are | What you get |
|---|---|
| **An administrator** | Use it as your company's VPN client. Push one configuration from your MDM and set the app as the always-on VPN. You decide which apps and destinations use the tunnel, and whether people may change anything. |
| **The person using the device** | Nothing to type. The connection is there when your phone app needs it, and only the apps your organization chose go through it. |
| **A developer** | A tunnel library with no UI dependency to embed in your own app, and an engine interface for adding protocols. Permissive licenses only. |

**Status: early development.** WireGuard with managed configuration, or with a configuration file the user loads, works on an Android emulator. Nothing is released yet, and no binaries are published.

- [Managed configuration reference](docs/managed-configuration.md)
- [Design and roadmap](docs/design.md)

## What it aims to be

- **Managed first.** The app reads Android managed configurations (AppConfig). Push the configuration from your MDM and set the app as the always-on VPN; the user types nothing.
- **Several protocols, one app.** WireGuard first, then IKEv2, OpenVPN and OpenConnect. One tunnel is active at a time.
- **Embeddable.** The tunnel code is a native library with no UI dependency. The UI is an Expo (React Native) app.
- **Permissive licensing.** This repository is Apache-2.0 and includes no GPL code. See [Licensing](#licensing) for the planned strongSwan edition.

## Layout

| Path | Contents |
|---|---|
| `android/tunnel-core` | VPN service, managed configuration, state, engine interface |
| `android/engine-wireguard` | WireGuard engine (wireguard-go) |
| `app` | Expo app and the native module that bridges it to `tunnel-core` |
| `e2e` | Test device policy controller, test peer and scripts |
| `docs` | Design and the managed configuration reference |

## Building

Needs JDK 17, Node.js, pnpm, and the Android SDK with NDK 28.2.13676358. The IKEv2 build also needs Go; the WireGuard build downloads its own (checksum verified).

```sh
# unit tests of the native libraries
cd android && ./gradlew testDebugUnitTest

# the app
cd app && pnpm install --frozen-lockfile && pnpm exec expo prebuild --platform android
cd android && ./gradlew :app:assembleRelease -PreactNativeArchitectures=arm64-v8a
```

The release build above is signed with the debug key and is for testing only.

## End-to-end test

On a throwaway emulator without accounts (the test makes its own app the device owner):

```sh
SERIAL=emulator-5554 e2e/run.sh app/android/app/build/outputs/apk/release/app-release.apk
```

## Licensing

- **This repository** is Apache-2.0. It includes no GPL code.
- **An edition that includes strongSwan** (planned, not available yet) will be distributed under the GPL, as a separate edition. **strongSwan is the reason**: it is licensed under GPL-2.0-or-later, and linking it, even unmodified, puts the whole app under the GPL. Whether to use that edition is your choice.
- **A non-GPL form is possible with another IKEv2 implementation.** If you can provide an IKEv2 implementation other than strongSwan, under terms that allow it, we can offer those features under a license other than the GPL.

## Trademarks

"WireGuard" is a registered trademark of Jason A. Donenfeld. This project is not affiliated with or endorsed by the WireGuard project.
