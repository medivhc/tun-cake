# tun-cake Android demo

Minimal `VpnService` app that hands its TUN file descriptor to the tun-cake Go
engine through the gomobile facade in [`mobile/tuncake`](../mobile/tuncake).

```text
VpnService.establish() → ParcelFileDescriptor
        → Tuncake.start(fd, configJSON)
        → tunio.OpenFD → engine → TUN write
```

The demo routes **only `10.8.0.0/24`** so it cannot blackhole normal phone
traffic. The packet path is the real Android path; the scoped route just makes
the demo safe to install. Production forwarding to the physical network needs
fwdstack (see [`docs/PLATFORMS.md`](../docs/PLATFORMS.md#7-与-fwdstack-的组合路径)).

## Build

Prerequisites: Go 1.23+, Android SDK + NDK, JDK 17, and either the checked-in
Gradle wrapper or Gradle 8.7+/Android Studio. `gomobile` is pinned and installed
by the script.

```bash
export ANDROID_HOME=$HOME/Android/Sdk
export ANDROID_NDK_HOME=$ANDROID_HOME/ndk/<version>

# From the repository root: builds the arm64 AAR into app/libs/.
scripts/build-android-aar.sh

# Build the debug APK (or open this directory in Android Studio).
(cd android && ./gradlew :app:assembleDebug)
adb install -r android/app/build/outputs/apk/debug/app-debug.apk
```

If your environment blocks the wrapper distribution download, replace
`./gradlew` with a local `gradle` 8.9 installation (`gradle -p android
:app:assembleDebug`).

`app/libs/tuncake.aar` is a build artifact and is gitignored. The AAR exposes
`com.medivhc.tuncake.Tuncake`:

```java
Tuncake.start(fd, configJSON);
Tuncake.rebuild(newFd);
Tuncake.stop();
Tuncake.statusJSON();
Tuncake.lastError();
```

Kotlin passes `ParcelFileDescriptor.fd` as a `Long` (gomobile maps Go `int` to
Java `long`). The Go side `dup(2)`s the descriptor, so Kotlin keeps ownership
and closes the `ParcelFileDescriptor` itself.

## What the buttons do

| Button | Action |
|---|---|
| Start | `VpnService.prepare()` + `establish()`, then `Tuncake.start` |
| Rebuild fd | `establish()` again, then `Tuncake.rebuild(newFd)` (old PFD closed after the new generation is attached) |
| Traffic | Sends 2000 UDP datagrams to `10.8.0.1:9`; they enter the demo route and are shaped by the engine |
| Stop | `Tuncake.stop()`, close the PFD, stop the foreground service |

The status panel polls `statusJSON()` every second. `running`, `mtu`, the global
packet/byte/drop counters, per-tin counters and flow snapshots come from the same
engine snapshot as the Linux daemon.

## Real-device acceptance checklist

1. `adb logcat -c`, install, grant VPN permission, press **Start**.
2. `adb logcat -s TunCakeVpnService TunCakeDemo` shows `started engine around
   fd=...`; `statusJSON` shows `"running": true`, `"mtu": 1500`.
3. Press **Traffic**. `snapshot.global.packets` / `bytes` increase; optionally
   vary `rate_bits` in `TunCakeVpnService.CONFIG_JSON` and observe queue/drop
   counters at saturation.
4. Press **Rebuild fd**. The status keeps reporting but counters restart at the
   new generation; no `last_error`. This is the lifecycle acceptance.
5. Press **Stop**. `running` becomes false; the notification disappears.

The current W-31 CI covers android/arm64 Go build and test compilation. The
real-device screenshot/log step requires a physical device and is recorded in
the W-31 completion report; see `docs/PLATFORMS.md` for the measurement matrix.

## Notes

- `TargetSdk 34` foreground service uses `specialUse`; the manifest contains the
  required permission/property.
- No AndroidX dependency is used, so only the AAR is needed.
- `CONFIG_JSON` in `TunCakeVpnService.kt` is the same JSON schema as
  `configs/tun-cake.example.json`. Change `mtu` there and in `Builder.setMtu()`
  together.
