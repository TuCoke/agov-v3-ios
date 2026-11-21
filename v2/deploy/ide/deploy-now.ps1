# 真机一键验收：连上手机后直接跑这个（双击 .bat 也行）。
# 用法：powershell -ExecutionPolicy Bypass -File deploy-now.ps1 [-Abi arm64-v8a] [-Serial <设备号>]
param(
    [string]$Abi = 'arm64-v8a',
    [string]$Serial
)

$ErrorActionPreference = 'Stop'
$env:PSModulePath = "C:\Windows\System32\WindowsPowerShell\v1.0\Modules;$env:PSModulePath"
$here = Split-Path -Parent $MyInvocation.MyCommand.Path

# 1) 先看清楚设备状态
$adb = 'E:\Code\AutoAgentIDE-portable\toolchains\android\platform-tools\adb.exe'
"== adb devices =="
& $adb devices -l

$online = @()
foreach ($line in (& $adb devices)) {
    if ($line -match '^(\S+)\s+device$') { $online += $Matches[1] }
}
if ($online.Count -eq 0) {
    ""
    "没有 online 的设备。常见原因与处理："
    "  1) 手机屏幕没解锁 → 解锁后点「允许 USB 调试」（勾选始终允许）"
    "  2) MIUI：开发者选项 → 撤销 USB 调试授权 → 重新插线"
    "  3) 关掉再打开「USB 调试」和「USB 调试（安全设置）」"
    "  4) 换 USB 口 / 换数据线（只充电的线不行）"
    "  5) adb 显示 offline：拔掉手机，重插，再看一次"
    exit 1
}

""
"== 开始构建并部署（$Abi）=="
& (Join-Path $here 'verify-deploy.ps1') -Abi $Abi -Serial $Serial
exit $LASTEXITCODE
