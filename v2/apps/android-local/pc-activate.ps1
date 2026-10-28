# 脱机版「借一次电脑激活」—— 插上数据线跑一次,之后手机自己就能用了。
#
# 【为什么需要这一步】安卓 11+ 想在没有电脑的情况下拿到 shell 身份,系统只留了
# "无线调试 + 一次六位配对码"这一条路。而那个码只能在系统配对框还在屏幕上时提交,
# 2026-09-26 在小米 12S Pro / HyperOS 上实测:三条填码入口全被系统堵死
#   · 悬浮窗   —— 配对框那一屏 mForceHideNonSystemOverlayWindow=true,强制隐藏
#   · 自建输入框 —— 一打开 Settings 就 onStop,配对会话当场作废
#   · 通知内联回复 —— 这个 ROM 压根不渲染输入框,RemoteInput 送过来是空的
# 所以对这类 ROM,借一次电脑是目前最省事、最可靠的办法。
#
# 【这个脚本自己不干激活的活】它只做一件事:把 adb 的 5555 端口打开。
# 真正的部署(铺内核、铺原生库、起进程)全在 App 里,那套逻辑已经在跑、不该复制一份到这儿
# —— 两份必然有一天不一致,而不一致的表现是"电脑装的能用、手机自己激活的不能用"。
param(
  [string]$Device = "",      # adb -s 的设备号;留空 = 唯一设备
  [switch]$NoInstall         # 不要自动安装同目录下的 APK
)

$ErrorActionPreference = "Stop"
$PKG = "com.gomaton.local"

function Say ($m) { Write-Host "  $m" }
function Step($m) { Write-Host "`n[$m]" -ForegroundColor Cyan }
function Bad ($m) { Write-Host "  $m" -ForegroundColor Red }
function Good($m) { Write-Host "  $m" -ForegroundColor Green }

# ---------- 找 adb ----------
# 顺序:脚本同目录 > 仓库 tools > PATH。发给用户时把 adb.exe 放在 tools\adb\ 下一起打包。
$adb = $null
foreach ($p in @(
    (Join-Path $PSScriptRoot "tools\adb\adb.exe"),
    (Join-Path (Split-Path -Parent $PSScriptRoot) "tools\adb\adb.exe"))) {
  if (Test-Path $p) { $adb = $p; break }
}
if (-not $adb) {
  $c = Get-Command adb -ErrorAction SilentlyContinue
  if ($c) { $adb = $c.Source }
}
if (-not $adb) { throw "找不到 adb.exe —— 把它放到脚本旁边的 tools\adb\ 里" }

$d = @(); if ($Device) { $d = @("-s", $Device) }

# 【adb 往 stderr 写一行就会炸】这个脚本开了 $ErrorActionPreference='Stop',
# 而 PowerShell 在这个模式下会把原生命令的 stderr 当成【终止错误】抛出来。
# 偏偏 adbd 重启那几秒 adb 必然报 "device not found" —— 不兜住的话脚本当场死掉,
# 而报出来的是一大段 NativeCommandError,完全看不出只是"等一下就好"。
function Adb([string[]]$a) {
  $old = $ErrorActionPreference
  $ErrorActionPreference = 'SilentlyContinue'
  try { return ((& $adb @a 2>&1 | Out-String)).Trim() }
  finally { $ErrorActionPreference = $old }
}

# ---------- 1. 等手机 ----------
Step "找手机"
Say "用的 adb: $adb"
$list = (& $adb devices) -split "`r?`n" | Where-Object { $_ -match "\S+\s+(device|unauthorized)$" }
if (-not $list) {
  Bad "没看到手机。检查:数据线插好、开发者选项里的「USB 调试」打开、"
  Bad "弹出「要允许 USB 调试吗」时点【允许】(建议勾上「一律允许」)。"
  exit 1
}
if ($list -match "unauthorized") {
  Bad "手机连上了但没授权 —— 看手机屏幕,「要允许 USB 调试吗」点【允许】,然后重跑本脚本。"
  exit 1
}
$model = Adb ($d + @("shell", "getprop ro.product.model"))
Good "已连上: $($model.Trim())"

