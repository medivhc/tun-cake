#Requires -RunAsAdministrator
<#
.SYNOPSIS
  Optional real-Wintun packet-forwarding smoke test for tun-cake (W-30).

.DESCRIPTION
  Starts tun-cake.exe on a Wintun adapter, assigns 10.99.0.1/24 to that
  adapter, sends UDP packets to 10.99.0.2, then asserts that the daemon's
  tun_cake_packets_total counter advanced. Requires Windows 10/11, an elevated
  PowerShell, a matching wintun.dll and an unused 10.99.0.0/24 subnet.

  When -EvidenceJson is supplied, a PASS run writes a
  tun-cake.v05-platform-evidence/v1 W7 bundle (machine, tun-cake.exe version
  and SHA-256, command, timestamp and raw log tokens) for
  `scripts/v05-platform-evidence.sh validate --file BUNDLE.json`.

  This script is intentionally outside CI: CI has no Wintun driver or
  administrator adapter. The regular `go test ./...` suite covers the Wintun
  ring semantics with a fake session and VirtualClock.
#>
[CmdletBinding()]
param(
    [string]$TunCakeExe = (Join-Path (Split-Path -Parent $PSScriptRoot) "bin\tun-cake.exe"),
    [string]$WintunDll = (Join-Path (Split-Path -Parent $PSScriptRoot) "wintun.dll"),
    [string]$TunName = "tun-cake0",
    [int]$Mtu = 1500,
    [string]$LocalAddress = "10.99.0.1",
    [string]$RemoteAddress = "10.99.0.2",
    [int]$MetricsPort = 19090,
    [int]$PacketCount = 200,
    [switch]$RemoveAdapter,
    [string]$EvidenceJson = ""
)

