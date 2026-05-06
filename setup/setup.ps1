#Requires -Version 5.1
<#
.SYNOPSIS
  Ensure Go 1.22+ and bee-happy/server dependencies are ready, then build the app.

.DESCRIPTION
  - Detects `go` on PATH (version >= 1.22).
  - On Windows, optionally installs Go via winget (non-interactive flags) if missing.
  - Runs `go mod download` and `go build` in bee-happy/server.

.PARAMETER SkipGoInstall
  If set, do not attempt winget install when Go is missing (only print hints).

.EXAMPLE
  .\setup\setup.ps1
  .\setup\setup.ps1 -SkipGoInstall
#>
[CmdletBinding()]
param(
    [switch] $SkipGoInstall
)

$ErrorActionPreference = "Stop"

function Refresh-PathFromMachine {
    $machine = [Environment]::GetEnvironmentVariable("Path", "Machine")
    $user = [Environment]::GetEnvironmentVariable("Path", "User")
    if ($machine) { $env:Path = "$machine;$user" } else { $env:Path = $user }
    # Common Go install location if still not on PATH
    $goBin = "C:\Program Files\Go\bin"
    if (Test-Path $goBin) {
        if ($env:Path -notlike "*${goBin}*") {
            $env:Path = "$goBin;$env:Path"
        }
    }
}

function Test-GoOnPath {
    return [bool](Get-Command go -ErrorAction SilentlyContinue)
}

function Get-GoVersionTuple {
    if (-not (Test-GoOnPath)) {
        return $null
    }
    $prev = $ErrorActionPreference
    $ErrorActionPreference = "SilentlyContinue"
    try {
        $raw = (& go version 2>&1 | Out-String).Trim()
    } finally {
        $ErrorActionPreference = $prev
    }
    if (-not $raw -or $raw -match "not recognized") { return $null }
    if ($raw -match "go(\d+)\.(\d+)") {
        return @{ Major = [int]$Matches[1]; Minor = [int]$Matches[2]; Raw = $raw }
    }
    return $null
}

function Test-GoMinimum {
    $t = Get-GoVersionTuple
    if ($null -eq $t) { return $false }
    if ($t.Major -gt 1) { return $true }
    if ($t.Major -eq 1 -and $t.Minor -ge 22) { return $true }
    return $false
}

$SetupDir = $PSScriptRoot
$BeeHappyRoot = Split-Path -Parent $SetupDir
$ServerDir = Join-Path $BeeHappyRoot "server"

if (-not (Test-Path $ServerDir)) {
    Write-Error "Expected server directory at: $ServerDir"
}

Write-Host "Bee-happy root: $BeeHappyRoot" -ForegroundColor Cyan
Write-Host "Server dir:    $ServerDir" -ForegroundColor Cyan

if (-not (Test-GoMinimum)) {
    Write-Warning "Go 1.22+ not found or too old."
    if ($SkipGoInstall) {
        Write-Host ""
        Write-Host "Install Go 1.22+ manually: https://go.dev/dl/" -ForegroundColor Yellow
        Write-Host "Then re-run this script from: $SetupDir" -ForegroundColor Yellow
        Write-Host ""
        exit 1
    }
    $winget = Get-Command winget -ErrorAction SilentlyContinue
    if (-not $winget) {
        Write-Host "winget not available. Install Go from https://go.dev/dl/ and re-run." -ForegroundColor Yellow
        exit 1
    }
    Write-Host "Installing Go via winget (GoLang.Go)..." -ForegroundColor Cyan
    winget install --id GoLang.Go -e --accept-source-agreements --accept-package-agreements
    Refresh-PathFromMachine
}

if (-not (Test-GoMinimum)) {
    Write-Error "Go 1.22+ still not available. Open a new terminal (PATH refresh) or install from https://go.dev/dl/"
}

$ver = (Get-GoVersionTuple).Raw
Write-Host "Using $ver" -ForegroundColor Green

function Assert-GoExit {
    param([string] $Step)
    if ($LASTEXITCODE -ne 0) {
        throw "$Step failed (exit $LASTEXITCODE)."
    }
}

Push-Location $ServerDir
try {
    Write-Host "`ngo mod tidy ..." -ForegroundColor Cyan
    go mod tidy
    Assert-GoExit "go mod tidy"

    Write-Host "`ngo mod download ..." -ForegroundColor Cyan
    go mod download
    Assert-GoExit "go mod download"

    Write-Host "`ngo build ..." -ForegroundColor Cyan
    $isWin = ($env:OS -match "Windows")
    $exeName = if ($isWin) { "bee-delivery.exe" } else { "bee-delivery" }
    go build -o $exeName .
    Assert-GoExit "go build"

    Write-Host "`nDone. Run the server:" -ForegroundColor Green
    Write-Host "  cd `"$ServerDir`"" -ForegroundColor White
    Write-Host "  .\$exeName" -ForegroundColor White
    Write-Host "  (full name: bee-delivery.exe - include the trailing e)" -ForegroundColor DarkGray
    Write-Host "  # or: go run ." -ForegroundColor DarkGray
}
finally {
    Pop-Location
}
