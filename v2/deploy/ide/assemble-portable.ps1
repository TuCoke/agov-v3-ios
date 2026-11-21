# 把刚编出来的 IDE exe 装进便携目录，并打成 zip。
# 用法：assemble-portable.ps1
#   -IdeRoot      便携目录（默认 E:\Code\AutoAgentIDE-portable）
#   -Exe          编出来的 exe（默认 <repo>\src-tauri\target\release\AutoAgentIDE.exe）
#   -Out          zip 输出（默认 E:\Code\dist\ide\AutoAgentIDE-portable-<version>.zip）
param(
    [string]$IdeRoot = 'E:\Code\AutoAgentIDE-portable',
    [string]$Exe = 'E:\Code\autoagent-ide\target\release\openidea.exe',
    [string]$Out,
    [switch]$NoZip
)

$ErrorActionPreference = 'Stop'
$env:PSModulePath = "C:\Windows\System32\WindowsPowerShell\v1.0\Modules;$env:PSModulePath"

if (-not (Test-Path $Exe)) { throw "找不到 exe: $Exe（先跑 npx tauri build --no-bundle）" }

# 1) 复制 exe（源与目标相同则跳过）
$target = Join-Path $IdeRoot 'AutoAgentIDE.exe'
$srcFull = (Resolve-Path $Exe).Path
if ($srcFull -ne (Join-Path (Resolve-Path $IdeRoot).Path 'AutoAgentIDE.exe')) {
    Copy-Item $Exe $target -Force
}
"exe -> $target  " + [math]::Round((Get-Item $target).Length / 1MB, 1) + " MB"

# 2) 校验工具链
& (Join-Path $PSScriptRoot 'verify-toolchain.ps1') -Root $IdeRoot
if ($LASTEXITCODE -ne 0) { throw '工具链校验未通过' }

# 3) 冒烟：在便携环境里 init + build 一个项目
$tmp = Join-Path ([IO.Path]::GetTempPath()) ('agov-smoke-' + [guid]::NewGuid().ToString('N'))
$agov = Join-Path $IdeRoot 'toolchains\agov\agov.exe'
try {
    & $agov init -dir $tmp | Out-Null
    $env:GOWORK = 'off'
    & $agov build -project $tmp -abi arm64-v8a
    if ($LASTEXITCODE -ne 0) { throw 'agov build 失败' }
    $bin = Get-ChildItem (Join-Path $tmp 'bin') -File -ErrorAction SilentlyContinue | Select-Object -First 1
    if (-not $bin) { throw '没有产出二进制' }
    "smoke OK: " + $bin.Name + "  " + [math]::Round($bin.Length / 1MB, 2) + " MB"
}
finally {
    Remove-Item $tmp -Recurse -Force -ErrorAction SilentlyContinue
}

if ($NoZip) { return }

# 4) 打包
if (-not $Out) {
    $Out = 'E:\Code\dist\ide\AutoAgentIDE-portable-0.1.0.zip'
}
& (Join-Path $PSScriptRoot 'build-portable.ps1') -Root $IdeRoot -Out $Out
