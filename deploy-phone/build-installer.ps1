# 打包"手机端一键安装器",产物输出到 AutoAgent安装包\
#
# 分发对象是【拿到手机的人】,不是我们自己 —— 所以产物必须自带一切:
# adb(不能要求人家装 SDK)、APK、agent 内核和模型。解压即用,不装任何东西。
#
# 用法:
#   .\build-installer.ps1                # 全量(arm64 + x86)
#   .\build-installer.ps1 -NoX86         # 只要真机(arm64),体积砍一半
#   .\build-installer.ps1 -Zip           # 顺便压成一个 zip 好发出去

param(
    [switch]$NoX86,   # 不带 x86(模拟器用的),分发给真机用户时勾上
    [switch]$Zip      # 额外打一个 zip
)

$ErrorActionPreference = 'Stop'
$Root   = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Definition)
$Deploy = Join-Path $Root 'deploy-phone'
# 产物【就地】输出到 deploy-phone —— 这个目录本身就是要发给用户的东西,
# 不再往别处拷一份:两份的下场必然是发出去的那份是旧的。
$Out    = $Deploy

function Line  { Write-Host ('-' * 62) -ForegroundColor DarkGray }
function Title ($t) { Write-Host ''; Write-Host "  $t" -ForegroundColor Cyan; Line }
function Step  ($n, $t) { Write-Host ''; Write-Host "[$n/4] $t" -ForegroundColor White -BackgroundColor DarkBlue }
function Ok    ($t) { Write-Host "  [OK]   $t" -ForegroundColor Green }
function Warn  ($t) { Write-Host "  [注意] $t" -ForegroundColor Yellow }
function Fail  ($t) { Write-Host "  [失败] $t" -ForegroundColor Red }
function Info  ($t) { Write-Host "  $t" -ForegroundColor Gray }

Title '手机端一键安装器 打包'
Info "仓库: $Root"
Info "产物: $Out"

# ---------- 1. 找齐材料 ----------
Step 1 '检查材料'
$bad = 0

$adbDir = Join-Path $Root 'tools\adb'
if (-not (Test-Path (Join-Path $adbDir 'adb.exe'))) { Fail "缺 tools\adb\adb.exe"; $bad++ } else { Ok 'adb.exe' }

# APK:优先 release,没有就用 debug。debug 包体积大得多,但现在只有它。
$apk = $null
foreach ($p in @('AutoAgent\app\build\outputs\apk\release\app-release.apk',
                 'AutoAgent\app\build\outputs\apk\debug\app-debug.apk')) {
    $f = Join-Path $Root $p
    if (Test-Path $f) { $apk = $f; break }
}
if (-not $apk) {
    Fail '找不到 APK —— 先在 AutoAgent 里构建一次(gradlew assembleDebug)'
    $bad++
} else {
    Ok ("APK: {0}  {1} MB" -f (Split-Path $apk -Leaf), [math]::Round((Get-Item $apk).Length / 1MB, 1))
}

# ADBKeyBoard:自动化中文输入(vendored 第三方,见 third_party/adbkeyboard/README.md)。
# 缺了不算致命 —— 少的只是"顽固框中文输入"这一项兜底,别的照跑,所以只 Warn 不 ++bad。
$adbkb = Join-Path $Root 'third_party\adbkeyboard\ADBKeyboard.apk'
if (Test-Path $adbkb) { Ok ("ADBKeyBoard: {0} KB" -f [math]::Round((Get-Item $adbkb).Length / 1KB, 1)) }
else { Warn 'third_party\adbkeyboard\ADBKeyboard.apk 缺失,包里不带自动化输入法' }

