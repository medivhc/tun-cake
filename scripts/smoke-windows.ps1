#Requires -Version 5.1
<#
.SYNOPSIS
  Native Windows build + no-driver run smoke for tun-cake.

.DESCRIPTION
  Runs everything that can be checked on a Windows build machine without the
  Wintun driver, elevation or a spare subnet:

    - go build ./... and go vet ./...
    - Wintun fake-ring / VirtualClock / contract tests
    - tun-cake.exe -version matches cmd/tun-cake/main.go
    - -run without wintun.dll fails with the documented "wintun.dll" hint
      (instead of hanging or passing silently)

  The real adapter data-plane smoke stays opt-in in scripts/e2e-windows.ps1.
  Pass -E2E (and -WintunDll when the DLL is not next to the executable) to run
  it from here when the session is elevated.

  Exit code 0 means PASS; driver-only checks may be SKIP. Exit code 1 means a
  build/run check failed.

.EXAMPLE
  pwsh -File scripts/smoke-windows.ps1

.EXAMPLE
  pwsh -File scripts/smoke-windows.ps1 -SkipFullTests -ReportPath .\dist\smoke.md

.EXAMPLE
  pwsh -File scripts/smoke-windows.ps1 -E2E -WintunDll .\wintun.dll
#>
[CmdletBinding()]
param(
    [string]$Go = "go",
    [string]$OutDir = "",
    [string]$ReportPath = "",
    [switch]$SkipFullTests,
    [switch]$E2E,
    [string]$WintunDll = ""
)

$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"

$root = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
if (-not $OutDir) { $OutDir = Join-Path $root "dist\windows-smoke" }
if (-not $ReportPath) { $ReportPath = Join-Path $root "dist\windows-smoke-report.md" }
$OutDir = [System.IO.Path]::GetFullPath($OutDir)
$ReportPath = [System.IO.Path]::GetFullPath($ReportPath)

$script:results = @()
$script:failures = 0

function Add-Result([string]$Status, [string]$Check, [string]$Detail) {
    if (-not $Detail) { $Detail = "ok" }
    $script:results += [pscustomobject]@{ Status = $Status; Check = $Check; Detail = $Detail }
    Write-Host ("smoke-windows: {0,-4} {1,-30} {2}" -f $Status, $Check, $Detail)
}

function Invoke-Check([string]$Name, [scriptblock]$Body) {
    try {
        $detail = & $Body
        Add-Result "PASS" $Name ([string]$detail).Trim()
        return $true
    } catch {
        Add-Result "FAIL" $Name $_.Exception.Message
        $script:failures++
        return $false
    }
}

function Invoke-InRoot([scriptblock]$Body) {
    Push-Location -LiteralPath $root
    try { & $Body } finally { Pop-Location }
}

function Get-MainVersion {
    $main = Join-Path $root "cmd\tun-cake\main.go"
    $m = Select-String -LiteralPath $main -Pattern '^var version = "([^"]+)"'
    if (-not $m -or -not $m.Matches) { throw "cannot find 'var version' in $main" }
    return $m.Matches[0].Groups[1].Value
}

$env:CGO_ENABLED = "0"

$goOK = Invoke-Check "toolchain" {
    $v = (& $Go version 2>&1 | Out-String).Trim()
    if ($LASTEXITCODE -ne 0) { throw "go is not runnable: $v" }
    $hostOS = (& $Go env GOOS | Out-String).Trim()
    $hostArch = (& $Go env GOARCH | Out-String).Trim()
    if ($hostOS -ne "windows") { throw "run this script on Windows (GOOS=$hostOS)" }
    "go=$v host=$hostOS/$hostArch"
}

$version = $null
$versionOK = Invoke-Check "version source" {
    $script:version = Get-MainVersion
    "cmd/tun-cake/main.go version=$($script:version)"
}
if (-not $versionOK) { $version = "0.0.0" } else { $version = $script:version }

$exe = Join-Path $OutDir "bin\tun-cake.exe"
New-Item -ItemType Directory -Force -Path (Split-Path -Parent $exe) | Out-Null

