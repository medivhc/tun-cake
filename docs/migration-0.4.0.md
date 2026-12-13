# tun-cake 0.4.0 migration notes

- **From**: 0.3.0
- **To**: 0.4.0
- **Breaking changes**: none in configuration, CLI flags, control socket,
  metric names or tracekit NDJSON schema.
- **Release notes**: [release-notes/0.4.0.md](release-notes/0.4.0.md)
- **Install / upgrade / rollback**: [platform-install-smoke.md](platform-install-smoke.md)
- **Version-ordering background**: [migration-0.3.0.md](migration-0.3.0.md)

## What changes

0.4.0 is a release-candidate finalize. The data plane and all public contracts
are unchanged from 0.3.0; the release adds Windows/Android acceptance records,
the release gate, release notes and the version alignment.

| Item | 0.3.0 | 0.4.0 | Action |
|---|---|---|---|
| Daemon version | `0.3.0` | `0.4.0` | Replace the binary and restart |
| Android `versionCode` | 6 | 7 | `adb install -r` upgrades in place |
| Android `versionName` | `0.3.0` | `0.4.0` | Rebuild/consume the 0.4.0 AAR |
| Config schema | — | — | No change |
| CLI flags | — | — | No change |
| Metrics / wire / tracekit schema | — | — | No change |

## Upgrade steps

1. Verify the artifact against `SHA256SUMS` and `release-manifest.txt`.
2. Linux/macOS: replace `bin/tun-cake` and `bin/tunbench`, restart the daemon,
   then run `tun-cake -version` (expected `0.4.0`).
3. Windows: stop the daemon, replace `bin\tun-cake.exe` and
   `bin\tunbench.exe`, keep the matching `wintun.dll`, then run
   `tun-cake.exe -version`.
4. Android: consume the 0.4.0 AAR, rebuild the demo APK, and install with
   `adb install -r`; the `versionCode` bump allows an in-place upgrade.

## Rollback

Keep the previous 0.3.0 binaries/AAR before upgrading. Linux/macOS restore the
old binaries and restart. Windows restores the old `.exe` files. Android
requires `adb install -d` for the older APK because `versionCode` decreases.
VPN consent may need to be granted again after a rollback or data clear.

## Version ordering

The 0.3.0 rule still applies: `0.4.0` supersedes the historical `1.2.0` /
`1.3.0` release train, so do not sort versions as plain semantic-version
numbers. Use tags, release dates or an explicit allow-list. See
[migration-0.3.0.md](migration-0.3.0.md) for the full explanation.

## Platform blockers

0.4.0 does not change the target-device status: W7 (Windows real Wintun), A9
(Android performance/Doze) and A10 (Android arm64 device) remain
`BLOCKED`/`NOT RUN`/`BLOCKED`. See
[release-checklist.md](release-checklist.md) and
[acceptance-windows.md](acceptance-windows.md) /
[acceptance-android.md](acceptance-android.md).
