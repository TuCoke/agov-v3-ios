# ROM 备份 / 刷机 工具 —— 小米 A/B GKI 设备(cupid / fuxi 等)
# 铁律:刷机前必查 BL 解锁(fastboot getvar unlocked);绝不执行任何 lock 命令。
# 用法:双击同目录 rom-tool.bat(别直接跑 ps1,编码/执行策略走 bat 薄壳)

$Root = $PSScriptRoot
if(-not $Root){ $Root = Split-Path -Parent $MyInvocation.MyCommand.Path }
$BackupDir = Join-Path $Root "backups"
if(-not(Test-Path $BackupDir)){ New-Item -ItemType Directory -Force -Path $BackupDir | Out-Null }

# ---------- 定位 adb / fastboot(排除 system32 那个 49 字节假 fastboot)----------
function Find-Adb {
  $cands = @("E:\Code\autogov1\tools\adb\adb.exe", (Join-Path $Root "adb.exe"))
  $g = Get-Command adb -ErrorAction SilentlyContinue; if($g){ $cands += $g.Source }
  foreach($p in $cands){ if($p -and (Test-Path $p)){ return (Resolve-Path $p).Path } }
  return $null
}
function Find-Fastboot {
  $cands = @(
    "$env:USERPROFILE\.autogov\platform-tools\platform-tools\fastboot.exe",
    "C:\Users\hb\.autogov\platform-tools\platform-tools\fastboot.exe",
    (Join-Path $Root "fastboot.exe")
  )
  $g = Get-Command fastboot -ErrorAction SilentlyContinue; if($g){ $cands += $g.Source }
  foreach($p in $cands){
    if($p -and (Test-Path $p) -and ((Get-Item $p).Length -gt 100000)){ return (Resolve-Path $p).Path }
  }
  return $null
}
$ADB = Find-Adb
$FB  = Find-Fastboot

function AdbSerial {
  if(-not $ADB){ return $null }
  foreach($l in (& $ADB devices 2>$null)){ if($l -match "^(\S+)\s+device$"){ return $Matches[1] } }
  return $null
}
function FbSerial {
  if(-not $FB){ return $null }
  foreach($l in (& $FB devices 2>$null)){ if($l -match "^(\S+)\s+fastboot$"){ return $Matches[1] } }
  return $null
}
function IsUnlocked {
  if(-not $FB){ return $false }
  return ((& $FB getvar unlocked 2>&1 | Out-String) -match "unlocked:\s*yes")
}
function EnsureFastboot {
  if(FbSerial){ return $true }
  $s = AdbSerial
  if($s){ Write-Host "  重启进 fastboot ..."; & $ADB -s $s reboot bootloader | Out-Null; Start-Sleep 6 }
  else   { Write-Host "  手机不在系统,请手动进 fastboot(长按电源10-15s强关 -> 松开 -> 按住音量下)" }
  for($i=0;$i -lt 40;$i++){ if(FbSerial){ return $true }; Start-Sleep 3 }
  return $false
}
function PickFile($prompt){
  $p = (Read-Host $prompt); if($p){ $p = $p.Trim().Trim('"') }
  if($p -and (Test-Path $p)){ return $p }
  Write-Host "  文件不存在: $p"; return $null
}

# ---------- 功能 ----------
function Do-Status {
  $as = AdbSerial; $fs = FbSerial
  if($as){
    Write-Host "  状态: [系统]  设备: $as"
    Write-Host ("  机型: {0}   内核: {1}" -f ((& $ADB -s $as shell getprop ro.product.device).Trim()), ((& $ADB -s $as shell uname -r).Trim()))
    Write-Host "  提示: 系统里 getprop 的锁状态可能被隐藏模块伪造,查真锁请用本工具 [6] 进 fastboot 再看 [1]"
  } elseif($fs){
    Write-Host "  状态: [fastboot]  设备: $fs"
    $o = (& $FB getvar unlocked 2>&1 | Out-String)
    $line = (($o -split "`n") | Where-Object { $_ -match "unlocked" }) -join " "
    Write-Host ("  BL 真实状态: " + $line.Trim())
  } else {
    Write-Host "  未检测到设备。系统里开 USB 调试,或进 fastboot。"
  }
}

function Do-Backup {
  $s = AdbSerial
  if(-not $s){ Write-Host "  需要手机在系统 + 已 root(用 dd 读分区)。先开机。"; return }
  $slot = (& $ADB -s $s shell getprop ro.boot.slot_suffix 2>$null); if($slot){ $slot = $slot.Trim() } else { $slot = "_a" }
  $model = (& $ADB -s $s shell getprop ro.product.device 2>$null); if($model){ $model = $model.Trim() } else { $model = "dev" }
  $ts = Get-Date -Format "yyyyMMdd-HHmmss"
  $dst = Join-Path $BackupDir "$model$slot-$ts"
  New-Item -ItemType Directory -Force -Path $dst | Out-Null
  Write-Host "  设备: $model  槽位: $slot"
  foreach($part in @("boot","vbmeta")){
    $img = "$part$slot"
    Write-Host "  备份 $img ..."
    & $ADB -s $s shell "su -c 'dd if=/dev/block/by-name/$img of=/sdcard/$img.img'" 2>&1 | Out-Null
    & $ADB -s $s pull "/sdcard/$img.img" (Join-Path $dst "$img.img") | Out-Null
    & $ADB -s $s shell "su -c 'rm -f /sdcard/$img.img'" 2>&1 | Out-Null
    if(Test-Path (Join-Path $dst "$img.img")){ Write-Host "   OK $img.img" } else { Write-Host "   !! $img 备份失败(需 root)" }
  }
  Write-Host "  备份完成 -> $dst"
}

