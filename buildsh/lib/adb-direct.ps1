<#
adb 直连模式：把手机上的 127.0.0.1:<端口> 转发到本机，agent 就能连本地服务端，
控制台里显示 conn=adb（不走公网、不需要手机联网）。

【为什么需要这个脚本】
`adb reverse` 是【一次性】的，下面这些情况都会把它清掉，而界面上只表现为"设备消失了"：
  - adb server 重启（adb kill-server / 插拔时自动重启）
  - USB 拔掉再插
  - 换了 USB 口 / 换了 adb 版本
所以"装完能用、过一会儿就没了"不是 agent 挂了，是隧道没了。
这个脚本负责建立 + 守护（-Watch 每 20 秒补一次）。

用法：
  .\adb-direct.ps1                 # 给所有连着的设备建隧道并验证
  .\adb-direct.ps1 -Watch          # 守护模式：掉了就补（Ctrl+C 退出）
  .\adb-direct.ps1 -Port 9091      # 换端口
  .\adb-direct.ps1 -Serial xxx     # 只对某台设备
#>
param(
  [int]$Port = 19093,
  [string]$Serial = "",
  [switch]$Watch,
  [int]$IntervalSeconds = 20,
  [switch]$NoPause
)

$ErrorActionPreference = "Stop"

function Say($t) { Write-Host $t }
function Step($t) { Write-Host ""; Write-Host "=== $t ===" -ForegroundColor Cyan }
function Ok($t) { Write-Host "  [OK] $t" -ForegroundColor Green }
function Warn($t) { Write-Host "  [注意] $t" -ForegroundColor Yellow }
function Fail($t) { Write-Host "  [失败] $t" -ForegroundColor Red }

function Resolve-Adb {
  $candidates = @(
    $env:AGOV_ADB,
    (Join-Path $PSScriptRoot "..\..\tools\adb\adb.exe"),
    "C:\Users\Public\android-sdk\platform-tools\adb.exe",
    (Join-Path $env:LOCALAPPDATA "Android\Sdk\platform-tools\adb.exe"),
    "D:\leidian\LDPlayer4\adb.exe"
  ) | Where-Object { $_ }
  foreach ($c in $candidates) { if (Test-Path $c) { return (Resolve-Path $c).Path } }
  $cmd = Get-Command adb -ErrorAction SilentlyContinue
  if ($cmd) { return $cmd.Source }
  return $null
}

function Get-Devices($adb) {
  $out = & $adb devices 2>&1 | Select-Object -Skip 1
  return @($out | Where-Object { $_ -match "\sdevice$" } | ForEach-Object { ($_ -split "\s+")[0] })
}

function Ensure-Reverse($adb, $dev) {
  # 先看现有的，缺了才补 —— 反复 delete/insert 会打断正在用的连接
  $list = & $adb -s $dev reverse --list 2>&1
  $want = "tcp:$Port tcp:$Port"
  if ($list -match [regex]::Escape($want)) { return "已存在" }
  & $adb -s $dev reverse "tcp:$Port" "tcp:$Port" 2>&1 | Out-Null
  $after = & $adb -s $dev reverse --list 2>&1
  if ($after -match [regex]::Escape($want)) { return "已建立" }
  return "失败"
}

$adb = Resolve-Adb
if (-not $adb) { Fail "找不到 adb（设 AGOV_ADB 或装 platform-tools）"; exit 1 }
Say "adb: $adb"
Say "端口: $Port（手机上的 127.0.0.1:$Port → 本机 $Port）"

$loop = 0
while ($true) {
  $loop++
  if ($loop -eq 1) { Step "检查设备与隧道" }
  $devices = Get-Devices $adb
  if ($Serial) { $devices = @($devices | Where-Object { $_ -eq $Serial }) }
  if ($devices.Count -eq 0) {
    Fail "没有连着的设备（adb devices 为空）"
  } else {
    foreach ($dev in $devices) {
      $state = Ensure-Reverse $adb $dev
      $time = Get-Date -Format "HH:mm:ss"
      if ($state -eq "失败") { Fail "[$time] $dev 隧道建立失败" }
      else { Ok "[$time] $dev 隧道$state" }
    }
  }
  if (-not $Watch) { break }
  Start-Sleep -Seconds $IntervalSeconds
}

if ($Watch) { Say "守护中，每 $IntervalSeconds 秒检查一次；Ctrl+C 退出" }

Say ""
Say "现在让手机上的 agent 指向本地（把 PORT / 卡密 / 设备id 换成实际的）："

# 这行命令行里同时有单引号和方括号，用可展开字符串拼接，别塞进一个大字符串里
$pkillPattern = "'[a]gent[^ ]*\.bin'"
$sample = "  adb -s <设备> shell su -c `"pkill -f $pkillPattern; cd /data/local/tmp; " +
          "LD_LIBRARY_PATH=/data/local/tmp nohup ./agent.bin -server ws://127.0.0.1:$Port/agent " +
          "-token <卡密> -id <设备id> >>/data/local/tmp/agent.log 2>&1 &`""
Say $sample
Say "连上后控制台里的 conn 会显示 adb（不走公网）。"

if (-not $NoPause -and $env:AGOV_NOPAUSE -ne "1" -and -not $Watch) {
  Write-Host "按任意键关闭…"; $null = $Host.UI.RawUI.ReadKey("NoEcho,IncludeKeyDown")
}
