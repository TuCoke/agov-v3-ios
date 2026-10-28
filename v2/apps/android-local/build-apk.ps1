# 一键出 APK —— 编内核 → 铺进 assets → 打包 → (可选)装到设备
#
# 用户拿到的就是这一个文件:装上、点激活、说一句话就能用。内核、原生库、模型、
# 输入法全在 APK 里,他不需要电脑、不需要 adb、不需要再下载任何东西。
#
#   powershell -ExecutionPolicy Bypass -File build-apk.ps1                  # 默认:每个平台各出一个 APK
#   powershell -ExecutionPolicy Bypass -File build-apk.ps1 -Abi x86_64      # 只出雷电模拟器那一个
#   powershell -ExecutionPolicy Bypass -File build-apk.ps1 -Merge           # 合成一个通吃包(体积翻倍)
#
# 【一个架构一个包,不合成一个】带全架构的包 170MB,而每台手机只用得上其中一份。
# 官网上是一张卡片 + 下拉选架构(见 server/site/downloads.json),所以这里一次就得
# 出好几个独立文件。真要"一个包通吃"的,加 -Merge。
#
# 成品都在 app\build\outputs\apk\release\ 下,文件名和 downloads.json 里的 url
# 一字不差(Gomaton-<版本>-<架构>.apk),打完直接传 /exeApk/,不用改名。
param(
  [string[]]$Abi = @("arm64-v8a", "x86_64"),
  [switch]$Merge,            # 所有架构合进同一个 APK(老行为)
  [switch]$Install,          # 打完直接装到连着的设备(多架构时装第一个)
  [switch]$SkipKernel,       # 只重打 APK(内核没改时省 2 分钟)
  [string]$Device = ""       # adb -s 的设备号;留空=唯一设备
)

$ErrorActionPreference = "Stop"

# 【逗号分隔要自己拆】powershell -File 方式传参不解析数组:`-Abi x86_64,x86` 到这里是
# 一个字符串 "x86_64,x86",直接往下传就变成"不支持的 ABI"。拆一下,两种写法都能用。
$Abi = $Abi | ForEach-Object { $_ -split "[,; ]+" } | Where-Object { $_ }
$root   = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)          # 仓库根
$kdir   = Join-Path $root "apps\local-kernel"
$assets = Join-Path $PSScriptRoot "app\src\main\assets"
$adb    = "E:\leidian\LDPlayer9\adb.exe"
if (-not (Test-Path $adb)) { $adb = Join-Path $root "tools\adb\adb.exe" }

function Say($m) { Write-Host "  $m" }
function Step($m) { Write-Host "`n[$m]" -ForegroundColor Cyan }

# 内核二进制在 assets 里叫什么(和 activator/Deploy.java 里的名字必须一致)。
#
# 【这张表的变量名不能叫 $BIN】PowerShell 的变量名**大小写不敏感** —— 循环里
# 一句 `$bin = ...` 会把整张表覆盖成一个字符串,于是第一个架构好好的、第二个
# 架构报"内核不存在",而打出来的路径只剩目录没有文件名。踩过一次,别再改回去。
$KERNEL_BIN = @{ "arm64-v8a" = "kernel-arm64.bin"; "x86_64" = "kernel-amd64.bin";
                 "armeabi-v7a" = "kernel-arm.bin"; "x86" = "kernel-386.bin" }

# 要随内核一起铺过去的原生库。
#
# 【为什么加 .bin 后缀】aapt 会把 assets 里的 .so 当原生库处理/压缩,取出来就不完整了。
# 改个后缀让它当普通文件原样打包 —— AutoAgent 上踩过这个坑。
$LIBS = @("libopencv_java4.so", "libyolo.so", "libppocr.so", "libc++_shared.so")

# ---------- 0. 前置检查 ----------
# 【失败要在这儿挡住,不能等到半路】下面每一步都要几十秒,而这些东西缺了
# 报出来的都是难懂的第三方错误(go 的 embed 报错、gradle 的 AAPT 报错)。
Step "检查料件"