function Do-FlashBoot([bool]$disableAvb){
  $boot = PickFile "  拖入 / 输入 boot.img 路径"
  if(-not $boot){ return }
  $vb = $null
  if($disableAvb){
    Write-Host "  禁 AVB 需要 vbmeta.img(可用备份里的 vbmeta_a.img)"
    $vb = PickFile "  拖入 / 输入 vbmeta.img 路径"
    if(-not $vb){ return }
  }
  if(-not(EnsureFastboot)){ Write-Host "  没能进 fastboot,取消。"; return }
  if(-not(IsUnlocked)){ Write-Host "  !! BL 未解锁(unlocked != yes)-> 取消刷机(铁律:不硬刷、不回锁)"; return }
  if($disableAvb){ Write-Host "  禁 AVB:刷 vbmeta ..."; & $FB --disable-verity --disable-verification flash vbmeta "$vb" }
  Write-Host "  刷 boot ..."; & $FB flash boot "$boot"
  Write-Host "  重启 ..."; & $FB reboot
  Write-Host "  完成,等手机开机(起不来就用 [5] 还原备份)。"
}

function Do-Restore {
  $dirs = @(Get-ChildItem $BackupDir -Directory -ErrorAction SilentlyContinue | Sort-Object LastWriteTime -Descending)
  if($dirs.Count -eq 0){ Write-Host "  没有备份,先用 [2] 备份。"; return }
  Write-Host "  可用备份(新->旧):"
  for($i=0;$i -lt $dirs.Count;$i++){ Write-Host ("   [{0}] {1}" -f $i, $dirs[$i].Name) }
  $idx = Read-Host "  选备份编号"
  if(-not($idx -match '^\d+$') -or [int]$idx -ge $dirs.Count){ Write-Host "  无效编号"; return }
  $d = $dirs[[int]$idx].FullName
  $boot = Get-ChildItem $d -Filter "boot*.img" | Select-Object -First 1
  $vb   = Get-ChildItem $d -Filter "vbmeta*.img" | Select-Object -First 1
  if(-not $boot){ Write-Host "  该备份没有 boot.img"; return }
  if(-not(EnsureFastboot)){ Write-Host "  没能进 fastboot,取消。"; return }
  if(-not(IsUnlocked)){ Write-Host "  !! BL 未解锁 -> 取消(铁律)"; return }
  if($vb){ Write-Host "  刷回 vbmeta ..."; & $FB flash vbmeta "$($vb.FullName)" }
  Write-Host "  刷回 boot ..."; & $FB flash boot "$($boot.FullName)"
  Write-Host "  重启 ..."; & $FB reboot
  Write-Host "  已还原原系统,等开机。"
}

# ---------- 主菜单 ----------
if(-not $ADB){ Write-Host "!! 找不到 adb.exe(检查 E:\Code\autogov1\tools\adb\)" }
if(-not $FB){  Write-Host "!! 找不到真 fastboot.exe(检查 ~/.autogov/platform-tools/platform-tools/)" }

while($true){
  Write-Host ""
  Write-Host "==================================================="
  Write-Host "    ROM 备份 / 刷机 工具   (小米 A/B GKI)"
  Write-Host "    铁律: 刷机前必查 BL 解锁, 绝不回锁"
  Write-Host "---------------------------------------------------"
  $as = AdbSerial; $fs = FbSerial
  if($as){ Write-Host "    当前设备: $as  [系统]" }
  elseif($fs){ Write-Host "    当前设备: $fs  [fastboot]" }
  else { Write-Host "    当前设备: 未检测到(插手机 / 开USB调试 / 进fastboot)" }
  Write-Host "---------------------------------------------------"
  Write-Host "    [1] 查看设备 + BL 真实锁状态"
  Write-Host "    [2] 备份 boot + vbmeta   (需系统 + root)"
  Write-Host "    [3] 刷 boot.img          (查解锁, 不回锁)"
  Write-Host "    [4] 禁 AVB 刷 boot.img   (刷 vbmeta 关验证 + 刷 boot)"
  Write-Host "    [5] 还原备份             (选一个备份刷回)"
  Write-Host "    [6] 重启到 fastboot"
  Write-Host "    [7] 重启到系统"
  Write-Host "    [0] 退出"
  Write-Host "==================================================="
  $c = (Read-Host "    选择").Trim()
  if($c -eq "0"){ break }
  switch($c){
    "1" { Do-Status }
    "2" { Do-Backup }
    "3" { Do-FlashBoot $false }
    "4" { Do-FlashBoot $true }
    "5" { Do-Restore }
    "6" { $s=AdbSerial; if($s){ & $ADB -s $s reboot bootloader } else { Write-Host "  手机不在系统(已在 fastboot 就不用)" } }
    "7" { if(FbSerial){ & $FB reboot } else { $s=AdbSerial; if($s){ & $ADB -s $s reboot } else { Write-Host "  未检测到设备" } } }
    default { Write-Host "  无效选择" }
  }
}
Write-Host "  已退出。"
