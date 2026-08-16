# 打免安装便携包:控制台 + 装机器,一个 exe 加一个 payload 目录,解压即用。
#
# 为什么不出安装包(NSIS):用户明确说过"安装很麻烦"。便携包解压就能跑,
# 也不写注册表、不留卸载项 —— 装完手机把文件夹删了就完事。
#
# WebView2 是 Tauri 在 Windows 上的渲染内核,Win10 1803+ / Win11 系统自带,
# 不需要额外装(极老的系统才需要,说明里写了)。
[CmdletBinding()]
param(
    # 【发给客户的包必须烧一个服务器地址进去】。
    # 不烧的话对方双击之后连的是他自己电脑的 127.0.0.1 —— 那儿什么都没有,
    # 而他根本不知道该往"服务端"那个框里填什么,"双击就能用"就不成立。
    # 自己本地调试时传 -Server 127.0.0.1:9091。
    [string]$Server = 'frpc.api-y.cn'
)

$ErrorActionPreference = 'Stop'

# 脚本就住在产物目录里(client-portable\),所以上一级就是仓库根。
$Root    = Split-Path -Parent $PSScriptRoot
$WebApp  = Join-Path $Root 'server\webapp'
$Tauri   = Join-Path $WebApp 'src-tauri'
$Phone   = Join-Path $Root 'deploy-phone'
$Out     = Join-Path $Root 'client-portable'
$AppName = 'AutoGov云控台'

function Info($m) { Write-Host "  $m" }
function Ok($m)   { Write-Host "  [OK]   $m" -ForegroundColor Green }
function Fail($m) { Write-Host "  [失败] $m" -ForegroundColor Red }

Write-Host ''
Write-Host '  AutoGov 客户端 —— 免安装便携包'
Write-Host '--------------------------------------------------------------'
Info "仓库: $Root"
Info "产物: $Out"
Write-Host ''

# ---------------- 1/4 前端 ----------------
Write-Host '[1/4] 构建控制台前端'
Push-Location $WebApp
# 走 cmd /c 而不是直接 npm:PowerShell 5.1 里 npm 是个 .ps1 shim,
# vite 往 stderr 写一行警告就会被 $ErrorActionPreference='Stop' 判成失败
# ——构建其实是成功的。判成败只看退出码。(和 build-package.ps1 同一个坑)
$prev = $ErrorActionPreference
$ErrorActionPreference = 'Continue'
try {
    # 服务器地址通过 Vite 的环境变量烧进前端(见 store.ts 的 defaultServer)
    $env:VITE_DEFAULT_SERVER = $Server
    cmd /c "npm run build 2>&1" | Select-Object -Last 6 | ForEach-Object { Info $_ }
    $rc = $LASTEXITCODE
} finally { $ErrorActionPreference = $prev; Remove-Item Env:\VITE_DEFAULT_SERVER -ErrorAction SilentlyContinue }
Pop-Location
if ($rc -ne 0) { Fail "前端构建失败(退出码 $rc)"; exit 1 }
Ok "默认服务器已烧进包里: $Server"
Ok '前端已构建到 server\web(网页版和客户端共用同一份)'

# ---------------- 2/4 exe ----------------
Write-Host ''
Write-Host '[2/4] 编译客户端(Rust,首次约 3-5 分钟)'
Push-Location $Tauri
# 【和上面 npm 那处是同一个坑,这里原来漏了】cargo 把编译进度写在 stderr,
# 而 $ErrorActionPreference='Stop' 会把原生命令的 stderr 输出当成终止性错误 ——
# 于是编译刚打出一行 "Compiling app v0.1.0" 脚本就挂了,而编译本身没问题。
# 成败只看退出码。
$prev = $ErrorActionPreference
$ErrorActionPreference = 'Continue'
try {
    # 【必须先 clean 掉自己这个 crate】。前端是在编译期被 generate_context! 打进
    # 二进制的,可 cargo 的指纹只看 Rust 源码和 Cargo.toml —— 前端换了它一无所知,
    # 于是 exe 里留着【上一次】的前端。实测过:vite 刚产出 index-BUWVrmYM.js,
    # 编译"成功"了 3 秒,exe 里装的还是上一轮的 index-BT-7k1Rx.js。
    # 下面第 80 行那个资源名比对就是为这件事存在的,而这里是它的解药。
    #
    # 只 clean 自己(-p app),依赖的编译产物全留着 —— 代价约 30 秒,不是几分钟。
    cmd /c "cargo clean -p app 2>&1" | Out-Null
    cmd /c "cargo build --release 2>&1" | Select-String -Pattern '^error|warning: unused|Finished' | ForEach-Object { Info $_ }
    $rc = $LASTEXITCODE
} finally { $ErrorActionPreference = $prev }
Pop-Location
if ($rc -ne 0) { Fail "编译失败(退出码 $rc)"; exit 1 }
$exe = Join-Path $Tauri 'target\release\app.exe'
if (-not (Test-Path $exe)) { Fail "编译成功却找不到 $exe"; exit 1 }
Ok ("客户端 {0:N1} MB" -f ((Get-Item $exe).Length / 1MB))