$buildOK = $false
if ($goOK) {
    $buildOK = Invoke-Check "build" {
        $buildLog = Join-Path $OutDir "go-build.log"
        Invoke-InRoot {
            & $Go build ./... 2>&1 | Tee-Object -FilePath $buildLog | Out-Null
            if ($LASTEXITCODE -ne 0) { throw "go build ./... failed (see $buildLog)" }
            & $Go build -trimpath -ldflags "-s -w -X main.version=$version" `
                -o $exe ./cmd/tun-cake 2>&1 | Tee-Object -FilePath $buildLog -Append | Out-Null
            if ($LASTEXITCODE -ne 0) { throw "building tun-cake.exe failed (see $buildLog)" }
        }
        "built $exe"
    }

    $null = Invoke-Check "vet" {
        $vetLog = Join-Path $OutDir "go-vet.log"
        Invoke-InRoot {
            & $Go vet ./... 2>&1 | Tee-Object -FilePath $vetLog | Out-Null
            if ($LASTEXITCODE -ne 0) { throw "go vet ./... failed (see $vetLog)" }
        }
        "go vet ./... ok"
    }

    $null = Invoke-Check "key tests" {
        $testLog = Join-Path $OutDir "key-tests.log"
        Invoke-InRoot {
            & $Go test -count=1 ./internal/clock ./internal/tunio ./tests/contract 2>&1 |
                Tee-Object -FilePath $testLog | Out-Null
            if ($LASTEXITCODE -ne 0) { throw "clock/tunio/contract tests failed (see $testLog)" }
        }
        "clock + tunio + contract ok"
    }

    if (-not $SkipFullTests) {
        $null = Invoke-Check "full tests" {
            $fullLog = Join-Path $OutDir "full-tests.log"
            Invoke-InRoot {
                & $Go test -count=1 ./... 2>&1 |
                    Tee-Object -FilePath $fullLog | Out-Null
                if ($LASTEXITCODE -ne 0) { throw "go test ./... failed (see $fullLog)" }
            }
            "go test ./... ok"
        }
    } else {
        Add-Result "SKIP" "full tests" "-SkipFullTests"
    }
}

if ($buildOK) {
    $null = Invoke-Check "run -version" {
        $got = (& $exe -version 2>&1 | Out-String).Trim()
        if ($LASTEXITCODE -ne 0) { throw "tun-cake.exe -version exit=$LASTEXITCODE" }
        if ($got -ne $version) { throw "got '$got', want '$version'" }
        "tun-cake $got"
    }

    $dll = $null
    if ($WintunDll) {
        if (Test-Path -LiteralPath $WintunDll) {
            $dll = (Resolve-Path -LiteralPath $WintunDll).Path
        } else {
            Add-Result "FAIL" "wintun.dll argument" "not found: $WintunDll"
            $script:failures++
        }
    } else {
        $candidate = Join-Path (Split-Path -Parent $exe) "wintun.dll"
        if (Test-Path -LiteralPath $candidate) { $dll = $candidate }
    }

    if (-not $dll) {
        $null = Invoke-Check "run without wintun.dll" {
            $errFile = Join-Path $OutDir "missing-dll.err.log"
            $outFile = Join-Path $OutDir "missing-dll.out.log"
            $daemonArgs = @(
                "-run", "-tun", "tun-cake-smoke0", "-mtu", "1500",
                "-rate", "0", "-socket=", "-trace-dir=", "-metrics-listen=",
                "-log-level", "error"
            )
            $p = Start-Process -FilePath $exe -ArgumentList $daemonArgs -PassThru `
                -NoNewWindow -RedirectStandardError $errFile -RedirectStandardOutput $outFile
            if (-not $p.WaitForExit(20000)) {
                try { $p.Kill() } catch { }
                throw "daemon did not exit within 20s without wintun.dll"
            }
            if ($p.ExitCode -eq 0) {
                throw "daemon exited 0 without wintun.dll; the driver error is swallowed"
            }
            $stderr = Get-Content -LiteralPath $errFile -Raw -ErrorAction SilentlyContinue
            if ($stderr -notmatch "wintun") {
                throw "error does not mention wintun: $(([string]$stderr).Trim())"
            }
            "exit=$($p.ExitCode), hint=wintun.dll"
        }
    } else {
        Add-Result "SKIP" "run without wintun.dll" "wintun.dll present: $(Split-Path -Leaf $dll)"

        $isAdmin = $false
        try {
            $isAdmin = ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole(
                [Security.Principal.WindowsBuiltInRole]::Administrator)
        } catch { }

        if ($E2E -and $isAdmin) {
            $null = Invoke-Check "real wintun e2e" {
                $e2e = Join-Path $root "scripts\e2e-windows.ps1"
                & powershell -NoProfile -ExecutionPolicy Bypass -File $e2e `
                    -TunCakeExe $exe -WintunDll $dll 2>&1 | Out-Null
                if ($LASTEXITCODE -ne 0) { throw "e2e-windows.ps1 failed (exit=$LASTEXITCODE)" }
                "scripts/e2e-windows.ps1 passed"
            }
        } elseif ($E2E) {
            Add-Result "SKIP" "real wintun e2e" "session is not elevated"
        } else {
            Add-Result "SKIP" "real wintun e2e" "opt in with -E2E in an elevated session"
        }
    }
} else {
    Add-Result "SKIP" "runtime checks" "build did not succeed"
}

# A failed build makes later run checks meaningless; record the report anyway.
$status = "PASS"
if ($script:failures -gt 0) {
    $status = "FAIL"
} elseif (($script:results | Where-Object { $_.Status -eq "SKIP" }).Count -gt 0) {
    $status = "PASS (with skips)"
}

$now = (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")
$os = [System.Environment]::OSVersion.VersionString
$ps = $PSVersionTable.PSVersion.ToString()
$branch = "unknown"
$commit = "unknown"
if (Get-Command git -ErrorAction SilentlyContinue) {
    try {
        $b = (& git -C $root rev-parse --abbrev-ref HEAD 2>$null | Out-String).Trim()
        if ($LASTEXITCODE -eq 0 -and $b) { $branch = $b }
        $c = (& git -C $root rev-parse --short=12 HEAD 2>$null | Out-String).Trim()
        if ($LASTEXITCODE -eq 0 -and $c) { $commit = $c }
    } catch { }
}
$rows = foreach ($r in $script:results) {
    "| $($r.Status) | $($r.Check) | $(([string]$r.Detail) -replace '\|', '\|') |"
}
$lines = @(
    "# tun-cake Windows build/run smoke",
    "",
    "- date: $now",
    "- host: $os ($($env:PROCESSOR_ARCHITECTURE))",
    "- powershell: $ps",
    "- branch/commit: $branch / $commit",
    "- version: $version",
    "- result: **$status**",
    "",
    "| result | check | evidence |",
    "|---|---|---|"
) + $rows
New-Item -ItemType Directory -Force -Path (Split-Path -Parent $ReportPath) | Out-Null
$lines | Set-Content -LiteralPath $ReportPath -Encoding UTF8

Write-Host "smoke-windows: report: $ReportPath"
if ($script:failures -gt 0) {
    Write-Host "smoke-windows: FAIL ($($script:failures) check(s))"
    exit 1
}
Write-Host "smoke-windows: $status"
exit 0
