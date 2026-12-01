# 构建 agov.exe（真身 SDK 加密内嵌，安装目录不放源码）
#
# 做法（与 autogo.exe 同类）：
#   1) cmd/sdkpack 把 sdk/script 压成 zip，再用随机 AES-256-GCM 密钥加密
#      → cmd/agov/assets/sdk.bin + cmd/agov/sdkkey_gen.go（每次构建新密钥）
#   2) go build -tags embedded → agov.exe 里只有密文
#   3) 运行时内存解密 → 解到 %TEMP%\agov-sdk-xxxx → 编译 → 自动删除
#
# 用法：build-agov.ps1 [-Out ..\dist\agov\agov.exe] [-KeepIntermediates]
param(
    [string]$Out = '',
    [switch]$KeepIntermediates
)

$ErrorActionPreference = 'Stop'
$here = Split-Path -Parent $MyInvocation.MyCommand.Path      # v2/deploy/ide
$v2 = (Resolve-Path (Join-Path $here '..\..')).Path          # v2
$real = Join-Path $v2 'sdk\script'
$assets = Join-Path $v2 'cmd\agov\assets'
$payload = Join-Path $assets 'sdk.bin'
$stubPayload = Join-Path $assets 'stub.bin'
$stub = Join-Path $v2 'sdk/stub'
$keyFile = Join-Path $v2 'cmd\agov\sdkkey_gen.go'
if (-not $Out) { $Out = Join-Path $v2 'dist\agov\agov.exe' }

if (-not (Test-Path $real)) { throw "找不到真身 SDK: $real" }
New-Item -ItemType Directory -Force -Path $assets | Out-Null
New-Item -ItemType Directory -Force -Path (Split-Path -Parent $Out) | Out-Null

$env:GOWORK = 'off'
$env:CGO_ENABLED = '0'

# Check the generated stub before embedding either payload.
Push-Location (Join-Path $v2 'apps/sdk/generators/stubgen')
try {
    & go run . -src $real -dst $stub -check
    if ($LASTEXITCODE -ne 0) { throw 'SDK stub is stale' }
}
finally { Pop-Location }

# 1) 打包 + 加密（每次生成新密钥）
Push-Location $v2
try {
    & go run ./cmd/sdkpack -src $real -out $payload -key $keyFile -stub $stub -stub-out $stubPayload
    if ($LASTEXITCODE -ne 0) { throw "sdkpack 失败" }

    # 2) 嵌入并构建
    & go build -tags embedded -trimpath -ldflags '-s -w' -o $Out ./cmd/agov
    if ($LASTEXITCODE -ne 0) { throw "go build 失败" }
}
finally { Pop-Location }

$size = [math]::Round((Get-Item $Out).Length / 1MB, 2)
"agov.exe: $Out  ($size MB)"

# 3) 自检：二进制里不应出现明文源码；载荷不是可解 zip
$bytes = [IO.File]::ReadAllBytes($Out)
$text = [Text.Encoding]::UTF8.GetString($bytes)
foreach ($needle in @('package motion', 'package device', 'func Tap', 'motion/motion.go')) {
    if ($text.Contains($needle)) { throw "内嵌仍可见明文源码片段: $needle" }
}
$magic = [IO.File]::ReadAllBytes($payload)[0..3]
if ($magic[0] -eq 0x50 -and $magic[1] -eq 0x4B) { throw "载荷仍是 zip（未加密）" }
"自检: 无明文源码、载荷为密文 ✅"

# 4) 清理中间产物（避免仓库里出现密钥/密文）
if (-not $KeepIntermediates) {
    Remove-Item $payload,$stubPayload -Force -ErrorAction SilentlyContinue
    Remove-Item $keyFile -Force -ErrorAction SilentlyContinue
}