# 【前端到底打进去了没】。少了 custom-protocol feature 的话,exe 会去连
# devUrl(localhost:5173),用户看到的是浏览器的"拒绝连接"错误页 ——
# 而开发机上 vite 正好在跑,这个错完全看不出来。所以拿产物的资源名去比对:
# 二进制里必须能找到刚构建出来的那个 js 文件名。
$asset = (Get-ChildItem (Join-Path $Root 'server\web\assets') -Filter '*.js' | Select-Object -First 1).Name
if (-not $asset) { Fail 'server\web\assets 里没有 js —— 前端没构建成功'; exit 1 }
$bytes = [System.IO.File]::ReadAllBytes($exe)
$text  = [System.Text.Encoding]::ASCII.GetString($bytes)
if ($text.Contains($asset)) {
    Ok "前端已打进 exe(找到 $asset)"
} else {
    Fail "exe 里没有 $asset —— 前端没被打进去,打开会是「localhost 拒绝连接」"
    Fail '检查 src-tauri\Cargo.toml 的 [features] default = ["custom-protocol"]'
    exit 1
}

# ---------------- 3/4 组装 ----------------
Write-Host ''
Write-Host '[3/4] 组装便携包'
# 【只删【生成物】,不碰源文件】—— $Out 就是 client-portable 目录,里面除了产物,
# 还住着本打包脚本、给人双击的「一键打包.bat」、说明文档。早先那版"删掉除本脚本外的
# 一切"会把「一键打包.bat」一并删掉(它不是【正在跑的】脚本)—— 双击一次它就消失了。
# 所以改成【按名字只删生成物】:exe 和 payload。说明文档下面会覆盖重写,不用先删。
if (Test-Path $Out) {
    foreach ($gen in @("$AppName.exe", 'payload')) {
        $t = Join-Path $Out $gen
        if (Test-Path $t) {
            try { Remove-Item $t -Recurse -Force -ErrorAction Stop }
            catch { Fail "无法清理 $gen —— 关掉正在浏览它的窗口再试"; exit 1 }
        }
    }
}
New-Item -ItemType Directory -Force $Out | Out-Null
Copy-Item $exe (Join-Path $Out "$AppName.exe") -Force

# 装机素材:整个 deploy-phone 的内容放到 exe 旁边的 payload\ 里。
# 【程序按 exe 位置找 payload】,所以这个相对关系不能变 —— 只把 exe 拷出去会"包不完整"。
$payload = Join-Path $Out 'payload'
New-Item -ItemType Directory -Force $payload | Out-Null
foreach ($item in @('app.apk', 'agent', 'tools')) {
    $src = Join-Path $Phone $item
    if (-not (Test-Path $src)) { Fail "deploy-phone 里缺 $item —— 先跑 deploy-phone\build-installer.ps1"; exit 1 }
    Copy-Item $src (Join-Path $payload $item) -Recurse -Force
}
# ADBKeyBoard(自动化中文输入,vendored)。缺了不阻断:少的只是顽固框输入兜底,别的照跑。
$adbkb = Join-Path $Phone 'ADBKeyboard.apk'
if (Test-Path $adbkb) { Copy-Item $adbkb (Join-Path $payload 'ADBKeyboard.apk') -Force; Ok 'ADBKeyBoard 已带上' }
else { Info 'deploy-phone 里没有 ADBKeyboard.apk(跑过 build-installer 就会有),本次不带自动化输入法' }
Ok ("素材 {0:N0} MB" -f ((Get-ChildItem $payload -Recurse -File | Measure-Object Length -Sum).Sum / 1MB))

# 说明书。用户拿到的是一个压缩包,里面必须自带"怎么用"。
# 【GBK 存 + 不带 BOM】—— 记事本默认按系统代码页读,UTF-8 存的中文在这儿是乱码。
$readme = @"
AutoGov 云控台 —— 免安装版
================================================================

