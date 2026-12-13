# Migrating to tun-cake 0.3.0

> Applies to upgrades **to 0.3.0** from 0.2.x and from the older 1.x release
> train. The runtime compatibility contract is also summarized in
> [`release-notes/0.3.0.md`](release-notes/0.3.0.md) and
> [`ops.md` §3.1.3](ops.md#313-030-升级与迁移要点).

## 1. Breaking changes at a glance

0.3.0 keeps the config schema, CLI flags, control-socket commands, metric
names and tracekit NDJSON schema (`v:1`) compatible. The breaking items are
about **release identity and packaging**, not the data plane:

| # | Breaking change | Who is affected | Migration |
|---|---|---|---|
| B1 | The release train is **0.x**, not 1.x: `0.3.0` supersedes `1.2.0`/`1.3.0` even though `0.3.0` sorts lower numerically | Scripts or dashboards that compare semver strings to decide "newest" | Compare by release date/tag allow-list, or treat `0.3.0` as the current line. Do not auto-downgrade to 1.3.0. |
| B2 | Android `versionCode` is **6** (`versionName=0.3.0`) | Apps that pin or assert the old `versionCode=5` | Rebuild against the 0.3.0 AAR. Upgrades install normally; a rollback to 0.2.2 needs `adb install -d` or an uninstall/reinstall. |
| B3 | The Windows/Android **install smoke is a release contract**; a release without its checklist evidence is not accepted | Release operators | Run [`platform-install-smoke.md`](platform-install-smoke.md) and attach the evidence before tagging. The artifacts themselves are unchanged. |
| B4 | The archive payload includes `examples/` (introduced in 0.2.2) and the README is organized as an install → first-run → scenarios journey | Scripts migrating from 1.x or 0.2.0 that assume the exact old file list | Keep using `bin/`, `docs/`, `configs/`, `scripts/`; ignore extra `examples/`. Verify with `SHA256SUMS` and `release-manifest.txt`, not a hard-coded file count. |

There is **no** B-item for configuration keys, CLI syntax, status/metric
names, trace fields or wire framing. Those are additive-only in 0.3.0.

## 2. Upgrade from 0.2.2

0.2.2 → 0.3.0 is a drop-in upgrade for Linux and a normal APK upgrade for
Android:

```bash
# Linux: keep the old binary, replace atomically, restart
sudo cp -a /usr/local/bin/tun-cake /usr/local/bin/tun-cake.prev
sudo systemctl stop tun-cake
sudo install -m 0755 tun-cake-0.3.0-linux-amd64/bin/tun-cake /usr/local/bin/tun-cake.new
sudo mv /usr/local/bin/tun-cake.new /usr/local/bin/tun-cake
sudo systemctl start tun-cake
tun-cake -version                         # 0.3.0
curl -fsS 127.0.0.1:9090/metrics | grep tun_cake_build_info
```

Existing JSON configs load unchanged (unknown keys are still rejected, so run
`tun-cake -config <file>` once before restarting a long-lived service). The
`-interval`/`-rtt` alias pair, `-rtt-auto`, `-ack-filter`, control-socket
commands and metric names are unchanged.

Android:

```bash
adb install -r android/app/build/outputs/apk/debug/app-debug.apk
adb shell dumpsys package com.medivhc.tuncake.demo | grep versionCode   # 6
```

The first launch still needs the VPN consent dialog. `Tuncake.disconnect()`
and `Tuncake.rebuild(newFd)` remain available; 0.3.0 adds no required call-site
change.

## 3. Upgrade from 1.2.0 / 1.3.0

The 1.x train was reset to 0.2.0 and now continues as 0.3.0. This is a
**release-number reset, not a feature downgrade**:

- All 1.2.0 capabilities (P11–P13, W-16 release gate, W-10 frame stats,
  P17 RTT/ACK accounting, P26 connection counters) are present in 0.3.0.
- Config keys, CLI flags and metric families are a superset of 1.2.0. The only
  metric-family addition since the reset is `tun_cake_connections_total`.
- The Android facade gained `Disconnect()`; existing `Start`/`Rebuild`/`Stop`/
  `StatusJSON` calls are source-compatible.
- `tracekit` moved from the older vendored copy to the v0.3.0 source; the
  existing emit/query calls remain source-compatible.

If your automation compares versions numerically, pin the current line
explicitly:

```bash
# before: naive comparison can pick 1.3.0 as "newer"
# after: compare against the maintained allow-list
case "$version" in
  0.3.*) echo "current 0.3 line" ;;
  1.*)   echo "legacy 1.x train; migrate to 0.3.0" ;;
esac
```

## 4. Windows install and upgrade

0.3.0 does not change the Windows runtime contract:

1. Download `tun-cake-0.3.0-windows-amd64.zip` and verify `SHA256SUMS`.
2. Unpack it; keep a matching amd64 `wintun.dll` next to `bin\tun-cake.exe`.
   The DLL is still not bundled because of license/architecture matching.
3. Run [`platform-install-smoke.md`](platform-install-smoke.md) §2 (or at least
   `scripts\smoke-windows.ps1`) before replacing a production binary.
4. Start the daemon from an elevated prompt and confirm
   `tun-cake.exe -version` prints `0.3.0`.

A rollback is the reverse: stop the daemon, restore the 0.2.2 exe (and its
matching DLL), and restart. The adapter name and IP configuration are
unchanged, so no route cleanup is normally required.

## 5. Android install and rollback

- **Install/upgrade**: `adb install -r <apk>`; the package name
  `com.medivhc.tuncake.demo` and the scoped `10.8.0.0/24` route are unchanged.
- **ABI**: the default AAR is `android/arm64` (`arm64-v8a`). x86_64 emulators
  need a separate `ANDROID_TARGETS=android/arm64,android/amd64` build; an arm64
  APK will not install on an x86_64 image.
- **Rollback**: `adb install -d tun-cake-0.2.2.apk` (allows the lower
  `versionCode=5`) or uninstall/reinstall. Re-grant VPN consent after a
  downgrade.
- **VPN state**: uninstalling or clearing app data drops the VpnService
  approval; the next Start asks again.

## 6. Rollback matrix

| From → to | Linux binary | Android AAR/APK | Config |
|---|---|---|---|
| 0.3.0 → 0.2.2 | restore previous binary and restart | `adb install -d` or reinstall; re-grant VPN | unchanged |
| 0.3.0 → 1.2.0 | not recommended; 1.x is the legacy train | rebuild against the 1.x AAR | keys are compatible, but 1.x lacks later metrics |
| 0.2.2 → 0.3.0 | atomic replace and restart | normal upgrade (`versionCode` 5 → 6) | unchanged |

## 7. Verification checklist

Before declaring the migration complete:

- [ ] `tun-cake -version` and `tun_cake_build_info{version="0.3.0"}` agree.
- [ ] `sha256sum -c SHA256SUMS` passes for the downloaded artifact set.
- [ ] `release-manifest.txt` reports `version=0.3.0` and the expected commit.
- [ ] Linux: one shaped flow, `/status` and `/metrics` respond after restart.
- [ ] Windows: `scripts\smoke-windows.ps1` passes; real traffic uses
      `scripts\e2e-windows.ps1` on the target host.
- [ ] Android: `scripts/e2e-android.sh` passes on an arm64 device, or the
      install-smoke checklist records the exact blocker.
- [ ] Rollback command for the deployment has been written down and tested.