# 输入法:内嵌进内核二进制(go:embed),内核起来后自己 pm install。
# 【为什么必须有】模型要往输入框里打中文,而安卓的 shell 只能发 ASCII 键码 ——
# 中文只能靠一个能收 commitText 的输入法。缺了它"发一条内容是…的笔记"这类任务全废。
$imeApk = Join-Path $kdir "internal\app\resources\ADBKeyboard.apk"
if (-not (Test-Path $imeApk)) {
  throw "缺输入法: $imeApk`n从 third_party\adbkeyboard\ADBKeyboard.apk 拷一份过去"
}
Say ("输入法 ADBKeyboard.apk  " + [math]::Round((Get-Item $imeApk).Length/1KB) + " KB(内嵌进内核,装机后自动安装)")

if (-not (Test-Path "C:\Users\Public\jdk17")) { throw "缺 JDK17: C:\Users\Public\jdk17" }
Say "JDK17 OK"

# Shizuku 安装包:免电脑激活唯一的路,必须随包带(见下面铺 assets 那一段的注释)。
# 不进 git(是别人的二进制),从缓存目录取;没有就说清楚上哪下。
$shzApk = "C:\Users\Public\shizuku\shizuku-v13.6.0.apk"
if (-not (Test-Path $shzApk)) {
  throw ("缺 Shizuku 安装包: $shzApk`n" +
         "下载(官方发布页,原样不要改):`n" +
         "  https://github.com/RikkaApps/Shizuku/releases")
}
Say ("Shizuku " + [math]::Round((Get-Item $shzApk).Length/1MB, 2) + " MB(随包带,用户不用另外下)")

# 每个架构的料在这儿先点一遍名。
# 【为什么要提前点】库缺一个 gradle 照样打得出包,装到手机上才崩(dlopen 失败),
# 那时候文件已经发出去了。而且现在一次打好几个包,让第三轮才炸等于白等十分钟。
foreach ($a in $Abi) {
  if (-not $KERNEL_BIN.ContainsKey($a)) {
    throw "不支持的 ABI: $a(只有 " + (($KERNEL_BIN.Keys | Sort-Object) -join " / ") + ")"
  }
  $libSrc = Join-Path $root "device\android\resources\libs\$a"
  foreach ($l in $LIBS) {
    if (-not (Test-Path (Join-Path $libSrc $l))) {
      throw "缺少原生库: $libSrc\$l`n($a 这个架构的原生库没编齐 —— 要么先补库,要么用 -Abi 只打有料的那几个)"
    }
  }
}
Say ("要打的架构: " + ($Abi -join ", ") + $(if ($Merge) { "(合成一个包)" } else { "(各出一个包)" }))

# ---------- 1. 编内核 ----------
if (-not $SkipKernel) {
  Step "编内核"
  foreach ($a in $Abi) {
    Say "$a ..."
    & powershell -ExecutionPolicy Bypass -File (Join-Path $kdir "build.ps1") -Abi $a
    if ($LASTEXITCODE -ne 0) { throw "内核编译失败: $a" }
  }
} else {
  Step "跳过内核编译(-SkipKernel)"
}

# ---------- 铺架构相关的料(每打一个包调一次) ----------
# 每一轮只留这一轮要的架构:留着别的架构,APK 会白背几十兆,而且手机上有可能
# 挑到一个半新半旧的组合(内核新、so 旧 → 加载即崩)。
function Stage-Abi([string[]]$abis) {
  Get-ChildItem $assets -Directory -ErrorAction SilentlyContinue |
    Where-Object { $KERNEL_BIN.ContainsKey($_.Name) } | Remove-Item -Recurse -Force

  foreach ($a in $abis) {
    $dst = Join-Path $assets $a
    New-Item -ItemType Directory -Force -Path $dst | Out-Null

    $srcBin = Join-Path $kdir $KERNEL_BIN[$a]
    if (-not (Test-Path $srcBin -PathType Leaf)) { throw "内核不存在或不是文件: $srcBin(先不要加 -SkipKernel)" }
    $dstBin = Join-Path $dst "kernel.bin"
    # 【目标若已是目录,必须先删】Copy-Item 遇到"目标是已存在的目录"会把文件【拷进去】,
    # 于是 assets 里永远没有 kernel.bin,而错误要等到手机上才冒出来("铺资源失败: x86/kernel.bin")。
    # 这个空目录本身就是上一次拷错(源是目录、又没 -Recurse)留下的。
    if (Test-Path $dstBin -PathType Container) { Remove-Item $dstBin -Recurse -Force }
    Copy-Item $srcBin $dstBin -Force
    # 打包时就把这种错炸出来:少一个 kernel.bin,用户那边看到的是一句莫名的架构/资源错误。
    if (-not (Test-Path $dstBin -PathType Leaf) -or (Get-Item $dstBin).Length -lt 1MB) {
      throw "铺内核失败: $dstBin"
    }

    $libSrc = Join-Path $root "device\android\resources\libs\$a"
    foreach ($l in $LIBS) {
      $p = Join-Path $libSrc $l
      if (-not (Test-Path $p)) { throw "缺少原生库: $p" }
      Copy-Item $p (Join-Path $dst "$l.bin") -Force
    }
    $mb = [math]::Round(((Get-ChildItem $dst | Measure-Object Length -Sum).Sum / 1MB), 1)
    Say "$a  → $mb MB"
  }
}

