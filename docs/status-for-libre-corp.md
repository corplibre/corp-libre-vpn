# Showing the VPN state in the Libre Corp phone app (Android)

The phone app only displays the state. It cannot connect, disconnect or read configuration.

```kotlin
val uri = Uri.parse("content://info.re_x.libre.vpn.status/state")
contentResolver.query(uri, null, null, null, null)?.use {
    val state = if (it.moveToFirst()) it.getString(0) else null
    // disconnected, connecting, connected, failed
}
contentResolver.registerContentObserver(uri, false, observer) // query again on change
```

The caller needs `<queries><package android:name="info.re_x.libre.vpn" /></queries>`. Only
`info.re_x.libre.rcs` is answered; others get a `SecurityException`. A null cursor means Corp Libre VPN
is not installed. Query once before registering the observer: changes are announced after the first
query.
