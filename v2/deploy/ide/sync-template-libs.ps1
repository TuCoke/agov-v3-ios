# 把原生库从 Android payload 拷进便携模板（libs 不进 git）。
# 用法：sync-template-libs.ps1 [-IdeRoot E:\Code\AutoAgentIDE-portable]
param([string]$IdeRoot = 'E:\Code\AutoAgentIDE-portable')

$ErrorActionPreference = 'Stop'
$repo = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)   # v2/
$payload = Join-Path $repo 'apps\console\src-tauri\target\release\payload\agent\resources\libs'
$tpl = Join-Path $IdeRoot 'templates\android-app\resources\libs'
if (-not (Test-Path $payload)) { throw "找不到 payload 原生库: $payload" }

foreach ($abi in @('arm64-v8a', 'x86_64')) {
    $dst = Join-Path $tpl $abi
    New-Item -ItemType Directory -Force -Path $dst | Out-Null
    foreach ($so in @('libopencv_java4.so', 'libyolo.so', 'libppocr.so', 'libc++_shared.so')) {
        $p = Join-Path $payload "$abi\$so"
        if (Test-Path $p) { Copy-Item $p (Join-Path $dst $so) -Force }
    }
    $kit = Join-Path $repo "apps\sdk\examples\resources\libs\$abi\libagovkit.so"
    if (Test-Path $kit) { Copy-Item $kit (Join-Path $dst 'libagovkit.so') -Force }
    $n = (Get-ChildItem $dst -File -ErrorAction SilentlyContinue).Count
    "  $abi : $n 个 .so"
}
"OK 模板原生库已同步"