# ---------- 2. 语音模型(离线 ASR) ----------
# 下面这些料和架构无关(语音模型、YOLO/OCR 模型、utils.dex),几个包共用一份,
# 所以只铺一次 —— 铺一次 42MB,三个架构就是三次,没必要。
# 【Vosk 要求 assets/model-cn 里有一个 uuid 文件】它靠这个值判断"要不要重新解包到私有目录";
# 内容不变就不重复拷那 42MB。所以每次打包写一个新的 uuid —— 换了模型能保证生效。
#
# 模型本身不进 git(42MB 二进制),从缓存目录取;没有就报清楚怎么拿。
Step "铺语音模型"
$voskZip = "C:\Users\Public\vosk\vosk-model-small-cn-0.22.zip"
$voskDst = Join-Path $assets "model-cn"
if (-not (Test-Path $voskZip)) {
  throw "缺语音模型: $voskZip`n下载:https://alphacephei.com/vosk/models/vosk-model-small-cn-0.22.zip"
}
if (-not (Test-Path (Join-Path $voskDst "am\final.mdl"))) {
  Remove-Item $voskDst -Recurse -Force -ErrorAction SilentlyContinue
  $tmp = Join-Path $env:TEMP ("vosk-" + [guid]::NewGuid().ToString("N"))
  Expand-Archive -Path $voskZip -DestinationPath $tmp -Force
  # zip 里带一层 vosk-model-small-cn-0.22/,铺出去时要去掉那一层
  $inner = Get-ChildItem $tmp -Directory | Select-Object -First 1
  New-Item -ItemType Directory -Force -Path $voskDst | Out-Null
  Copy-Item (Join-Path $inner.FullName "*") $voskDst -Recurse -Force
  Remove-Item $tmp -Recurse -Force -ErrorAction SilentlyContinue
}
[guid]::NewGuid().ToString() | Set-Content -Path (Join-Path $voskDst "uuid") -NoNewline -Encoding ascii
$mb = [math]::Round(((Get-ChildItem $voskDst -Recurse | Measure-Object Length -Sum).Sum / 1MB), 1)
Say "model-cn → $mb MB(离线中文语音)"

# 模型(YOLO / OCR):所有架构共用一份,别按架构复制。
$mSrc = Join-Path $root "device\android\resources\models"
if (Test-Path $mSrc) {
  $mDst = Join-Path $assets "models"
  New-Item -ItemType Directory -Force -Path $mDst | Out-Null
  Copy-Item (Join-Path $mSrc "*") $mDst -Recurse -Force
  $mb = [math]::Round(((Get-ChildItem $mDst -Recurse | Measure-Object Length -Sum).Sum / 1MB), 1)
  Say "models → $mb MB"
}

# utils.dex(Java 框架桥):内核里也内嵌了一份,这里再铺一份是给"内核还没跑起来"
# 的时候用的(壳自己要用桥点掉安装确认框之类)。两份必须同源,所以都从 agent/resources 拷。
Copy-Item (Join-Path $root "device\android\resources\utils.dex") (Join-Path $assets "utils.dex") -Force

# Shizuku 安装包 —— 随包带,用户不用再自己去 GitHub 找。
#
# 【为什么非带不可】免电脑激活只剩 Shizuku 这一条路(安卓 11+ 不借电脑拿 shell,
# 系统只留了"无线调试 + 一次六位配对码",而那一次让用户在 Shizuku 里做)。
# 让不懂的用户自己去 GitHub 下 APK,基本等于劝退。
#
# 【原样分发,一个字节都不改】Shizuku 是 Apache-2.0,允许原样再分发;不改动它
# 还有一个好处:签名是 Rikka 本人的,用户以后照常能从商店/GitHub 升级同一个应用。
# (它的附加限制是"不许拿 Shizuku 的名字/图标/包名当自己的",我们没有。)
Copy-Item $shzApk (Join-Path $assets "shizuku.apk") -Force
Say ("shizuku.apk → " + [math]::Round((Get-Item $shzApk).Length / 1MB, 2) + " MB(随包带,免得用户自己去下)")