$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"
$adapter = $null
$process = $null
$ipAdded = $false
$scriptCommand = "scripts/e2e-windows.ps1 -TunCakeExe `"$TunCakeExe`" -WintunDll `"$WintunDll`" -TunName $TunName -Mtu $Mtu -LocalAddress $LocalAddress -RemoteAddress $RemoteAddress -MetricsPort $MetricsPort -PacketCount $PacketCount"
if ($EvidenceJson) {
    $scriptCommand += " -EvidenceJson `"$EvidenceJson`""
}

function Wait-ForAdapter {
    param([string]$Name, [int]$TimeoutSeconds = 15)
    $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
    do {
        $found = Get-NetAdapter -Name $Name -ErrorAction SilentlyContinue
        if ($found) { return $found }
        Start-Sleep -Milliseconds 250
    } while ((Get-Date) -lt $deadline)
    throw "Wintun adapter '$Name' did not appear within $TimeoutSeconds s"
}

try {
    if (-not (Test-Path -LiteralPath $TunCakeExe)) {
        throw "tun-cake.exe not found: $TunCakeExe (build with: go build -o bin\tun-cake.exe .\cmd\tun-cake)"
    }
    if (-not (Test-Path -LiteralPath $WintunDll)) {
        throw "wintun.dll not found: $WintunDll (download the matching x64 DLL from https://www.wintun.net/)"
    }

    $exeDir = Split-Path -Parent (Resolve-Path -LiteralPath $TunCakeExe)
    $dllName = Split-Path -Leaf $WintunDll
    $exeFull = (Resolve-Path -LiteralPath $exeDir).Path
    $exePath = (Resolve-Path -LiteralPath $TunCakeExe).Path
    $dllSource = (Resolve-Path -LiteralPath $WintunDll).Path
    $targetDll = Join-Path $exeFull $dllName
    if ($dllSource -ne $targetDll) {
        Copy-Item -LiteralPath $dllSource -Destination $targetDll -Force
    }

    $logDir = Join-Path $env:TEMP "tun-cake-w30"
    New-Item -ItemType Directory -Force -Path $logDir | Out-Null
    $stderr = Join-Path $logDir "daemon.err.log"
    $stdout = Join-Path $logDir "daemon.out.log"

    $daemonArgs = @(
        "-run",
        "-tun", $TunName,
        "-mtu", "$Mtu",
        "-rate", "0",
        "-metrics-listen", "127.0.0.1:$MetricsPort",
        "-socket=",
        "-trace-dir=",
        "-log-level", "error"
    )
    Write-Host "e2e-windows: starting $TunCakeExe on $TunName"
    $process = Start-Process -FilePath (Resolve-Path -LiteralPath $TunCakeExe).Path `
        -ArgumentList $daemonArgs -PassThru -WindowStyle Hidden `
        -RedirectStandardError $stderr -RedirectStandardOutput $stdout

    $adapter = Wait-ForAdapter -Name $TunName
    $ifIndex = $adapter.ifIndex

    Get-NetIPAddress -InterfaceIndex $ifIndex -AddressFamily IPv4 -ErrorAction SilentlyContinue |
        Where-Object { $_.IPAddress -eq $LocalAddress } |
        Remove-NetIPAddress -Confirm:$false -ErrorAction SilentlyContinue
    New-NetIPAddress -InterfaceIndex $ifIndex -IPAddress $LocalAddress -PrefixLength 24 |
        Out-Null
    $ipAdded = $true
    Set-NetIPInterface -InterfaceIndex $ifIndex -NlMtu $Mtu | Out-Null

    $metricsUrl = "http://127.0.0.1:$MetricsPort/metrics"
    $deadline = (Get-Date).AddSeconds(15)
    do {
        try {
            $null = Invoke-WebRequest -UseBasicParsing -Uri $metricsUrl -TimeoutSec 1
            $ready = $true
        } catch {
            $ready = $false
            Start-Sleep -Milliseconds 250
        }
    } while (-not $ready -and (Get-Date) -lt $deadline)
    if (-not $ready) {
        throw "metrics endpoint did not become ready: $metricsUrl (see $stderr)"
    }

    $udp = New-Object System.Net.Sockets.UdpClient(0)
    try {
        $target = [System.Net.IPEndPoint]::new(
            [System.Net.IPAddress]::Parse($RemoteAddress), 9999)
        $payload = New-Object byte[] 1200
        for ($i = 0; $i -lt $PacketCount; $i++) {
            [void]$udp.Send($payload, $payload.Length, $target)
        }
    } finally {
        $udp.Close()
    }
    Start-Sleep -Seconds 2

    $metrics = (Invoke-WebRequest -UseBasicParsing -Uri $metricsUrl).Content
    # Prometheus numbers are formatted with %g semantics: once the counter
    # reaches 1e6 the daemon writes "1e+06", so match any numeric token and
    # parse it as a float instead of assuming plain digits.
    $match = [regex]::Match($metrics, "(?m)^tun_cake_packets_total\s+(\S+)\s*$")
    if (-not $match.Success) {
        throw "tun_cake_packets_total missing from /metrics (see $stderr)"
    }
    [double]$delivered = 0
    if (-not [double]::TryParse($match.Groups[1].Value,
            [System.Globalization.NumberStyles]::Float,
            [System.Globalization.CultureInfo]::InvariantCulture,
            [ref]$delivered)) {
        throw "tun_cake_packets_total has an unparsable value '$($match.Groups[1].Value)' (see $stderr)"
    }
    if ($delivered -lt $PacketCount) {
        throw "only $([int64]$delivered)/$PacketCount packets reached the engine (see $stderr)"
    }

    $passLine = "e2e-windows: PASS adapter=$TunName packets=$([int64]$delivered)/$PacketCount mtu=$Mtu"
    Write-Host $passLine

    if ($EvidenceJson) {
        $python = $env:PYTHON
        if (-not $python) {
            if (Get-Command python3 -ErrorAction SilentlyContinue) {
                $python = "python3"
            } else {
                $python = "python"
            }
        }
        $evidencePy = Join-Path $PSScriptRoot "v05-platform-evidence.py"
        $exeSha = (Get-FileHash -Algorithm SHA256 -LiteralPath $exePath).Hash.ToLowerInvariant()
        $exeVersion = (& $exePath version | Select-Object -First 1)
        if ($LASTEXITCODE -ne 0 -or -not $exeVersion) {
            throw "cannot read tun-cake.exe version from $exePath"
        }
        $exeVersion = "$exeVersion".Trim()
        $model = $env:COMPUTERNAME
        try {
            $cs = Get-CimInstance Win32_ComputerSystem -ErrorAction Stop
            if ($cs.Model) { $model = $cs.Model }
        } catch { }
        if (-not $model) { $model = "windows-host" }
        $archRaw = $env:PROCESSOR_ARCHITECTURE
        if (-not $archRaw) { $archRaw = "AMD64" }
        $arch = switch ($archRaw.ToUpperInvariant()) {
            "AMD64" { "amd64" }
            "X86" { "x86" }
            "ARM64" { "arm64" }
            default { $archRaw.ToLowerInvariant() }
        }
        $os = "Windows " + [System.Environment]::OSVersion.VersionString
        $executedAt = (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")
        $rawWintun = "wintun.dll loaded from $dllSource"
        $rawCounter = "tun_cake_packets_total $([int64]$delivered)"
        & $python $evidencePy emit --id W7 --status PASS --output $EvidenceJson `
            --machine-model $model --machine-os $os --machine-arch $arch `
            --artifact-name "tun-cake.exe" --artifact-version $exeVersion `
            --artifact-sha256 $exeSha --command $scriptCommand `
            --executed-at $executedAt `
            --raw-log $passLine --raw-log $rawWintun --raw-log $rawCounter
        if ($LASTEXITCODE -ne 0) {
            throw "failed to write evidence bundle: $EvidenceJson"
        }
    }
} catch {
    if ($process -and $process.HasExited) {
        Write-Host "e2e-windows: daemon exited with code $($process.ExitCode)"
    }
    throw
} finally {
    if ($process -and -not $process.HasExited) {
        Stop-Process -Id $process.Id -Force -ErrorAction SilentlyContinue
        Wait-Process -Id $process.Id -Timeout 5 -ErrorAction SilentlyContinue
    }
    if ($ipAdded -and $adapter) {
        Remove-NetIPAddress -InterfaceIndex $adapter.ifIndex -IPAddress $LocalAddress `
            -Confirm:$false -ErrorAction SilentlyContinue
    }
    if ($RemoveAdapter -and $adapter) {
        Remove-NetAdapter -Name $TunName -Confirm:$false -ErrorAction SilentlyContinue
    }
}
