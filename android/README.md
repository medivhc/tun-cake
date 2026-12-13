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
Tuncake.disconnect();   // demo smoke hook: model a lost VpnService fd
Tuncake.stop();
Tuncake.statusJSON();
Tuncake.lastError();
```

Kotlin passes `ParcelFileDescriptor.fd` as a `Long` (gomobile maps Go `int` to
Java `long`). The Go side `dup(2)`s the descriptor, so Kotlin keeps ownership
and closes the `ParcelFileDescriptor` itself.

The default AAR target is `android/arm64` (physical devices). For an x86_64
emulator build use `ANDROID_TARGETS=android/arm64,android/amd64`; the AAR then
contains both `jni/arm64-v8a` and `jni/x86_64` and the APK reports both ABIs.

### Emulator E2E (x86_64)

`scripts/e2e-android-emulator.sh` automates the same critical path on an x86_64
AVD. It builds the multi-ABI AAR/APK, boots a headless emulator (or reuses an
attached one), grants the VPN app-op, and runs `scripts/e2e-android.sh`:

```bash
export ANDROID_HOME=$HOME/Android/Sdk
export ANDROID_NDK_HOME=$ANDROID_HOME/ndk/<version>

# Default AVD: $ANDROID_AVD or ci35; requires /dev/kvm for usable speed.
scripts/e2e-android-emulator.sh
make android-emulator-e2e        # equivalent

# Reuse an already-running device and a prebuilt universal APK:
scripts/e2e-android-emulator.sh --serial emulator-5554 --apk \
  android/app/build/outputs/apk/debug/app-debug.apk --skip-build
```

The run writes `dist/android-emulator-report.md` plus the emulator/e2e logs.
A PASS covers install, VpnService start, tunnel attach, traffic forwarding,
disconnect, reconnect, fd rebuild and clean stop on Android 15 (Google ATD,
SDK 35). It is a simulated target: arm64 physical-device behavior, vendor ROMs,
VPN consent UI and Doze power measurements still belong to the device
acceptance path.

### Build troubleshooting

| Symptom | Cause / fix |
|---|---|
| `set ANDROID_HOME or ANDROID_SDK_ROOT` | Install the Android SDK and export `ANDROID_HOME`; `ANDROID_NDK_HOME` is optional when the NDK lives under `$ANDROID_HOME/ndk` |
| `gomobile: no Android NDK` | Install an NDK side-by-side, or set `ANDROID_NDK_HOME` to its directory |
| Gradle wrapper download blocked | Use a local Gradle 8.9: `gradle -p android :app:assembleDebug` |
| `Unresolved reference: Tuncake` | Run `scripts/build-android-aar.sh` first; it writes `android/app/libs/tuncake.aar` (gitignored) |
| APK installs but crashes on `invalid fd` | Grant VPN permission and ensure no other VPN owns the interface; check `TunCakeVpnService` logcat |
| `libgojni.so` missing for the emulator ABI | Rebuild with `ANDROID_TARGETS` covering `android/amd64` or `android/arm64` as appropriate |

## What the buttons do

| Button | Action |
|---|---|
| Start | `VpnService.prepare()` + `establish()`, then `Tuncake.start` |
| Rebuild fd | `establish()` again, then `Tuncake.rebuild(newFd)` (old PFD closed after the new generation is attached) |
| Disconnect | `Tuncake.disconnect()` + close the PFD, but keep the supervisor and foreground service alive; `running` stays true and `last_error` reports the outage |
| Reconnect | `establish()` again, then `Tuncake.rebuild(newFd)` (or `start` if stopped); `last_error` clears and traffic resumes |
| Traffic | Sends 2000 UDP datagrams to `10.8.0.1:9`; they enter the demo route and are shaped by the engine |
| Stop | `Tuncake.stop()`, close the PFD, stop the foreground service |

The status panel polls `statusJSON()` every second. `running`, `mtu`, the global
packet/byte/drop counters, per-tin counters and flow snapshots come from the same
engine snapshot as the Linux daemon.

## Real-device E2E smoke (issue #11 / P27)

The acceptance critical path is **service start → tunnel attach → traffic
forwarding → stream loss → reconnect → traffic forwarding → fd rebuild → clean
stop**. `scripts/e2e-android.sh` drives the demo through exported smoke actions
on `MainActivity`, so it does not depend on screen coordinates or `uiautomator`:

```bash
export ANDROID_HOME=$HOME/Android/Sdk
export ANDROID_NDK_HOME=$ANDROID_HOME/ndk/<version>
export ANDROID_SERIAL=<adb-serial>   # when more than one device is attached