# ---------- 3. 一个架构打一个 APK ----------
$env:JAVA_HOME = "C:\Users\Public\jdk17"
$outDir = Join-Path $PSScriptRoot "app\build\outputs\apk\release"

# 成品名带版本和架构:发出去之后一眼知道是哪一版、能装在什么机器上。
# 版本号从 build.gradle 读,别在这儿写第二份(两处不一致时发出去的文件名会骗人)。
$ver = "0.1.0"
$gradleFile = Join-Path $PSScriptRoot "app\build.gradle"
$vm = Select-String -Path $gradleFile -Pattern 'versionName\s+"([^"]+)"' | Select-Object -First 1
if ($vm) { $ver = $vm.Matches[0].Groups[1].Value }

# 【打完的包要先挪走存着】release 目录是 gradle 自己的产物目录,它每次执行打包任务
# 都会把"不是这次产出的"文件清掉 —— 所以第二轮打完,第一轮那个 APK 就没了(实测)。
# 每轮打完先搬到临时目录,全部打完再一起放回 release 目录,这样几个架构才能并排躺着。
$hold = Join-Path $env:TEMP ("gomaton-apk-" + $PID)
New-Item -ItemType Directory -Force -Path $hold | Out-Null

# 每一轮 = 一个 APK。默认一个架构一轮;-Merge 就只有一轮、把所有架构装进去。
$rounds = New-Object System.Collections.ArrayList
if ($Merge) { [void]$rounds.Add(@($Abi)) } else { foreach ($a in $Abi) { [void]$rounds.Add(@($a)) } }

$made = @()      # 成了的:@{ path; abi; size }
$failed = @()    # 砸了的:一行说明。【一轮砸了不许拖垮其他轮】—— 打三个包要十几分钟,
                 # 第二个架构缺料就把第一个也扔掉,等于白等。

foreach ($round in $rounds) {
  $tag = $round -join "-"
  # 【文件名在这儿算一次,gradle 那边照着出】名字要和官网 downloads.json 的 url
  # 一字不差,所以不再"打完再改名" —— 那一步是人工的、漏了就传上去 404。
  $name = "Gomaton-" + $ver + "-" + $tag + ".apk"
  $out  = Join-Path $outDir $name
  Step "打 APK: $tag"
  try {
    Stage-Abi $round

    # 【先把这一轮的目标文件删掉】不删的话:gradle 若判定"没变化"就不重跑,留在那儿的
    # 是上一轮的包,而我们只会看到"文件在、没报错" —— 架构对不上还查不出来。
    # 删了之后产物缺失,gradle 一定重跑。只删这一个,别的架构的成品要留着。
    Remove-Item $out -Force -ErrorAction SilentlyContinue

    # 【出 release,不是 debug】发布件要用我们自己那把固定的钥匙签(见 app/build.gradle
    # 里 signingConfigs 的注释):debug 签名是每台电脑各自生成的,换台机器打的包在用户
    # 手机上会被判成"另一个应用" —— 装不上去,也覆盖不了他手里那个。
    & (Join-Path $PSScriptRoot "gradlew.bat") -p $PSScriptRoot assembleRelease "-PgomatonAbi=$tag" -q
    if ($LASTEXITCODE -ne 0) { throw "gradle assembleRelease 失败" }

    if (-not (Test-Path $out -PathType Leaf)) {
      throw "没出包: $out(gradle 说成功了,但文件不在 —— 多半是 build.gradle 里的 outputFileName 改过了)"
    }
    $size = [math]::Round((Get-Item $out).Length / 1MB, 1)
    Copy-Item $out (Join-Path $hold $name) -Force     # 存一份,免得被下一轮的 gradle 清掉
    Say "→ $name  ($size MB)"
    $made += ,@{ path = $out; abi = $tag; size = $size; name = $name }
  } catch {
    $msg = $_.Exception.Message
    $failed += "$tag  —  $msg"
    Write-Host "  !! $tag 这一轮失败: $msg" -ForegroundColor Red
    Write-Host "     (其他架构继续打,最后一起汇总)" -ForegroundColor DarkGray
  }
}

