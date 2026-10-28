# 把打好的 Gomaton 模块通过 adb 装到【已 root(KernelSU/ReSukiSU)】的手机上。
# 用法:
#   powershell -File install-to-phone.ps1                 # 装到唯一连着的手机
#   powershell -File install-to-phone.ps1 -Serial 6301f9c4
#   powershell -File install-to-phone.ps1 -NoReboot       # 装完不自动重启
param(
  [string]$Zip     = "$PSScriptRoot\dist\gomaton-agent.zip",
  [string]$Serial  = '',
  [switch]$NoReboot
)
$ErrorActionPreference = 'Stop'
$adb = "C:\Users\hb\.autogov\platform-tools\platform-tools\adb.exe"
if (-not (Test-Path $adb)) { $adb = (Get-Command adb -EA SilentlyContinue).Source }
if (-not $adb) { throw "找不到 adb" }
if (-not (Test-Path $Zip)) { throw "找不到模块 zip:$Zip —— 先跑 pack-module.ps1 打包" }

# 选设备
$dev = @()
if ($Serial) { $dev = @('-s', $Serial) }
else {
  $lines = (& $adb devices) -split "`n" | Where-Object { $_ -match "`tdevice$" }
  if ($lines.Count -eq 0) { throw "没有连着的手机(adb devices 为空)" }
  if ($lines.Count -gt 1) { throw "连了多台手机,请用 -Serial 指定一台" }
  $Serial = ($lines[0] -split "`t")[0]; $dev = @('-s', $Serial)
}
Write-Host "目标手机:$Serial"

# 确认 root(KernelSU)
$id = & $adb @dev shell "su -c id" 2>&1
if ($id -notmatch "uid=0") { throw "这台手机没 root(su 不可用):$id" }

Write-Host "推送模块 zip..."
& $adb @dev push $Zip /data/local/tmp/gomaton-agent.zip | Out-Null

Write-Host "ksud 安装模块..."
$ksud = '/data/adb/ksu/bin/ksud'
& $adb @dev shell "su -c '$ksud module install /data/local/tmp/gomaton-agent.zip'" 2>&1 | Select-Object -Last 6

if ($NoReboot) {
  Write-Host ""
  Write-Host "装好了(未重启)。手动重启手机后生效。"
} else {
  Write-Host ""
  Write-Host "重启手机使模块生效..."
  & $adb @dev shell "su -c reboot" 2>&1 | Out-Null
  Write-Host "已发送重启。开机后:在 ReSukiSU 管理器打开 Gomaton 模块的 WebUI 填 token。"
}