三步就能用
----------------------------------------------------------------
1. 把这个文件夹【整个】解压出来
   （不要只把 exe 拖出去 —— 程序要用旁边的 payload 目录，
     只拷 exe 会提示"安装包不完整"）
2. 双击 "$AppName.exe"
3. 输入我们给你的账号和密码，登录

服务器已经配好了（$Server），不用你填。

装手机
----------------------------------------------------------------
左边侧栏点【装机】：
  插上手机 → 它会自动出现在列表里 → 勾选 → 点"开始安装"
  几台一起插上就能一次全装完。

装几台由你的卡密名额决定，装机页会显示"还能装 N 台"。

手机要先打开 USB 调试：
  设置 → 关于本机 → 连点"版本号"7 次 → 返回 → 开发者选项 → USB 调试
小米/红米还要额外打开同一页里的"USB 安装"。

装完之后，左边其余几项就是控制台：看设备、投屏、跑脚本。

注意
----------------------------------------------------------------
· 手机【重启】之后要再插上电脑装一次。这是安卓的限制：
  没有 root 的手机不允许开机自动启动。
· 需要 WebView2 运行时。Win10 1803 以上和 Win11 都自带；
  极老的系统若提示缺少，去微软官网搜 "WebView2 Runtime" 装一次即可。

出问题时
----------------------------------------------------------------
双击没反应、或提示包不完整，在这个文件夹里打开 PowerShell 执行：

    .\$AppName.exe --selfcheck

它会打印素材找到了没、adb 在哪、带了哪些手机架构的内核。
把输出发给我们即可。
"@
$path = Join-Path $Out '使用说明.txt'
[System.IO.File]::WriteAllText($path, ($readme -replace "`r?`n", "`r`n"), [System.Text.Encoding]::GetEncoding('GBK'))
Ok '使用说明.txt (GBK + CRLF)'

# ---------------- 4/4 校验 ----------------
Write-Host ''
Write-Host '[4/4] 校验(拿产物自己验,不是拿仓库验)'
# 【必须在产物目录里跑】。开发机上程序会一路往上找到仓库的 deploy-phone,
# 于是"在我这好好的"完全说明不了发出去的包是完整的 —— 这种错只在别人电脑上炸。
Push-Location $Out
# 【必须钉死按 UTF-8 读它的输出】。exe 打的是 UTF-8,而 PowerShell 是按
# 【控制台当前代码页】解码原生命令输出的 —— 只要这台机器的控制台被谁改成过
# 936(比如刚跑过 deploy-phone 那个开头 chcp 936 的安装脚本,chcp 改的是
# 整个控制台、跨进程留着),这里读到的就是一串乱码,
# 下面那句 -match '结论: 完整' 必然不匹配,于是一个【完全正常】的包被判成
# "不能发"。实测撞过:同一份代码,先跑手机装机脚本再跑它就必挂。
$prevEnc = [Console]::OutputEncoding
try {
    [Console]::OutputEncoding = [Text.Encoding]::UTF8
    $check = & ".\$AppName.exe" --selfcheck 2>&1 | Out-String
} finally { [Console]::OutputEncoding = $prevEnc }
Pop-Location
$check.Trim() -split "`n" | ForEach-Object { Info $_.Trim() }
if ($check -match '结论: 完整') {
    # Windows 的 canonicalize 会带 \\?\ 扩展长度前缀,比对前要剥掉,
    # 否则会把一个【完全正确】的包判成失败(踩过)。
    $root = (($check -split "`n" | Where-Object { $_ -match '素材根目录' }) -replace '.*?: ', '').Trim()
    $root = $root -replace '^\\\\\?\\', ''
    if ($root -like "$Out*") { Ok '素材确实在包里(不是读到了开发机的仓库)' }
    else { Fail "自检说完整,但读的是 $root —— 那是开发机上的仓库,发出去会炸"; exit 1 }
} else {
    Fail '自检没通过,这个包不能发'
    exit 1
}

$size = (Get-ChildItem $Out -Recurse -File | Measure-Object Length -Sum).Sum / 1MB
Write-Host ''
Write-Host ("  完成:{0} 个文件, {1:N0} MB" -f (Get-ChildItem $Out -Recurse -File).Count, $size)
Write-Host "  $Out"
Write-Host ''
Write-Host '  发给别人:把这个目录压成 zip 整个发过去,'
Write-Host ("  但【别带上 {0}】—— 那是我们自己打包用的。" -f (Split-Path $PSCommandPath -Leaf))
Write-Host '  对方解压 → 双击 exe → 左边选「装机」。'
Write-Host ''