# 把存着的都放回 release 目录 —— 到这里 gradle 已经不会再跑了,放回去就不会被清。
foreach ($m in $made) {
  if (-not (Test-Path $m.path -PathType Leaf)) { Copy-Item (Join-Path $hold $m.name) $m.path -Force }
}
Remove-Item $hold -Recurse -Force -ErrorAction SilentlyContinue

Write-Host ""
Write-Host "======================================================" -ForegroundColor Green
Write-Host "  打包完成:$($made.Count) 个 APK" -ForegroundColor Green
Write-Host "======================================================" -ForegroundColor Green
foreach ($m in $made) {
  $hint = switch ($m.abi) {
    "arm64-v8a"   { "真手机(2019 年后的安卓机全是这个)" }
    "x86_64"      { "电脑模拟器(雷电 / MuMu / 夜神)" }
    "armeabi-v7a" { "老安卓机(32 位)" }
    "x86"         { "老模拟器(32 位)" }
    default       { "" }
  }
  Write-Host ("  {0,-38} {1,6} MB   {2}" -f $m.name, $m.size, $hint)
}
Write-Host "  目录: $outDir"
Write-Host "  (这个目录归 gradle 管:以后只单独打一个架构时,它会把别的架构那个清掉 ——"
Write-Host "   要留档就打完先传走/拷走)"
Write-Host ""

# 和官网的下载列表对一遍名字。
# 【为什么要对】文件名和 downloads.json 里的 url 必须一字不差,而那两处在两个仓库
# 目录里、改一处忘一处不会有任何报错 —— 用户点下载才 404,而且是我们最后才会发现。
$djson = Join-Path $root "server\site\downloads.json"
if (Test-Path $djson) {
  $dtxt = Get-Content $djson -Raw -Encoding UTF8
  $miss = @($made | Where-Object { $dtxt -notmatch [regex]::Escape($_.name) })
  if ($miss.Count -eq 0) {
    Write-Host "  ✓ 文件名和官网 downloads.json 对得上,传上去即可,不用改名" -ForegroundColor Green
  } else {
    Write-Host "  ! 这几个名字在官网 downloads.json 里没有(传上去会 404):" -ForegroundColor Yellow
    foreach ($m in $miss) { Write-Host "      $($m.name)" -ForegroundColor Yellow }
    Write-Host "    去 $djson 把对应 variants 的 url 改成 /exeApk/<上面的文件名>" -ForegroundColor Yellow
  }
  Write-Host ""
}

Write-Host "  每个 APK 里都是全的,装上就能用:"
Write-Host "    - 内核(agent 全部能力)"
Write-Host "    - 输入法 ADBKeyboard(内核启动时自动安装,中文输入靠它)"
Write-Host "    - 离线语音模型(不联网、不要 Key)"
Write-Host "    - 找图/OCR/YOLO 模型 + 原生库"
Write-Host ""
Write-Host "  装到手机:把文件发过去点安装,或者用电脑:"
if ($made.Count -gt 0) { Write-Host ("    adb install -r `"" + $made[0].path + "`"") }
Write-Host "  (MIUI 若报 INSTALL_FAILED_USER_RESTRICTED,先去开发者选项打开「USB 安装」,"
Write-Host "   或改用:adb shell pm install -r -t --user 0 /data/local/tmp/autogov2/g.apk)"
Write-Host "======================================================" -ForegroundColor Green

if ($failed.Count -gt 0) {
  Write-Host ""
  Write-Host "  下面这几个没打出来:" -ForegroundColor Red
  foreach ($f in $failed) { Write-Host "    $f" -ForegroundColor Red }
}

# ---------- 4. 可选:装到设备 ----------
if ($Install -and $made.Count -gt 0) {
  Step "装到设备"
  $d = @(); if ($Device) { $d = @("-s", $Device) }
  & $adb @d install -r -t $made[0].path
  # 悬浮窗权限:模拟器上没人去点那个开关,这里顺手给了(真机上由 App 引导用户开)。
  & $adb @d shell appops set com.gomaton.local SYSTEM_ALERT_WINDOW allow 2>$null
  Say "已安装。点开 App → 激活内核 → 说一句话"
}

# 有失败就以非 0 退出:build.bat 靠 %ERRORLEVEL% 判断,不然它会报「[OK] done」骗人。
if ($failed.Count -gt 0) { exit 1 }