# agent 内核。【架构表要和这三处一致】:payload.rs 的 ABI_TABLE(运行时按 bin 名找文件)、
# client-portable\build-portable.ps1 的 $AbiTable、AutoAgent\sync-assets.bat。
# 名字对不上的表现是"设备显示支持、推内核那步才说找不到文件"。
#
# arm64 是【必须有】的(真机全靠它);别的架构缺料就只 Warn 跳过 ——
# armeabi-v7a 现在就没有 ncnn/OpenCV 的预编库,料到位了自动就带上。
$abiAll = @(
    @{abi = 'arm64-v8a';   bin = 'agent\agent.bin';       emu = $false; must = $true  }
    @{abi = 'armeabi-v7a'; bin = 'agent\agent-arm.bin';   emu = $false; must = $false }
    @{abi = 'x86_64';      bin = 'agent\agent-amd64.bin'; emu = $true;  must = $false }
    @{abi = 'x86';         bin = 'agent\agent-386.bin';   emu = $true;  must = $false }
)
# -NoX86 去掉【模拟器架构整批】(x86 + x86_64),不只是 32 位那个 ——
# 否则勾了它包里还留着 85MB 的 x86_64 so,"体积砍一半"就没了。
$abis = @()
foreach ($a in $abiAll) {
    if ($NoX86 -and $a.emu) { Info "跳过 $($a.abi)(-NoX86)"; continue }
    $b   = Join-Path $Root $a.bin
    $so  = Join-Path $Root "agent\resources\libs\$($a.abi)\libppocr.so"
    # 【内核和 so 必须成套】。半套(有 bin 没 so)装到最后一步才在设备上炸,
    # 那时候人已经插着线在等结果了 —— 不如现在就当没这个架构。
    if ((Test-Path $b) -and (Test-Path $so)) {
        $abis += $a
        Ok ("内核 {0}: {1} MB" -f $a.abi, [math]::Round((Get-Item $b).Length / 1MB, 1))
    } elseif ($a.must) {
        Fail "缺 $($a.bin) 或其 so —— 真机全靠 arm64,不能少"; $bad++
    } else {
        Warn "没有 $($a.abi) 的料,包里不带这个架构(那类机器会显示不支持)"
    }
}
if ($bad -gt 0) { Write-Host ''; Fail "$bad 项材料缺失,补齐再打包"; exit 1 }

# ---------- 2. 组装 ----------
Step 2 '组装安装包'
# 【只删产物,不碰源文件】—— 输出目录就是 deploy-phone 自己,
# 整个 Remove-Item 会把安装脚本和本打包脚本一起删掉。
Set-Location $Root
foreach ($stale in @('app.apk', 'ADBKeyboard.apk', 'tools', 'agent')) {
    $t = Join-Path $Out $stale
    if (Test-Path $t) {
        try { Remove-Item $t -Recurse -Force -ErrorAction Stop }
        catch { Fail "无法清理 $stale —— 关掉正在浏览它的窗口再试"; exit 1 }
    }
}

# adb 三件套。AdbWinApi.dll / AdbWinUsbApi.dll 少一个都会在别人机器上
# 报"无法启动此程序",而报错里看不出缺的是 dll。
New-Item -ItemType Directory -Path (Join-Path $Out 'tools\adb') -Force | Out-Null
Copy-Item (Join-Path $adbDir '*') (Join-Path $Out 'tools\adb') -Recurse
Ok 'adb + 驱动 dll'

Copy-Item $apk (Join-Path $Out 'app.apk')
Ok 'app.apk'

# ADBKeyBoard 一起打进去(装机脚本会在设备上 pm install 它,见 third_party/adbkeyboard/README.md)。
if (Test-Path $adbkb) { Copy-Item $adbkb (Join-Path $Out 'ADBKeyboard.apk'); Ok 'ADBKeyboard.apk' }

# agent 内核 + 每个架构的 so + 模型
New-Item -ItemType Directory -Path (Join-Path $Out 'agent\resources\libs') -Force | Out-Null
foreach ($a in $abis) {
    Copy-Item (Join-Path $Root $a.bin) (Join-Path $Out (Split-Path $a.bin -Leaf))
    $src = Join-Path $Root "agent\resources\libs\$($a.abi)"
    if (Test-Path $src) {
        Copy-Item $src (Join-Path $Out "agent\resources\libs\$($a.abi)") -Recurse
        Ok "内核 + so: $($a.abi)"
    } else {
        Warn "没有 $($a.abi) 的 so 目录,该架构的手机会跑不起来"
    }
}
# 上面把 bin 拷到了根,挪进 agent\ 保持和 bat 里的路径一致
New-Item -ItemType Directory -Path (Join-Path $Out 'agent') -Force | Out-Null
Get-ChildItem $Out -Filter 'agent*.bin' -File | ForEach-Object {
    Move-Item $_.FullName (Join-Path $Out "agent\$($_.Name)") -Force
}

Copy-Item (Join-Path $Root 'agent\resources\models') (Join-Path $Out 'agent\resources\models') -Recurse
Ok '模型(YOLO + OCR)'

# ---------- 3. 安装脚本(必须转成 GBK) ----------
Step 3 '规范安装脚本编码'
# 脚本已经在这个目录里了(产物就地输出),这一步是【就地规范化】而不是复制:
# 读 GBK -> 统一 CRLF -> 写回 GBK,保证发出去的那份编码一定是对的。
#
# cmd 按【当前代码页】解析 .bat,简体中文 Windows 上就是 GBK(936)。
# 存成 UTF-8 的话,中文会被按 GBK 拆成乱码字节,轻则显示乱码、重则被当成命令执行 —— 踩过。
$bat = Join-Path $Out '一键安装.bat'
if (-not (Test-Path $bat)) { Fail "缺 一键安装.bat"; exit 1 }
$gbk = [Text.Encoding]::GetEncoding('GBK')
$txt = [IO.File]::ReadAllText($bat, $gbk)
$txt = ($txt -replace "`r`n", "`n") -replace "`n", "`r`n"   # 统一 CRLF
[IO.File]::WriteAllText($bat, $txt, $gbk)
Ok '一键安装.bat (GBK + CRLF)'

