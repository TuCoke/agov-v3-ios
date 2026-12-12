$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot

Write-Host "== 1. Building React frontend ==" -ForegroundColor Cyan
Push-Location (Join-Path $root "desktop\frontend")
pnpm build
if ($LASTEXITCODE -ne 0) { throw "frontend build failed" }
Pop-Location

Write-Host "== 2. Building agov-cloud.exe (pure Go, CGO_ENABLED=0) ==" -ForegroundColor Cyan
$env:CGO_ENABLED = "0"
$outDir = Join-Path $root "out"
New-Item -ItemType Directory -Force -Path $outDir | Out-Null
$outExe = Join-Path $outDir "agov-cloud.exe"

$goExe = "C:\Program Files\Go\bin\go.exe"
if (-not (Test-Path $goExe)) { $goExe = "go" }
# -H windowsgui：隐藏控制台窗口，桌面端只保留一个 UI 窗口（日志写入 %APPDATA%\AGOVCloud\agov-cloud.log）
& $goExe -C (Join-Path $root "desktop") build -trimpath -ldflags="-s -w -H windowsgui" -o $outExe ./cmd/agov-cloud
if ($LASTEXITCODE -ne 0) { throw "go build failed" }

$info = Get-Item $outExe
Write-Host "== Done: $($info.FullName) ($([Math]::Round($info.Length / 1MB, 2)) MB) ==" -ForegroundColor Green
