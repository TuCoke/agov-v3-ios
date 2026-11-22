# 构建 agov.exe（内嵌真身 SDK，安装目录不放源码）
#
# 做法（和 autogo.exe 同一思路）：
#   1) 把 apps/sdk/go（真身）压成 cmd/agov/assets/sdk.zip
#   2) go build -tags embedded → agov.exe 里带上 sdk.zip
#   3) 运行时解到 %TEMP%\agov-sdk-xxxx，编译完自动删除
#
# 用法：build-agov.ps1 [-Out ..\dist\agov\agov.exe] [-KeepZip]
param(
    [string]$Out = '',
    [switch]$KeepZip
)

$ErrorActionPreference = 'Stop'
$here = Split-Path -Parent $MyInvocation.MyCommand.Path      # v2/deploy/ide
$v2 = (Resolve-Path (Join-Path $here '..\..')).Path          # v2
$real = Join-Path $v2 'apps\sdk\go'
$assets = Join-Path $v2 'cmd\agov\assets'
$zip = Join-Path $assets 'sdk.zip'
if (-not $Out) { $Out = Join-Path $v2 'dist\agov\agov.exe' }

if (-not (Test-Path $real)) { throw "找不到真身 SDK: $real" }
New-Item -ItemType Directory -Force -Path $assets | Out-Null
New-Item -ItemType Directory -Force -Path (Split-Path -Parent $Out) | Out-Null

# 1) 打包真身（zip 内是相对路径，解压即为 SDK 根）
if (Test-Path $zip) { Remove-Item $zip -Force }
$staging = Join-Path $env:TEMP ('agov-sdk-zip-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Force -Path $staging | Out-Null
try {
    robocopy $real $staging /E /XD .git /NFL /NDL /NJH /NJS /NP | Out-Null
    if ($LASTEXITCODE -ge 8) { throw "robocopy 失败 $LASTEXITCODE" }
    Compress-Archive -Path (Join-Path $staging '*') -DestinationPath $zip -CompressionLevel Optimal
}
finally {
    Remove-Item $staging -Recurse -Force -ErrorAction SilentlyContinue
}
"真身已打包: $zip  " + [math]::Round((Get-Item $zip).Length / 1KB, 1) + " KB"

# 2) 嵌入并构建
$env:GOWORK = 'off'
$env:CGO_ENABLED = '0'
Push-Location $v2
try {
    & go build -tags embedded -trimpath -ldflags '-s -w' -o $Out ./cmd/agov
    if ($LASTEXITCODE -ne 0) { throw "go build 失败" }
}
finally { Pop-Location }

$size = [math]::Round((Get-Item $Out).Length / 1MB, 2)
"agov.exe: $Out  ($size MB)"

# 3) 清理中间 zip（不留在仓库里）
if (-not $KeepZip) { Remove-Item $zip -Force }

# 4) 自检：二进制里不应出现真身源码的明文片段
$bytes = [IO.File]::ReadAllBytes($Out)
$text = [Text.Encoding]::UTF8.GetString($bytes)
foreach ($needle in @('package motion', 'Package motion 触控与按键')) {
    if ($text.Contains($needle)) { throw "内嵌仍可见明文源码片段: $needle" }
}
"自检: 未发现明文 SDK 源码片段 ✅"