scripts/e2e-android.sh
```

The script builds/installs unless `--apk` or `--skip-build` is passed, then
waits for these logcat tokens (tags `TunCakeVpnService` and `TunCakeDemo`):

```text
started engine around fd=...                 # Tuncake.start returned
tunnel ready ... running=true mtu=1500       # supervisor attached the VpnService fd
traffic probe complete ... forwarded=true     # global packet counter increased
smoke status {"running":true,...}             # statusJSON is readable
disconnected engine running=true ...          # stream loss: supervisor alive, fd unusable
traffic probe complete ... forwarded=false    # no packets cross the lost interface
reconnected engine around fd=...              # new VpnService fd attached
tunnel ready ... reconnect=true               # reconnected generation is running
traffic probe complete ... forwarded=true     # traffic resumed after reconnect
rebuilt engine around fd=...                 # fd generation replaced
stopped engine running=false                 # clean shutdown
```

Only the first VPN consent dialog is manual; Android ties the grant to the app
and device. Use `--no-traffic`, `--no-reconnect`, `--no-rebuild`, `--no-stop` to
shorten a run and `--auto-grant` for a best-effort
`appops set <pkg> ACTIVATE_VPN allow`. Failure prints the last relevant logcat.

The same critical path runs on the Linux host without a device:

```bash
go test ./mobile/tuncake -run 'CriticalPath|Reconnect' -v -count=1
go test ./tests/integration -run AndroidFD -v -count=1
```

These prove the Go facade/session/engine/fd path, not real VpnService
establishment. Full prerequisites, evidence template, current blockers and
fallback steps are in
[docs/acceptance/android-e2e.md](../docs/acceptance/android-e2e.md). The
per-stage contract matrix, host-test mapping and current PASS/`NOT RUN` status
live in [docs/android-contract.md](../docs/android-contract.md).

## Manual acceptance checklist

1. `adb logcat -c`, install, grant VPN permission, press **Start**.
2. `adb logcat -s TunCakeVpnService TunCakeDemo` shows `started engine around
   fd=...` and `tunnel ready ... running=true`; `statusJSON` shows
   `"running": true`, `"mtu": 1500`.
3. Press **Traffic**. `snapshot.global.packets` / `bytes` increase; optionally
   vary `rate_bits` in `TunCakeVpnService.CONFIG_JSON` and observe queue/drop
   counters at saturation.
4. Press **Disconnect**. `running` stays true, `last_error` is non-empty, and a
   further **Traffic** run reports `forwarded=false`.
5. Press **Reconnect**. `last_error` clears and **Traffic** reports
   `forwarded=true` again.
6. Press **Rebuild fd**. The status keeps reporting but counters restart at the
   new generation; no `last_error`. This is the lifecycle acceptance.
7. Press **Stop**. `running` becomes false; the notification disappears.

The current CI covers android/arm64 Go build and test compilation. P42 added an
x86_64 emulator run: on 2026-12-13 the full critical path passed on a Google ATD
Android 15 (SDK 35) AVD, including traffic, disconnect, reconnect, rebuild and
stop. The real-device screenshot/log step still requires an arm64 phone, and
Doze/performance measurements are not covered by the emulator. Host-side
`CriticalPath`/`Reconnect` tests and the `GOOS=android` build/test compile also
pass. See `docs/PLATFORMS.md` for the measurement matrix.

## Notes

- `TargetSdk 34` foreground service uses `specialUse`; the manifest contains the
  required permission/property.
- No AndroidX dependency is used, so only the AAR is needed.
- `CONFIG_JSON` in `TunCakeVpnService.kt` is the same JSON schema as
  `configs/tun-cake.example.json`. Change `mtu` there and in `Builder.setMtu()`
  together.