# ---------- 4. 校验 ----------
Step 4 '校验(都是踩过的坑)'
$bad = 0

# bat 必须是 GBK 且无 BOM:带 BOM 的话 cmd 会把 BOM 当命令,第一行直接报错
$bb = [IO.File]::ReadAllBytes((Join-Path $Out '一键安装.bat'))
if ($bb[0] -eq 0xEF -and $bb[1] -eq 0xBB) { Fail 'bat 带 UTF-8 BOM,cmd 会报错'; $bad++ }
else { Ok 'bat 无 BOM' }

# bat 必须自己 chcp 936:文件是 GBK 存的,但 Win11 开了"UTF-8 全球语言支持"后
# cmd 默认代码页是 65001,不切的话用户双击看到的是整屏乱码(实测踩到)。
if ($gbk.GetString($bb) -match 'chcp\s+936') { Ok 'bat 开头有 chcp 936' }
else { Fail 'bat 缺 chcp 936,在 UTF-8 代码页的机器上会乱码'; $bad++ }
if ([Text.Encoding]::UTF8.GetString($bb).Contains([char]0xFFFD) -eq $false -and
    $gbk.GetString($bb).Contains('一键安装') -eq $false) { Warn 'bat 中文可能没转成 GBK,请在 cmd 里跑一次确认' }
else { Ok 'bat 中文按 GBK 存储' }

# bat 里引用到的每个文件都得真的在包里,否则用户点下去才发现缺东西
foreach ($f in @('tools\adb\adb.exe', 'tools\adb\AdbWinApi.dll', 'app.apk',
                 'agent\agent.bin', 'agent\resources\models\yolo\yolov8n.bin')) {
    if (Test-Path (Join-Path $Out $f)) { Ok $f } else { Fail "包里缺 $f"; $bad++ }
}
if ($bad -gt 0) { Write-Host ''; Fail "$bad 项校验未通过"; exit 1 }

# ---------- 汇总 ----------
$files = Get-ChildItem $Out -Recurse -File
$mb = [math]::Round(($files | Measure-Object Length -Sum).Sum / 1MB, 1)
Write-Host ''
Ok ("共 {0} 个文件, {1} MB" -f $files.Count, $mb)

if ($Zip) {
    # 打给用户的 zip 里【不放本打包脚本】—— 那是我们自己构建用的,
    # 对拿到手机的人只是个看不懂的文件,点开还会弹 PowerShell。
    # 【变量名不能叫 $zip】—— PowerShell 变量不区分大小写,它就是上面那个
    # [switch]$Zip 参数本身,给它赋一个字符串会当场报类型错("Cannot convert
    # String to SwitchParameter"),而前面 4 步全都成功了,看起来像打包失败。
    $zipPath = Join-Path $Root 'AutoAgent安装包.zip'
    if (Test-Path $zipPath) { Remove-Item $zipPath -Force }
    $items = Get-ChildItem $Out -Exclude 'build-installer.ps1', '*.md'
    Compress-Archive -Path $items -DestinationPath $zipPath
    Ok ("已压缩: {0}  ({1} MB)" -f (Split-Path $zipPath -Leaf), [math]::Round((Get-Item $zipPath).Length / 1MB, 1))
}

Write-Host ''
Info '发给对方的用法:'
Write-Host @"
    加 -Zip 重跑一次,得到「AutoAgent安装包.zip」,把它发出去。
    (直接发 deploy-phone 目录也行,但里面带着 build-installer.ps1 ——
     那是我们自己构建用的,对方点开只会弹出一个看不懂的 PowerShell 窗口。
     -Zip 会自动把它排除掉。)

    对方解压后双击「一键安装.bat」,按提示:
      1. 粘贴服务端地址和 Token(网页控制台里复制)
      2. 插上手机、打开 USB 调试
      3. 等它自己装完

  注意:这个包带了 $(($abis | ForEach-Object { $_.abi }) -join '、')
        $(if ($abis | Where-Object { $_.emu }) { '(含模拟器架构,雷电/夜神也能装;体积因此大不少)' } else { '(只给真机,雷电/夜神等模拟器装不了)' })
        没带的架构插上去会显示"不支持"。
"@ -ForegroundColor Gray
Write-Host ''