# ---------- 2. 装 APK(同目录有就装) ----------
if (-not $NoInstall) {
  $apk = Get-ChildItem (Join-Path $PSScriptRoot "Gomaton-*.apk") -ErrorAction SilentlyContinue |
         Sort-Object LastWriteTime -Descending | Select-Object -First 1
  if ($apk) {
    Step "装 App"
    Say $apk.Name
    # 【不用 adb install】MIUI/HyperOS 的「USB 安装」开关会把它拒掉(INSTALL_FAILED_USER_RESTRICTED),
    # 而 push + pm install 走的是另一条路,不受那个开关管。
    & $adb @d push $apk.FullName /data/local/tmp/autogov2/gomaton.apk | Out-Null
    $r = (& $adb @d shell "pm install -r -t --user 0 /data/local/tmp/autogov2/gomaton.apk") -join ''
    if ($r -match "Success") { Good "装好了" } else { Bad "安装失败: $r"; exit 1 }
  }
}

# ---------- 3. 打开 5555 ----------
Step "打开调试端口"
# App 里内置了一个 adb 客户端,它连 127.0.0.1:5555 就能拿到 shell 身份去铺内核。
# 【这一步只有电脑能做】App 自己开不了这个端口 —— 开它要的就是 shell 身份,是个死循环。
& $adb @d tcpip 5555 2>&1 | ForEach-Object { Say $_ }

# 【tcpip 之后必须等设备回来,不能立刻读属性】这条命令会把 adbd 重启掉,
# USB 那头要重新握手 —— 那几秒里设备是 offline / unauthorized,
# 马上 getprop 得到的是 "device unauthorized",看起来像端口没开,其实只是没等。
# 有的机器还会在重启后再弹一次「允许 USB 调试」。
Say "adbd 正在重启,等它回来…"
$port = ""
$said = $false
for ($i = 0; $i -lt 30; $i++) {
  Start-Sleep -Seconds 1
  $st = Adb ($d + @("get-state"))
  if ($st -notmatch 'device') {
    if ($st -match 'unauthorized' -and -not $said) {
      Say "手机上弹了「允许 USB 调试」的话,点【允许】…"; $said = $true
    }
    continue
  }
  $port = Adb ($d + @("shell", "getprop service.adb.tcp.port"))
  if ($port -eq "5555") { break }
}
if ($port -ne "5555") {
  Bad "端口没开起来(现在是 '$port')。"
  Bad "看手机:有没有「要允许 USB 调试吗」的框没点?点【允许】后重跑本脚本。"
  exit 1
}
Good "5555 已打开"

# ---------- 4. 让 App 自己去激活 ----------
Step "让 App 激活内核"
[void](Adb ($d + @("shell", "am start -n $PKG/.MainActivity")))
Write-Host ""
Write-Host "  >>> 现在看手机 <<<" -ForegroundColor Yellow
Write-Host "  1. 打开的 Gomaton 界面里点【激活内核】"
Write-Host "  2. 手机会弹「要允许 USB 调试吗」—— 点【允许】"
Write-Host "     (勾上「一律允许使用这台计算机进行调试」,以后就不用再点了)"
Write-Host ""
Say "等内核起来(最多 90 秒)…"

$ok = $false
for ($i = 0; $i -lt 45; $i++) {
  $pid0 = Adb ($d + @("shell", "pidof kernel.bin"))
  if ($pid0) { $ok = $true; break }
  Start-Sleep -Seconds 2
}

Write-Host ""
if ($ok) {
  Write-Host "======================================================" -ForegroundColor Green
  Good "激活成功 —— 内核已经在手机上跑起来了"
  Write-Host "======================================================" -ForegroundColor Green
  Say "现在可以拔掉数据线。去 App 的「设置」里填一个模型 Key,就能用了。"
  Write-Host ""
  Say "【关于重启】手机重启后 5555 会关掉,内核也会停。但你的授权是永久的:"
  Say "打开「开发者选项 → 无线调试」,回 App 点一次「激活内核」就能直连,不用再配对、"
  Say "也不用再接电脑。App 拿到权限后还会自己把无线调试打开。"
} else {
  Write-Host "======================================================" -ForegroundColor Red
  Bad "内核没起来"
  Write-Host "======================================================" -ForegroundColor Red
  Say "挨个看一眼:"
  Say "  · 手机上那个「要允许 USB 调试吗」点【允许】了吗?没点的话 App 连不上 5555"
  Say "  · App 界面上的提示卡写的是什么?它会直接说卡在哪一步"
  Say "  · 存储空间够吗(要约 100MB)"
  Say "看详细日志:  $adb logcat -s Gomaton"
  exit 1
}
