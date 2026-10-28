# flash-magisk.ps1 —— 一键把 Gomaton Agent 的 Magisk 模块刷进已 root(Magisk)的手机。
# 由 一键刷入.bat(纯 ASCII 薄壳)调起;中文提示都放这里(.bat 不能带中文)。
# 做的事:找 adb/zip -> 逐台设备:验 root + 验 Magisk 环境完整 -> push -> magisk --install-module -> reboot -> 等回来验证 agent 自启。
param(
  [string]$Zip,        # 模块 zip;默认找本脚本同目录 agov-magisk.zip,再找开发机 pub 目录
  [switch]$NoReboot    # 只装不重启(装完手动重启才会自启 agent)
)
$ErrorActionPreference = 'Stop'
$here = Split-Path -Parent $MyInvocation.MyCommand.Path

function Find-Adb {
  $cands = @(
    (Join-Path $here '..\..\tools\adb\adb.exe'),          # 仓库 tools\adb(与正在跑的 server 同版本)
    'C:\Users\Public\android-sdk\platform-tools\adb.exe'
  )
  foreach ($p in $cands) { if (Test-Path $p) { return (Resolve-Path $p).Path } }
  return 'adb'
}
$ADB = Find-Adb

if (-not $Zip) {
  $cands = @(
    (Join-Path $here 'agov-magisk.zip'),
    'F:\BaiduNetdiskDownload\MIUI V11.0.3.0.ODBCNXM\_agov_build_pub\agov-magisk.zip'
  )
  $Zip = $cands | Where-Object { Test-Path $_ } | Select-Object -First 1
}
if (-not $Zip -or -not (Test-Path $Zip)) {
  Write-Host "[X] 找不到模块 zip。把 agov-magisk.zip 放到本脚本同目录,或用 -Zip 指定路径。" -ForegroundColor Red
  Write-Host "    (zip 里带 token,故意不放进 git 仓库;用 build-magisk.ps1 现打一个)" -ForegroundColor DarkGray
  exit 1
}
Write-Host "[i] adb = $ADB"
Write-Host "[i] zip = $Zip"

# 已授权的 fastboot? 不,这里要的是正常 adb(device)模式
$serials = (& $ADB devices) | ForEach-Object { $_.Trim() } |
  Where-Object { $_ -match '^(\S+)\s+device$' } | ForEach-Object { $matches[1] }
if (-not $serials) {
  Write-Host "[X] 没有已授权的 adb 设备。插上手机、开 USB 调试、并在手机上点『允许』,再重试。" -ForegroundColor Red
  exit 1
}
Write-Host "[i] 设备:$($serials -join ', ')"

# 找一个能拿 root 的 su 调用前缀(重装前后位置会变:PATH 或 /debug_ramdisk)
function Get-Su($s) {
  foreach ($p in @('su -c','/debug_ramdisk/su -c')) {
    $r = (& $ADB -s $s shell "$p id" 2>&1) -join "`n"
    if ($r -match 'uid=0') { return $p }
  }
  return $null
}

$installed = @()
foreach ($s in $serials) {
  Write-Host "`n===== 设备 $s =====" -ForegroundColor Cyan
  $su = Get-Su $s
  if (-not $su) {
    Write-Host "[X] $s 没 root(Magisk)。先给这台装好 Magisk 并授权(第一次会在手机弹授权框),再重试。" -ForegroundColor Red
    continue
  }
  # 踩过的坑:MAGISKBIN(/data/adb/magisk)空时 --install-module 会报 Incomplete、且模块开机不自启
  $mb = (& $ADB -s $s shell "$su 'ls /data/adb/magisk/util_functions.sh'" 2>&1) -join "`n"
  if ($mb -notmatch 'util_functions') {
    Write-Host "[X] $s 的 Magisk 环境不完整(/data/adb/magisk 缺文件),现在装会失败。" -ForegroundColor Red
    Write-Host "    下一步:手机上打开 Magisk App -> 安装 -> 直接安装(推荐),重启后再跑本脚本。" -ForegroundColor Yellow
    continue
  }
  Write-Host "[>] 推送模块..."
  & $ADB -s $s push $Zip /data/local/tmp/agov-magisk.zip | Out-Null
  Write-Host "[>] 安装模块(magisk --install-module)..."
  $out = & $ADB -s $s shell "$su 'magisk --install-module /data/local/tmp/agov-magisk.zip'" 2>&1
  $out | ForEach-Object { Write-Host "    $_" -ForegroundColor DarkGray }
  if (($out -join "`n") -match '- Done') {
    Write-Host "[OK] $s 模块已安装。" -ForegroundColor Green
    $installed += $s
  } else {
    Write-Host "[X] $s 安装失败(见上方输出)。" -ForegroundColor Red
  }
}

if (-not $installed) { Write-Host "`n没有成功安装的设备。" -ForegroundColor Red; exit 1 }

if ($NoReboot) {
  Write-Host "`n[i] 已加 -NoReboot:未重启;重启后 agent 才会开机自启。" -ForegroundColor Yellow
  exit 0
}

Write-Host "`n[>] 重启已安装的设备使其生效..." -ForegroundColor Cyan
foreach ($s in $installed) { & $ADB -s $s reboot }

foreach ($s in $installed) {
  Write-Host "`n[..] 等 $s 重启并开机自启 agent..." -ForegroundColor Cyan
  & $ADB -s $s wait-for-device
  $deadline = (Get-Date).AddSeconds(150)
  do { Start-Sleep -Seconds 3; $bc = (& $ADB -s $s shell "getprop sys.boot_completed" 2>&1).Trim() } while ($bc -ne '1' -and (Get-Date) -lt $deadline)
  Start-Sleep -Seconds 35
  $su = Get-Su $s
  $apid = ((& $ADB -s $s shell "$su 'pidof agent.bin'" 2>&1) -join ' ').Trim()
  if ($apid -match '\d') {
    Write-Host "[OK] $s agent 已开机自启(pid=$apid),正连回服务端。" -ForegroundColor Green
  } else {
    Write-Host "[!] $s 重启后暂未见 agent(可能还在起)。稍后看手机 /data/local/tmp/agent.log。" -ForegroundColor Yellow
  }
}
Write-Host "`n完成。可在手机 Magisk App 的模块页看到『Gomaton Agent (云控)』,随时停用/删除。" -ForegroundColor Green
