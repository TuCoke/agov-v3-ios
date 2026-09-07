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
    [string]$Server = 'frpc.api-y.cn',
    # 【本地版】-Local:把后端也打进包(localserver.exe + SQLite),不显式给 -Server 时
    # $Server 默认改成 127.0.0.1:9091。一个文件夹 = 控制台 + 本地服务端 + agent,
    # 解压即用、不连公网、不依赖 MySQL(靠 adb reverse 把手机的 127 打到本机,见启动器)。
    [switch]$Local,
    # 【要给手机端哪些架构备内核】。默认全上 —— 装机器面对的是别人的手机和模拟器,
    # 少一个架构的表现是那台机器在装机页直接标"不支持",而人是插上线才发现的。
    # 名字必须和 payload.rs 的 ABI_TABLE 对得上(那份是唯一的架构↔文件名对照表)。
    # armeabi-v7a 目前没有 ncnn/OpenCV 的预编库,会自动跳过,料到位就能出。
    [ValidateSet('arm64-v8a', 'armeabi-v7a', 'x86_64', 'x86')]
    [string[]]$Abis = @('arm64-v8a', 'armeabi-v7a', 'x86_64', 'x86'),
    [switch]$NoX86,         # 只给真机(arm64 + v7a):去掉 x86/x86_64 两个模拟器架构,包能小一多半
    [switch]$NoAgentBuild,  # 完全不重编 agent,直接用打包源里现有的 agent.bin(你确定它已是最新时用,省 1~2 分钟)
    [switch]$NoApkBuild,    # 不重建安卓 APK 壳,直接用 deploy-phone 里现有的 app.apk(默认每次都重建,保证 APK 里的 bin/so/模型是最新)
    # 【顺带出一个安卓版控制台】(Tauri 的 android target,和 Windows 版同一份前端代码)。
    # 它是【纯控制台】,没有装机功能 —— 手机上没有 adb,也不该背着 300MB 素材,
    # 所以 lib.rs 里装机那块是 #[cfg(desktop)]。默认不出,因为要多花几分钟编 4 个 ABI 的 Rust。
    [switch]$Android,
    # 只装配、不重编(exe/APK/内核全用现成的)。改了说明书或换服务器地址时用,几秒钟出包。
    [switch]$AssembleOnly,
    # 压成一个 zip,并放进 dist\exeApk\ —— 那是"要上传到服务器的东西"的暂存区,
    # 对应线上 /opt/1panel/www/sites/frpc.api-y.cn/index/exeApk/,由 nginx 直发 /exeApk/。
    # 不加这个开关就只留一个文件夹,得自己压、自己搬。
    [switch]$Zip
)

$ErrorActionPreference = 'Stop'

# 脚本就住在产物目录里(client-portable\),所以上一级就是仓库根。
$Root    = Split-Path -Parent $PSScriptRoot
$WebApp  = Join-Path $Root 'server\webapp'
$Tauri   = Join-Path $WebApp 'src-tauri'
$Phone   = Join-Path $Root 'deploy-phone'
$Out     = Join-Path $Root 'client-portable'
# 【离线本地版单独出到 client-portable-local\】—— 绝不能和在线包(client-portable\)同一个目录:
# 在线包连公网 frpc、离线包连 127+SQLite,混在一起会把在线包覆盖掉、也分不清哪个是哪个。
if ($Local) { $Out = Join-Path $Root 'client-portable-local' }
$AppName = 'AutoAgent云控台'

function Info($m) { Write-Host "  $m" }
function Ok($m)   { Write-Host "  [OK]   $m" -ForegroundColor Green }
function Fail($m) { Write-Host "  [失败] $m" -ForegroundColor Red }
function Warn($m) { Write-Host "  [注意] $m" -ForegroundColor Yellow }

# -Local:没显式给 -Server 就默认连本机(前端/客户端都会烧成连本地服务端)。
if ($Local -and -not $PSBoundParameters.ContainsKey('Server')) {
    $Server = '127.0.0.1:9091'
    Info "[本地版] 服务器地址 -> $Server(localserver.exe + SQLite 一并打进包)"
}

# NDK + OpenCV(和 run.bat 同一套),只在重编 agent 内核时用;缺了就回退到已有的预编 bin。
$NDK   = 'C:\Users\Public\android-ndk-r27c'
$OCV   = 'C:\Users\Public\OpenCV-android-sdk\sdk\native'
$Jdk   = 'C:\Users\Public\jdk17'   # 重建 APK 用(gradlew assembleRelease);缺了就跳过、用现有 app.apk
$Sdk   = 'C:\Users\Public\android-sdk'  # 出安卓版控制台用(tauri android build 要 ANDROID_HOME)
$GoExe = (Get-Command go -ErrorAction SilentlyContinue).Source
if (-not $GoExe -and (Test-Path 'C:\Program Files\Go\bin\go.exe')) { $GoExe = 'C:\Program Files\Go\bin\go.exe' }

# 【本地版】Go 服务端二进制要在【Rust 编译前】就位 —— 它会被 include_bytes! 嵌进控制台 exe
# (一个 exe 装下前后端,见 flash/localsrv.rs)。缺了就用纯 Go 现编一个(CGO_ENABLED=0,
# modernc SQLite,不碰线上 MySQL 路径);编不了就明确报错。
$LocalSrvExe = $null
if ($Local) {
    $LocalSrvExe = Join-Path $Root 'server\autogov-server.exe'
    if (-not (Test-Path $LocalSrvExe)) {
        if (-not $GoExe) { Fail '缺 server\autogov-server.exe,且没找到 go —— 装 Go 或先在 server\ 手动编一个'; exit 1 }
        Info '[本地版] 现编 Go 服务端(CGO_ENABLED=0,纯 Go SQLite)…'
        Push-Location (Join-Path $Root 'server')
        $env:CGO_ENABLED = '0'; $env:GOOS = 'windows'; $env:GOARCH = 'amd64'
        & $GoExe build -o autogov-server.exe . 2>&1 | ForEach-Object { Info $_ }
        $grc = $LASTEXITCODE
        Remove-Item Env:\CGO_ENABLED, Env:\GOOS, Env:\GOARCH -ErrorAction SilentlyContinue
        Pop-Location
        if ($grc -ne 0 -or -not (Test-Path $LocalSrvExe)) { Fail "Go 服务端编译失败(退出码 $grc)"; exit 1 }
    }
    Ok ("[本地版] 服务端就位:{0:N1} MB(将嵌进控制台 exe)" -f ((Get-Item $LocalSrvExe).Length / 1MB))
}

# ================= 手机端 ABI 表 =================
# 【这份表是本脚本里唯一的架构清单】。加一个架构就在这儿加一行,别在下面几步里
# 各写一份 —— 原来 "重编内核"/"新鲜度守卫"/"拷进 payload" 三处各自硬编码了
# arm64+x86 两项,补 x86_64 时漏改任意一处,后果都是【全程无报错】的:
# 编出来了但没拷进包,或者拷进包了但装机页说"不支持"。
#
# Bin 名字必须和 Rust 侧 payload.rs 的 ABI_TABLE 完全一致 —— 那边是运行时按这些
# 名字找文件的,对不上就是"设备显示支持、推内核那步才说找不到"。
#
# Emu 标记"这是模拟器架构",-NoX86 就是把这些整批去掉(给真机用户的包能小一多半)。
$AbiTable = @(
    @{ Abi = 'arm64-v8a';   Bin = 'agent.bin';       GoArch = 'arm64'; Clang = 'aarch64-linux-android21';    Emu = $false; What = '真机主力' }
    @{ Abi = 'armeabi-v7a'; Bin = 'agent-arm.bin';   GoArch = 'arm';   Clang = 'armv7a-linux-androideabi21'; Emu = $false; What = '32 位老机型' }
    @{ Abi = 'x86_64';      Bin = 'agent-amd64.bin'; GoArch = 'amd64'; Clang = 'x86_64-linux-android21';     Emu = $true;  What = '64 位模拟器/平板' }
    @{ Abi = 'x86';         Bin = 'agent-386.bin';   GoArch = '386';   Clang = 'i686-linux-android21';       Emu = $true;  What = '32 位模拟器(雷电)' }
)
# -NoX86 是"只给真机"的老开关。它管的是【模拟器架构整批】,不只是 32 位那个 ——
# 否则勾了它包里还留着 85MB 的 x86_64 so,"砍一半体积"就没了。
if ($NoX86) { $Abis = @($AbiTable | Where-Object { -not $_.Emu } | ForEach-Object { $_.Abi } | Where-Object { $Abis -contains $_ }) }
# 按表的顺序走,不按用户传参的顺序 —— 打印出来是稳定的
$Want = @($AbiTable | Where-Object { $Abis -contains $_.Abi })
if (-not $Want) { Fail '一个架构都没选中(-Abis / -NoX86 把它们全过滤掉了)'; exit 1 }

# 【-AssembleOnly 和 -Android 不能一起用】。安卓版那步会触发 tauri 的 beforeBuildCommand
# (= 再跑一次 npm run build)把前端整个重建 —— 那就不叫"只装配"了。更要紧的是
# -AssembleOnly 下 $Server 只能是脚本默认值,于是上次用 -Server 烧进去的地址会被
# 默默换回默认值,而包照样打得出来。要出安卓版就完整打一次。
if ($AssembleOnly -and $Android) {
    Fail '-AssembleOnly 和 -Android 不能一起用:出安卓版必然会重建前端(tauri 的 beforeBuildCommand)'
    Fail '去掉 -AssembleOnly 完整打一次'
    exit 1
}

# Build-Agent 用 NDK 交叉编译一个架构的 agent 内核到 agent\<OutBin>,成功返回 $true。
# 依赖(NDK clang / 该架构的 OpenCV + libyolo + libppocr)缺任一 → 返回 $false,调用方回退已有预编 bin。
# cgo 链接必须带 -lopencv_java4 -lyolo -lppocr -llog —— 少 -lppocr 会 undefined symbol(踩过,见记忆)。
function Build-Agent {
    param([string]$Abi, [string]$GoArch, [string]$ClangPrefix, [string]$OutBin)
    $tc    = Join-Path $NDK 'toolchains\llvm\prebuilt\windows-x86_64\bin'
    $cc    = Join-Path $tc "$ClangPrefix-clang.cmd"
    $soDir = Join-Path $Root "agent\resources\libs\$Abi"
    foreach ($need in @($cc, (Join-Path $OCV "libs\$Abi\libopencv_java4.so"),
                        (Join-Path $soDir 'libyolo.so'), (Join-Path $soDir 'libppocr.so'))) {
        if (-not (Test-Path $need)) { Warn "缺 $need —— 跳过 $Abi 重编,用现有的 $OutBin"; return $false }
    }
    $ocvSL = $OCV   -replace '\\', '/'
    $soSL  = $soDir -replace '\\', '/'
    Push-Location (Join-Path $Root 'agent')
    $ok = $false
    $prev = $ErrorActionPreference; $ErrorActionPreference = 'Continue'
    try {
        $env:CC = $cc; $env:CXX = Join-Path $tc "$ClangPrefix-clang++.cmd"
        $env:CGO_ENABLED = '1'; $env:GOOS = 'android'; $env:GOARCH = $GoArch
        # 32 位 ARM 必须钉 GOARM=7:armeabi-v7a 的 NDK clang 只出 v7 代码,
        # 而 Go 的默认值跟版本有关 —— 对不上时编是过的,到设备上才 SIGILL。
        if ($GoArch -eq 'arm') { $env:GOARM = '7' }
        $env:CGO_CPPFLAGS = "-I$ocvSL/jni/include"
        $env:CGO_CXXFLAGS = "-I$ocvSL/jni/include -std=c++11"
        $env:CGO_LDFLAGS  = "-L$ocvSL/libs/$Abi -lopencv_java4 -L$soSL -lyolo -lppocr -llog"
        # -trimpath -ldflags "-s -w":去符号表/DWARF/路径,内核瘦身约 30%(热更包只发这个 bin)
        # -checklinkname=0:WebRTC(pion)在 Android 依赖 wlynxg/anet,它用 //go:linkname hack
        # net.zoneCache;Go 1.23+ 收紧 linkname 会报 "invalid reference to net.zoneCache",关掉该检查。
        & $GoExe build -trimpath -ldflags '-s -w -checklinkname=0' -o $OutBin . 2>&1 | Select-String -Pattern 'error|undefined|cannot|Finished' | ForEach-Object { Info $_ }
        $ok = ($LASTEXITCODE -eq 0)
    } finally {
        $ErrorActionPreference = $prev
        Remove-Item Env:\CC, Env:\CXX, Env:\CGO_ENABLED, Env:\GOOS, Env:\GOARCH, Env:\GOARM, `
                    Env:\CGO_CPPFLAGS, Env:\CGO_CXXFLAGS, Env:\CGO_LDFLAGS -ErrorAction SilentlyContinue
        Pop-Location
    }
    if ($ok) { Ok "$Abi 内核重编完成 -> agent\$OutBin" } else { Fail "$Abi 内核重编失败(退回用现有的 $OutBin);上面有编译错误" }
    return $ok
}

Write-Host ''
Write-Host '  AutoAgent 客户端 —— 免安装便携包'
Write-Host '--------------------------------------------------------------'
Info "仓库: $Root"
Info "产物: $Out"
Info ("桌面端: Windows(本机){0}" -f $(if ($Android) { ' + 安卓版控制台' } else { '' }))
Info ("手机端架构: " + (($Want | ForEach-Object { "$($_.Abi) ($($_.What))" }) -join '、'))
# macOS / Linux 的包【只能在那台机器上打】:Tauri 的渲染内核在 mac 是 WKWebView、
# 在 linux 是 webkit2gtk,都要各自系统的 SDK,从 Windows 交叉编译不出来
# (不是"麻烦",是链接阶段就没有那些库)。同一套源码在那边跑 build-portable.sh。
Info 'macOS / Linux: 在对应系统上跑 client-portable/build-portable.sh(说明见该文件开头)'
Write-Host ''

# ---------------- 1/7 前端 ----------------
Write-Host '[1/7] 构建控制台前端'
if ($AssembleOnly) {
    # 【-AssembleOnly 不能跟 -Server 一起用】。服务器地址是在【构建前端时】被
    # Vite 烧进 js 的(见 store.ts 的 defaultServer),跳过前端构建就等于地址没换 ——
    # 而包会照样打出来、一切正常,直到客户双击后连了个错地址。宁可在这儿拦住。
    if ($PSBoundParameters.ContainsKey('Server')) {
        Fail '-AssembleOnly 和 -Server 不能一起用:服务器地址要重新构建前端才能换'
        Fail "要换成 $Server,就去掉 -AssembleOnly 重打一次"
        exit 1
    }
    Info '已跳过前端构建(-AssembleOnly):沿用 server\web 里现有的一份'
    Ok '（服务器地址仍是上次烧进去的那个）'
} else {
Push-Location $WebApp
# 走 cmd /c 而不是直接 npm:PowerShell 5.1 里 npm 是个 .ps1 shim,
# vite 往 stderr 写一行警告就会被 $ErrorActionPreference='Stop' 判成失败
# ——构建其实是成功的。判成败只看退出码。(和 build-package.ps1 同一个坑)
$prev = $ErrorActionPreference
$ErrorActionPreference = 'Continue'
try {
    # 服务器地址通过 Vite 的环境变量烧进前端(见 store.ts 的 defaultServer)
    $env:VITE_DEFAULT_SERVER = $Server
    # 本地版默认投屏走 WS:127 用 WS 的 GOP 缓存链路最省最稳,不必过 WebRTC 的 SFU/ICE
    # (见 store.ts 的 videoMode 默认值)。在线版不设 → 回落 auto(WebRTC),行为不变。
    # VITE_LOCAL=1:本地自用版标记 —— 匿名直接进、不弹登录/服务端框(见 TokenGate)。
    if ($Local) { $env:VITE_DEFAULT_VIDEOMODE = 'ws'; $env:VITE_LOCAL = '1' }
    cmd /c "npm run build 2>&1" | Select-Object -Last 6 | ForEach-Object { Info $_ }
    $rc = $LASTEXITCODE
} finally { $ErrorActionPreference = $prev; Remove-Item Env:\VITE_DEFAULT_SERVER, Env:\VITE_DEFAULT_VIDEOMODE, Env:\VITE_LOCAL -ErrorAction SilentlyContinue }
Pop-Location
if ($rc -ne 0) { Fail "前端构建失败(退出码 $rc)"; exit 1 }
Ok "默认服务器已烧进包里: $Server"
Ok '前端已构建到 server\web(网页版和客户端共用同一份)'
}

# ---------------- 2/7 Windows exe ----------------
Write-Host ''
Write-Host '[2/7] 编译 Windows 客户端(Rust,首次约 3-5 分钟)'
if ($AssembleOnly) {
    Info '已跳过 Rust 编译(-AssembleOnly):沿用 target\release\app.exe'
} else {
Push-Location $Tauri
# 【和上面 npm 那处是同一个坑,这里原来漏了】cargo 把编译进度写在 stderr,
# 而 $ErrorActionPreference='Stop' 会把原生命令的 stderr 输出当成终止性错误 ——
# 于是编译刚打出一行 "Compiling app v0.1.0" 脚本就挂了,而编译本身没问题。
# 成败只看退出码。
# 本地版:控制台用【独立 identifier】-> 独立的 WebView/localStorage,永远默认连 127,
# 不继承在线版在"设置"里存过的服务器地址(否则本地版会连到公网 frpc)。编完还原。
$confPath = Join-Path $Tauri 'tauri.conf.json'; $confBak = $null
if ($Local) {
    $confBak = "$confPath.online-bak"
    Copy-Item $confPath $confBak -Force
    $conf = (Get-Content $confPath -Raw -Encoding UTF8) -replace '"com\.autogov\.console"', '"com.autogov.console.local"'
    [IO.File]::WriteAllText($confPath, $conf, (New-Object System.Text.UTF8Encoding($false)))  # 无 BOM,免得 serde_json 解析炸
    Info '本地版: 控制台 identifier -> com.autogov.console.local(独立本地存储,固定连 127)'
}
# 本地版:把 Go 服务端二进制路径交给 build.rs(它拷进 OUT_DIR 供 include_bytes! 嵌入)+ 开 local-server feature。
# 在线版:$featArgs 为空、不设 LOCALSERVER_BIN → 不嵌、不增体积、行为不变。
$featArgs = ''
if ($Local) { $env:LOCALSERVER_BIN = $LocalSrvExe; $featArgs = ' --features local-server' }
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
    cmd /c "cargo build --release$featArgs 2>&1" | Select-String -Pattern '^error|warning: unused|Finished' | ForEach-Object { Info $_ }
    $rc = $LASTEXITCODE
} finally {
    $ErrorActionPreference = $prev
    Remove-Item Env:\LOCALSERVER_BIN -ErrorAction SilentlyContinue
    if ($confBak) { Move-Item $confBak $confPath -Force; Info '已还原 tauri.conf.json(在线版 identifier)' }
}
Pop-Location
if ($rc -ne 0) { Fail "编译失败(退出码 $rc)"; exit 1 }
}
$exe = Join-Path $Tauri 'target\release\app.exe'
if (-not (Test-Path $exe)) { Fail "找不到 $exe —— 先不带 -AssembleOnly 完整打一次"; exit 1 }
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
    if ($AssembleOnly) {
        Fail '（也可能是 server\web 被别的构建换过了 —— 比如上一次出安卓版时 tauri 重建了前端。'
        Fail '  去掉 -AssembleOnly 完整打一次就对上了。)'
    }
    exit 1
}

# ---------------- 3/7 重编 agent 内核(NDK)----------------
Write-Host ''
Write-Host '[3/7] 重编 agent 内核(NDK 交叉编译 · 全 ABI)'
if ($NoAgentBuild -or $AssembleOnly) {
    Info '已跳过内核重编(-NoAgentBuild / -AssembleOnly):打包源里现有的 agent.bin 会被守卫如实带上'
} elseif (-not $GoExe) {
    Warn '没找到 Go,跳过内核重编,用现有的预编 agent.bin'
} elseif (-not (Test-Path (Join-Path $NDK 'toolchains\llvm\prebuilt\windows-x86_64\bin'))) {
    Warn "没找到 NDK($NDK),跳过内核重编,用现有的预编 agent.bin"
} else {
    # 全按 $Want 走一遍。Build-Agent 自己会检查该架构的料(NDK clang / OpenCV / libyolo /
    # libppocr)齐不齐 —— 缺料的架构(现在是 armeabi-v7a)只是 Warn 一句跳过,
    # 不拖垮整次打包;它的 so 也不在,下面 abis() 自然就不报它。
    foreach ($a in $Want) {
        [void](Build-Agent -Abi $a.Abi -GoArch $a.GoArch -ClangPrefix $a.Clang -OutBin $a.Bin)
    }
    foreach ($a in $AbiTable | Where-Object { $Want.Abi -notcontains $_.Abi }) {
        Info "已跳过 $($a.Abi):不在 -Abis 里,包里不会带这个架构的内核"
    }
}

# ---------------- 4/7 重建安卓 APK 壳 ----------------
# 【这一步以前没有 —— 就栽在这】。上一步只重编了 agent 内核(bin),而 APK 是【原样拷】
# deploy-phone\app.apk 的,那份是上次手动构建的旧包。结果:发出去的 bin 是新的,
# 但装机器装的 APK(以及 APK 肚子里内嵌的那份 agent/so/模型)还是旧的,全程无报错。
# 现在:同步最新 bin+so+模型进 APK assets(架构 = 这次选的 $Abis)→ assembleRelease
# → 刷进 deploy-phone\app.apk,保证包里 APK 是最新。
Write-Host ''
Write-Host '[4/7] 重建安卓 APK 壳(被控端;架构随 -Abis,压缩)'
$AutoAgent = Join-Path $Root 'AutoAgent'
$apkOut    = Join-Path $AutoAgent 'app\build\outputs\apk\release\app-release.apk'
if ($NoApkBuild -or $AssembleOnly) {
    Info '已跳过 APK 重建(-NoApkBuild / -AssembleOnly):用 deploy-phone 里现有的 app.apk'
} elseif (-not (Test-Path (Join-Path $AutoAgent 'gradlew.bat'))) {
    Warn "没找到 AutoAgent\gradlew.bat,跳过 APK 重建,用现有 app.apk"
} elseif (-not (Test-Path $Jdk)) {
    Warn "没找到 JDK17($Jdk),跳过 APK 重建,用现有 app.apk"
} else {
    # 【APK 里的架构必须和 payload 里的一致】——把这次选的 $Abis 传给 sync-assets。
    #
    # 这一步原来不带参数,APK 被写死成只含 arm64。后果是【同一个包里两套架构策略】:
    # payload\agent\ 带着 x86_64 的裸内核,而烧录时 adb install 上去的 APK 里没有 ——
    # 于是当次烧录能跑(跑的是 adb 推的裸内核),但 APK 自己那两条路
    # (root 开机自启的 AgentDeployer、免电脑激活的 Assets.prepare)在那台机器上没内核。
    # 表现就是"装完好好的,重启之后自己起不来",而日志里一句报错都没有。
    #
    # so 存成 .so.bin 躲开 AGP 对 .so 强制不压缩的特判(省约 40%)。
    # 体积实测:只 arm64 = 34.4MB;arm64+x86_64+x86 = 102.9MB。要瘦身是另一件事
    # (assets 外置、按需下载),【不能靠砍架构瘦身】—— 那是拿设备兼容性换体积。
    $abiArgs = ($Want | ForEach-Object { $_.Abi }) -join ' '
    cmd /c "`"$AutoAgent\sync-assets.bat`" $abiArgs" | Out-Null
    Ok "APK assets 已同步最新(架构: $abiArgs)"
    Push-Location $AutoAgent
    $prev = $ErrorActionPreference; $ErrorActionPreference = 'Continue'
    $prevJava = $env:JAVA_HOME
    try {
        $env:JAVA_HOME = $Jdk
        # 【走绝对路径,别写裸 gradlew.bat】。裸名字要靠 cmd 去"当前目录"里找,
        # 而 Push-Location 改的是 PowerShell 的位置,原生子进程的工作目录不一定跟着变
        # (受宿主/沙箱影响)。找不到时 cmd 报的是"不是内部或外部命令",
        # 而这行报错【一条都不匹配下面的过滤模式】—— 于是日志里只剩一句
        # "APK 构建失败(退出码 1)",完全看不出是路径问题。实测撞过。
        $gradlew = Join-Path $AutoAgent 'gradlew.bat'
        cmd /c "`"$gradlew`" :app:assembleRelease --console=plain 2>&1" |
            Select-String -Pattern 'BUILD SUCCESSFUL|BUILD FAILED|FAILURE:|error:|不是内部或外部命令|not recognized' |
            ForEach-Object { Info $_ }
        $rc = $LASTEXITCODE
    } finally {
        $ErrorActionPreference = $prev
        if ($null -ne $prevJava) { $env:JAVA_HOME = $prevJava } else { Remove-Item Env:\JAVA_HOME -ErrorAction SilentlyContinue }
        Pop-Location
    }
    if ($rc -ne 0) { Fail "APK 构建失败(退出码 $rc);上面有报错"; exit 1 }
    if (-not (Test-Path $apkOut)) { Fail "APK 构建成功却找不到 $apkOut"; exit 1 }
    Copy-Item $apkOut (Join-Path $Phone 'app.apk') -Force
    Ok ("APK 已重建并刷新到打包源: {0:N1} MB(含 {1})" -f ((Get-Item $apkOut).Length / 1MB), $abiArgs)
}

# ---------------- 5/7 安卓版控制台(Tauri android target)----------------
# 【和上面 4/7 那个 APK 不是一回事,别搞混】:
#   4/7 的 app.apk  = 被控端(装到要被操作的手机上,肚子里是 agent 内核)
#   这一步的 apk     = 控制端(装在你自己手机上看设备/投屏/跑脚本的控制台)
# 同一份 React 前端,壳换成 Tauri 的 android target。装机那块在 lib.rs 里是
# #[cfg(desktop)] —— 手机上没有 adb,也不该背着 300MB 素材,所以安卓版没有装机页。
Write-Host ''
Write-Host '[5/7] 安卓版控制台(可选,-Android 才出)'
$androidApk = ''
if (-not $Android) {
    # 【上一次 -Android 留下的 apk 必须清掉】。它就躺在产物目录里,压包时会被一起发出去,
    # 而对方装上的是几天前的控制台 —— 又是一件全程无报错的事。
    $stale = Join-Path $Out "$AppName-安卓版.apk"
    if (Test-Path $stale) {
        Remove-Item $stale -Force
        Info '已删掉上次留下的安卓版 apk(本次没加 -Android,免得把旧版发出去)'
    }
    Info '本次不出安卓版(加 -Android 就出;要多花几分钟编 Rust)'
} elseif (-not (Test-Path $Jdk)) {
    Warn "没找到 JDK17($Jdk),跳过安卓版控制台"
} elseif (-not (Test-Path $Sdk)) {
    Warn "没找到 Android SDK($Sdk),跳过安卓版控制台"
} else {
    # 【记下开工时间】。下面要靠它判断找到的 apk 是不是【这次】编出来的 ——
    # gen\android 里常年躺着上次的产物,不比时间的话构建失败也会"成功"地把旧包发出去。
    $andStart = Get-Date
    Push-Location $WebApp
    $prev = $ErrorActionPreference; $ErrorActionPreference = 'Continue'
    $keep = @{ JAVA_HOME = $env:JAVA_HOME; ANDROID_HOME = $env:ANDROID_HOME; NDK_HOME = $env:NDK_HOME
               VITE_DEFAULT_SERVER = $env:VITE_DEFAULT_SERVER }
    $andOut = @()
    try {
        # tauri android build 靠这三个环境变量找工具链;NDK_HOME 少了会报
        # "failed to find NDK",而报错里不会提示是环境变量的事。
        $env:JAVA_HOME = $Jdk; $env:ANDROID_HOME = $Sdk; $env:NDK_HOME = $NDK
        # 【这一个变量少了,安卓版控制台连的就是 127.0.0.1】。
        # tauri android build 会执行 tauri.conf.json 里的 beforeBuildCommand —— 也就是
        # 再跑一次 npm run build,把 server\web 整个重建掉。不带 VITE_DEFAULT_SERVER 的话:
        #   · 安卓 apk 里的默认服务器变回 127.0.0.1(手机上没有 127.0.0.1,永远连不上)
        #   · server\web 的资源名跟着变,和上一步刚编好的 exe 对不上,
        #     下次 -AssembleOnly 会被资源名守卫判成"前端没打进 exe"
        # 带上它,重建出来的产物和第 1 步逐字节一致(vite 是确定性的,实测哈希不变)。
        $env:VITE_DEFAULT_SERVER = $Server
        # --apk 只出 apk 不出 aab(aab 是上应用商店用的,我们是侧载分发)。
        # 不传 --target:默认四个 ABI 全编,和手机端 ABI 表的取向一致 ——
        # 控制台是装在【自己】手机上的,不知道那是什么机器。
        $andOut = cmd /c "npx --no-install tauri android build --apk 2>&1"
        $andOut | Select-String -Pattern 'error|Error|BUILD FAILED|FAILURE:|Finished|built|\.apk' |
            Select-Object -Last 12 | ForEach-Object { Info $_ }
        $rc = $LASTEXITCODE
    } finally {
        $ErrorActionPreference = $prev
        foreach ($k in $keep.Keys) {
            if ($null -ne $keep[$k]) { Set-Item "Env:\$k" $keep[$k] } else { Set-Item "Env:\$k" '' }
        }
        Pop-Location
    }
    # Windows 上最常见的一种失败:tauri 要给 jniLibs 建【符号链接】,而 Windows 默认
    # 不允许普通用户建符号链接 —— 报的是一句 "Failed to create a symbolic link"。
    # 单独认它一次并给出确切解法,否则人会去查 NDK/gradle,查不到头上。
    if ($andOut -match 'Failed to create a symbolic link') {
        Fail '安卓版构建失败:Windows 不让建符号链接(tauri 要给 jniLibs 建)'
        Fail '解法二选一:① 设置 → 隐私和安全性 → 开发者选项 → 打开「开发人员模式」'
        Fail '           ② 用管理员身份的终端跑这次打包'
        exit 1
    }
    # 【gradle 的 rustBuild 任务是靠 `npm run -- tauri ...` 反过来调 tauri CLI 的】
    # (见 gen\android\buildSrc\...\BuildTask.kt)。所以 server\webapp\package.json 里
    # 必须有一个 "tauri": "tauri" 脚本 —— 少了它报的是 gradle 里一句
    # `npm error Missing script: "tauri"`,然后被 tauri 包成一坨几十行的
    # Io(Env(...)) 嵌套错误,真正那一行几乎看不见。踩过。
    if ($andOut -match 'Missing script: "tauri"') {
        Fail '安卓版构建失败:server\webapp\package.json 里缺 "tauri": "tauri" 脚本'
        Fail 'gradle 的 rustBuild 任务是用 `npm run -- tauri ...` 回调 tauri CLI 的,少这个脚本就断在那儿'
        exit 1
    }
    if ($rc -ne 0) { Fail "安卓版控制台构建失败(退出码 $rc);上面有报错"; exit 1 }
    # 【产物路径以 tauri 自己说的为准】。它成功时会打:
    #     Finished 1 APK at:
    #         E:\...\app-universal-release-unsigned.apk
    # 认这一行,而不是去目录里"找最新的那个"。理由是两次都栽在猜路径上:
    #   · 写死路径 —— 名字随 tauri 版本和签名状态变(app-universal-release.apk /
    #     -unsigned.apk / 按 abi 分目录),升一次 tauri 就找不到了;
    #   · 找最新的 —— 构建失败时会捡起 gen\android 里躺着的上次产物(几百 MB 的 debug 包),
    #     打上"安卓版控制台"的名字发出去。实测撞过:符号链接失败、退出码非 0,
    #     而日志上是一行漂亮的 [OK] 安卓版控制台 254.5 MB。
    #   · 只认"比开工时间新的" —— 也不对:gradle 判定 UP-TO-DATE 时【不会重写文件】,
    #     于是一次完全成功的构建被判成"没产出"。也实测撞过。
    # tauri 报的这一行同时排除了以上三种:它只在真的产出时打,且指的就是这次的产物。
    $found = $andOut |
        ForEach-Object { "$_".Trim() } |
        Where-Object { $_ -match '\.apk$' -and (Test-Path -LiteralPath $_ -PathType Leaf) } |
        Select-Object -Last 1 | ForEach-Object { Get-Item -LiteralPath $_ }
    if (-not $found) {
        Fail '构建报成功,但输出里没有一行指向真实存在的 apk —— 不猜路径、不拿旧包凑数'
        Fail "自己去看看有什么: $(Join-Path $Tauri 'gen\android\app\build\outputs\apk')"
        exit 1
    }
    # gradle UP-TO-DATE 时文件不会重写,所以这不是错误 —— 但要说出来,
    # 免得改了代码却拿到上一次的产物还以为是新的。
    if ($found.LastWriteTime -lt $andStart) {
        Info "apk 是 gradle 判定 UP-TO-DATE 沿用的($($found.LastWriteTime))—— 内容和上次一致"
    }
    # ---- 签名 ----
    # 【-unsigned 的 apk 是装不上的】,adb install 直接拒:
    # INSTALL_PARSE_FAILED_NO_CERTIFICATES。而 Tauri 生成的 gen\android 没配
    # signingConfig,release 一律产出 *-unsigned.apk。
    #
    # 【为什么在这儿签,而不是去改 gen\android\app\build.gradle.kts】——
    # gen\ 是 `tauri android init` 的生成物、而且被 .gitignore 忽略了,改在那儿
    # 换台机器/重跑一次 init 就没了,又变成"发出去才发现装不上"。放在打包脚本里
    # 才是跟着仓库走的。
    #
    # 用 debug key 签:和 AutoAgent 的 release 一个路子(见它 build.gradle 的注释)——
    # 侧载分发、不上应用商店,同一把 key 能直接覆盖升级;换 key 反而要用户先卸载。
    # 【代价】debug.keystore 是每台机器一份,所以换机器打的包不能覆盖升级、要先卸载。
    # 真要长期发,该在仓库里放一把固定的 release key(gitignored),这里再指过去。
    $androidApk = Join-Path $Out "$AppName-安卓版.apk"
    if ($found.Name -notmatch 'unsigned') {
        Copy-Item $found.FullName $androidApk -Force
        Ok ("安卓版控制台 {0:N1} MB(gradle 已签名)" -f ($found.Length / 1MB))
    } else {
        # 取最新一版 build-tools:zipalign 和 apksigner 都在里面
        $bt = Get-ChildItem (Join-Path $Sdk 'build-tools') -Directory -ErrorAction SilentlyContinue |
              Sort-Object Name -Descending |
              Where-Object { (Test-Path (Join-Path $_.FullName 'apksigner.bat')) -and
                             (Test-Path (Join-Path $_.FullName 'zipalign.exe')) } |
              Select-Object -First 1
        $ks = Join-Path $env:USERPROFILE '.android\debug.keystore'
        if (-not $bt) {
            Fail "在 $Sdk\build-tools 下找不到带 apksigner + zipalign 的版本 —— 没法给 apk 签名"
            Fail '没签名的 apk 装不上,所以这个包不能发。用 sdkmanager 装一版 build-tools 再来。'
            exit 1
        }
        if (-not (Test-Path $ks)) {
            Fail "找不到 debug 签名库 $ks —— 没法给 apk 签名(没签名装不上)"
            Fail '用 Android Studio 编一次任意工程会自动生成它,或者 keytool 手动造一把。'
            exit 1
        }
        # 【签名库格式要看着办,不能默认】。现在的 Android Studio 造的 debug.keystore 是
        # PKCS12,老的是 JKS;而 apksigner 用的是【跑它那个 JDK 的默认类型】——
        # 这台机器 PATH 里 jdk1.8 在前,JDK8 默认 JKS,于是读 PKCS12 就报
        # "Invalid keystore format"。按文件头认:JKS 是 FE ED FE ED,PKCS12 是 DER(0x30)。
        $ksType = if ([IO.File]::ReadAllBytes($ks)[0] -eq 0xFE) { 'JKS' } else { 'PKCS12' }
        # zipalign 必须在签名【之前】做:签完再 align 会破坏签名。-p 让 so 按页对齐。
        $aligned = Join-Path $found.DirectoryName 'aligned.apk'
        $signed  = Join-Path $found.DirectoryName 'signed.apk'
        if (Test-Path $signed) { Remove-Item $signed -Force }   # 免得失败时验到上一次的
        $prev2 = $ErrorActionPreference; $ErrorActionPreference = 'Continue'
        $prevJava2 = $env:JAVA_HOME
        try {
            $env:JAVA_HOME = $Jdk    # apksigner.bat 认 JAVA_HOME;钉住它别让 PATH 里的 jdk8 说话
            & (Join-Path $bt.FullName 'zipalign.exe') -f -p 4 $found.FullName $aligned 2>&1 |
                ForEach-Object { Info $_ }
            if ($LASTEXITCODE -ne 0) { Fail "zipalign 失败(退出码 $LASTEXITCODE)"; exit 1 }
            # 【apksigner.bat 失败时也返回 0】——它是个 .bat 包装器,把 java 的退出码吃掉了。
            # 实测:签名报 "Invalid keystore format"、apk 根本没生成,而 $LASTEXITCODE 是 0。
            # 所以【不看退出码,看它说了什么 + 文件到底有没有】。
            $sg = cmd /c "`"$(Join-Path $bt.FullName 'apksigner.bat')`" sign --ks `"$ks`" --ks-type $ksType --ks-key-alias androiddebugkey --ks-pass pass:android --key-pass pass:android --out `"$signed`" `"$aligned`" 2>&1"
            if (($sg | Select-String -Pattern 'Exception|Failed to load signer|error:' -Quiet) -or
                (-not (Test-Path $signed))) {
                $sg | ForEach-Object { Info $_ }
                Fail "apksigner 签名失败(签名库 $ks,类型 $ksType)"
                exit 1
            }
            # 【签完必须验一遍】。"签名命令没报错"和"这个 apk 真能装上"是两件事,
            # verify 是唯一能在电脑上答出后者的检查 —— 否则又要等真机 install 才知道。
            # 同样不看退出码:成功时会打 "Signer #1 certificate DN",失败会打 "DOES NOT VERIFY"。
            $vf = cmd /c "`"$(Join-Path $bt.FullName 'apksigner.bat')`" verify --print-certs `"$signed`" 2>&1"
            if (($vf | Select-String -Pattern 'DOES NOT VERIFY|Exception' -Quiet) -or
                -not ($vf | Select-String -Pattern 'Signer #1 certificate DN' -Quiet)) {
                $vf | ForEach-Object { Info $_ }
                Fail 'apksigner verify 没通过 —— 这个 apk 装不上,不发'
                exit 1
            }
            Info (($vf | Select-String -Pattern 'Signer #1 certificate DN').Line)
        } finally {
            $ErrorActionPreference = $prev2
            if ($null -ne $prevJava2) { $env:JAVA_HOME = $prevJava2 } else { $env:JAVA_HOME = '' }
        }
        Copy-Item $signed $androidApk -Force
        Ok ("安卓版控制台 {0:N1} MB(已用 debug key 签名并验证通过)" -f ((Get-Item $signed).Length / 1MB))
        Info "签名库: $ks(换电脑打的包不能覆盖升级,要先卸载)"
    }
}

# ---------------- 6/7 组装 ----------------
Write-Host ''
Write-Host '[6/7] 组装便携包'
# 【只删【生成物】,不碰源文件】—— $Out 就是 client-portable 目录,里面除了产物,
# 还住着本打包脚本、给人双击的「一键打包.bat」、说明文档。早先那版"删掉除本脚本外的
# 一切"会把「一键打包.bat」一并删掉(它不是【正在跑的】脚本)—— 双击一次它就消失了。
# 所以改成【按名字只删生成物】:exe 和 payload。说明文档下面会覆盖重写,不用先删。
# 清理旧产物要【顽强】些:资源管理器开在 payload 里、上一版 exe 还开着、
# 杀软/索引器临时占用,都会让直接 Remove-Item 失败。三招:
#   ① 重试几次(躲开瞬时占用,也给用户关窗口的时间)
#   ② 仍不行就【改名挪走】——正被浏览的目录 / 正在运行的 exe 通常"能改名不能删",
#      改名后就能建新的继续打包,旧的留着下次清
#   ③ 连改名都失败才报错退出(那多半是文件夹里有文件被进程独占)
function Clear-Artifact($path, $label) {
    if (-not (Test-Path $path)) { return }
    for ($i = 1; $i -le 3; $i++) {
        try { Remove-Item $path -Recurse -Force -ErrorAction Stop; return }
        catch { Start-Sleep -Milliseconds 800 }
    }
    $old = "$path.__old-$(Get-Date -Format 'yyyyMMdd-HHmmss')"
    try {
        Move-Item $path $old -Force -ErrorAction Stop
        Info "$label 被占用,已挪到 $(Split-Path $old -Leaf)(可稍后手动删),继续打包"
        Remove-Item $old -Recurse -Force -ErrorAction SilentlyContinue  # 顺手试删,删不掉无所谓
    } catch {
        Fail "无法清理 $label —— 关掉正在浏览它的资源管理器窗口、或退出上一版 $AppName.exe 再试"
        exit 1
    }
}
if (Test-Path $Out) {
    # 清理前先请占用者让开 —— payload 连"改名都失败"几乎只有一个原因:里面有正在运行的
    # 可执行文件 / 被加载的 DLL,把整个目录锁住了。两个最常见的:
    #   ① 上一版控制台 exe(或它的 WebView2 子进程)还开着;
    #   ② 【adb server 常驻】—— 装机用过一次 adb,adb.exe 就作为后台守护一直跑(exe 关了也不退),
    #      句柄锁着 payload\...\adb.exe。
    # 只杀【从本产物目录 $Out 里启动的】进程(按可执行文件真实路径匹配),
    # 绝不误伤系统里别处的 adb / Android Studio / 其它程序。
    Get-Process -ErrorAction SilentlyContinue |
        Where-Object { $_.Path -and $_.Path.StartsWith($Out, [System.StringComparison]::OrdinalIgnoreCase) } |
        ForEach-Object { Info "清理前先关掉占用 payload 的进程: $($_.ProcessName)"; try { $_.Kill() } catch {} }
    Start-Sleep -Milliseconds 400  # 给句柄释放留点时间
    # 先扫掉上几次挪走没删成的残留(不占用的话这次就清了)
    Get-ChildItem $Out -Filter '*.__old-*' -Force -ErrorAction SilentlyContinue |
        ForEach-Object { Remove-Item $_.FullName -Recurse -Force -ErrorAction SilentlyContinue }
    Clear-Artifact (Join-Path $Out "$AppName.exe") 'exe'
    Clear-Artifact (Join-Path $Out 'payload') 'payload'
    # 【本地版】清掉早期版本留下的、现在已并进 exe 的遗留物(localserver.exe / web / bat 启动器)——
    # 否则重打后旧件还赖在包里,污染"就一个 exe"的干净树。data\ 是运行时状态(SQLite 库),
    # 不该随包分发,一并清掉(要留测试数据就别往同一个输出目录重打)。
    if ($Local) {
        foreach ($stale in 'localserver.exe', 'web', 'run-local.ps1', '本地服务端.bat', 'data') {
            $p = Join-Path $Out $stale
            if (Test-Path $p) { Remove-Item $p -Recurse -Force -ErrorAction SilentlyContinue; Info "清理遗留物: $stale" }
        }
    }
}
New-Item -ItemType Directory -Force $Out | Out-Null
Copy-Item $exe (Join-Path $Out "$AppName.exe") -Force

# 【本地版】后端已在编译期 include_bytes! 进控制台 exe(见 flash/localsrv.rs)——
# 不再放独立的 localserver.exe / web / bat 启动器:包里就一个 exe(+ payload 装机素材 + 重打入口)。
if ($Local) {
    # 只带一个"再打一次"入口(智能寻路到 ..\client-portable\build-portable.ps1),
    # 从 client-portable-local\ 里点就能重打,不用回在线菜单。
    $repack = Join-Path $PSScriptRoot '打本地包.bat'
    if (Test-Path $repack) { Copy-Item $repack (Join-Path $Out '打包本地.bat') -Force }
    Ok '本地版:前端 + Go 服务端 + SQLite 全在这一个 exe 里,双击即用(首次在 data\ 建库)'
}

# 装机素材:整个 deploy-phone 的内容放到 exe 旁边的 payload\ 里。
# 【程序按 exe 位置找 payload】,所以这个相对关系不能变 —— 只把 exe 拷出去会"包不完整"。
$payload = Join-Path $Out 'payload'
New-Item -ItemType Directory -Force $payload | Out-Null

# ---- 内核新鲜度守卫(这次就栽在这:打了旧内核还全程无报错)----
# agent\ 是内核(agent.bin / agent-386.bin)的【源头,编译产物】;deploy-phone\agent\ 只是
# 给打包用的拷贝,本该由 deploy-phone\build-installer.ps1 从 agent\ 刷过来。可这个脚本只
# 【原样拷 deploy-phone】——一旦重编了 agent\agent.bin 却忘了跑 build-installer,打进包、烧到
# 手机的就是旧内核,而且一路 OK。这里在拷进 payload 前,拿 agent\ 的 .bin 校一遍:新的自动
# 刷到 deploy-phone,并把【这次打进包的内核版本】显式打出来,一眼就能发现"怎么还是昨天的"。
# (注意:这里只管【免 APK 装机路径】用的裸内核 .bin;APK 已在上面 4/6 步重建并刷新;
#  免 APK 路径的 native so / 模型若变了,仍要跑 deploy-phone\build-installer.ps1 重组 deploy-phone。)
$agentDir = Join-Path $Root 'agent'
# 【变量名不能叫 $SO】。PowerShell 的变量名【不区分大小写】—— $SO 和循环变量 $so 是
# 同一个变量,所以 `foreach ($so in $SO)` 跑完一轮之后数组就被最后一个元素覆盖成了
# 一个字符串。第二个循环再 `foreach ($so in $SO)` 就只迭代一项。
# 实测后果:x86_64 这个【新增】架构只拷进去了 libppocr.so,另外三个 so 没拷 ——
# 而 arm64/x86 因为 deploy-phone 里早就有那四个文件、无事可做,看起来一切正常。
# 也就是说这个 bug 只在"加新架构"时发作,正好是这次要做的事。
$SoFiles = @('libc++_shared.so', 'libopencv_java4.so', 'libyolo.so', 'libppocr.so')  # 四个都要,少一个 agent 起不来
$Packed = @()
foreach ($a in $Want) {
    $canon    = Join-Path $agentDir $a.Bin
    $canonLib = Join-Path $agentDir "resources\libs\$($a.Abi)"
    # 【内核和 so 必须成套】—— 和 payload.rs 的 abis() 是同一条规矩。半套(有 bin 没 so)
    # 会让装机页把这台机器标成"支持",一路装到推 so 那步才在设备上炸,
    # 那时候人已经插着线在等结果了。所以这里就把半套的架构整个剔掉。
    $lack = @()
    if (-not (Test-Path $canon)) { $lack += $a.Bin }
    foreach ($so in $SoFiles) { if (-not (Test-Path (Join-Path $canonLib $so))) { $lack += "libs\$($a.Abi)\$so" } }
    if ($lack.Count) {
        if ($a.Abi -eq 'arm64-v8a') {
            Fail "arm64-v8a 的料不全(缺 $($lack -join ', '))—— 真机全靠它,这个包不能发"
            Fail '先跑 agent\yolo\native\build.bat 和 agent\ppocr\native\build.bat,再打包'
            exit 1
        }
        Warn "$($a.Abi) 料不全,本次不带这个架构(缺 $($lack -join ', '))"
        continue
    }
    # 刷到打包源。agent\ 是编译产物的【源头】,deploy-phone\agent\ 只是给打包用的拷贝,
    # 本该由 deploy-phone\build-installer.ps1 刷过来 —— 但那一步很容易忘,忘了就是
    # 「发出去的是旧内核,而且一路 OK」。所以这里按大小/时间自己校一遍。
    $pack = Join-Path $Phone ('agent\' + $a.Bin)
    $stale = (-not (Test-Path $pack)) -or
             ((Get-Item $canon).Length -ne (Get-Item $pack).Length) -or
             ((Get-Item $canon).LastWriteTime -gt (Get-Item $pack).LastWriteTime)
    if ($stale) { Copy-Item $canon $pack -Force; Ok "内核已从 agent\ 刷新到打包源: $($a.Bin)" }
    # so 同理:x86_64 是后补的架构,deploy-phone 里【根本没有】它的 libs 目录,
    # 只靠"原样拷 deploy-phone"永远拷不出来。
    $packLib = Join-Path $Phone "agent\resources\libs\$($a.Abi)"
    New-Item -ItemType Directory -Force $packLib | Out-Null
    foreach ($so in $SoFiles) {
        $s = Join-Path $canonLib $so; $d = Join-Path $packLib $so
        if ((-not (Test-Path $d)) -or ((Get-Item $s).Length -ne (Get-Item $d).Length) -or
            ((Get-Item $s).LastWriteTime -gt (Get-Item $d).LastWriteTime)) { Copy-Item $s $d -Force }
    }
    $Packed += $a
}
if (-not $Packed) { Fail '一个架构的料都不全,这个包装出来谁也装不了'; exit 1 }

# 把【这次打进包的内核版本】显式列出来,一眼就能发现"怎么还是昨天的"。
$newest = ($Packed | ForEach-Object { (Get-Item (Join-Path $Phone ('agent\' + $_.Bin))).LastWriteTime } |
           Measure-Object -Maximum).Maximum
foreach ($a in $Packed) {
    $f = Get-Item (Join-Path $Phone ('agent\' + $a.Bin))
    Info ("打包内核 {0,-12}: {1,11:N0} 字节  {2}" -f $a.Abi, $f.Length, $f.LastWriteTime)
    # 某个架构明显比最新的那个旧 = 多半只重编了一部分;那个架构的机器会烧到旧内核。
    # 不致命(别的架构不受影响),但必须说出来,否则就是"改动在某些机器上莫名不生效"。
    if (($newest - $f.LastWriteTime).TotalMinutes -gt 5) {
        Warn "$($a.Abi) 的内核比最新的旧 —— 像是这次没重编它,该架构的机器会烧到旧内核"
    }
}

# app.apk / tools(adb)照拷;agent\ 【不整目录拷】—— 上面已经按 $Packed 精确刷过了,
# 整目录拷会把没选中的架构(比如勾了 -NoX86 却还留在 deploy-phone 里的 x86 那 70MB so)
# 一起带进包,而 abis() 又会照实把它报成"支持",-NoX86 就白勾了。
foreach ($item in @('app.apk', 'tools')) {
    $src = Join-Path $Phone $item
    if (-not (Test-Path $src)) { Fail "deploy-phone 里缺 $item —— 先跑 deploy-phone\build-installer.ps1"; exit 1 }
    Copy-Item $src (Join-Path $payload $item) -Recurse -Force
}
New-Item -ItemType Directory -Force (Join-Path $payload 'agent\resources\libs') | Out-Null
foreach ($a in $Packed) {
    Copy-Item (Join-Path $Phone ('agent\' + $a.Bin)) (Join-Path $payload ('agent\' + $a.Bin)) -Force
    Copy-Item (Join-Path $Phone "agent\resources\libs\$($a.Abi)") (Join-Path $payload 'agent\resources\libs') -Recurse -Force
}
$models = Join-Path $Root 'agent\resources\models'
if (-not (Test-Path $models)) { Fail "缺 $models —— YOLO/OCR 模型没了,找图和识字都会静默不工作"; exit 1 }
Copy-Item $models (Join-Path $payload 'agent\resources') -Recurse -Force
Ok ("内核已进包: " + (($Packed | ForEach-Object { $_.Abi }) -join '、'))
# ADBKeyBoard(自动化中文输入,vendored)。缺了不阻断:少的只是顽固框输入兜底,别的照跑。
$adbkb = Join-Path $Phone 'ADBKeyboard.apk'
if (Test-Path $adbkb) { Copy-Item $adbkb (Join-Path $payload 'ADBKeyboard.apk') -Force; Ok 'ADBKeyBoard 已带上' }
else { Info 'deploy-phone 里没有 ADBKeyboard.apk(跑过 build-installer 就会有),本次不带自动化输入法' }
Ok ("素材 {0:N0} MB" -f ((Get-ChildItem $payload -Recurse -File | Measure-Object Length -Sum).Sum / 1MB))

# 说明书。用户拿到的是一个压缩包,里面必须自带"怎么用"。
# 【GBK 存 + 不带 BOM】—— 记事本默认按系统代码页读,UTF-8 存的中文在这儿是乱码。
# 带了安卓版控制台就在说明书里讲一句它是干什么的 —— 不讲的话对方看到一个
# 多出来的 apk,最可能的举动是把它装到【被控手机】上,那是另一个 App。
$androidNote = if ($androidApk) { @"

手机上也能看（可选）
----------------------------------------------------------------
包里还有一个 "$AppName-安卓版.apk"，装在【你自己】的手机上，
出门也能看设备、投屏、跑脚本。它只是控制台，没有装机功能
（装机要用电脑的 USB）。
别把它装到被控手机上 —— 那台装的是另一个 App，由上面的装机流程完成。
"@ } else { '' }

$readme = if ($Local) { @"
AutoAgent 云控台 —— 本地版（离线自用）
================================================================

一个 exe 就是全部
----------------------------------------------------------------
前端、服务端、数据库（SQLite）全都编译进了这一个 exe。
双击 "$AppName.exe"：它会自己在本机（$Server）把服务端起好、并打开控制台。
不连公网、不用填服务器地址、也不用点别的东西。

· 首次启动会在旁边建一个 data\ 目录（SQLite 库 + 你的脚本/素材 + 服务端日志）。
· 关掉控制台窗口 = 一起停掉服务端。
· 想清空重来：关掉后删掉 data\ 再开即可。

装手机
----------------------------------------------------------------
左边侧栏点【装机】：插上手机（先开 USB 调试）→ 自动出现在列表 → 勾选 → 开始安装。
装机要用旁边的 payload 目录，所以整个文件夹一起放、别只把 exe 拖出去。
（只想在本机用控制台、不装手机的话，可以删掉 payload\，只留 exe 也能跑。）

手机要先打开 USB 调试：
  设置 → 关于本机 → 连点"版本号"7 次 → 返回 → 开发者选项 → USB 调试
小米/红米还要额外打开同一页里的"USB 安装"。

这个包支持的手机类型
----------------------------------------------------------------
$(($Packed | ForEach-Object { "  · $($_.Abi.PadRight(12)) $($_.What)" }) -join "`n")
插上之后装机页会自己认，认不出来的会写明"不支持"，不用你判断。

出问题时
----------------------------------------------------------------
· 服务端日志在 data\localserver.log。
· 控制台一直显示"连接中"：多半是 $Server 被没退干净的旧实例占着 ——
  关掉所有本程序窗口，等几秒再开。
· 需要 WebView2 运行时（Win10 1803 以上和 Win11 都自带）。
"@ } else { @"
AutoAgent 云控台 —— 免安装版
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

装几台由你的 token 名额决定，装机页会显示"还能装 N 台"。

手机要先打开 USB 调试：
  设置 → 关于本机 → 连点"版本号"7 次 → 返回 → 开发者选项 → USB 调试
小米/红米还要额外打开同一页里的"USB 安装"。

装完之后，左边其余几项就是控制台：看设备、投屏、跑脚本。

这个包支持的手机类型
----------------------------------------------------------------
$(($Packed | ForEach-Object { "  · $($_.Abi.PadRight(12)) $($_.What)" }) -join "`n")
插上之后装机页会自己认，认不出来的会写明"不支持"，不用你判断。
$androidNote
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
"@ }
$path = Join-Path $Out '使用说明.txt'
[System.IO.File]::WriteAllText($path, ($readme -replace "`r?`n", "`r`n"), [System.Text.Encoding]::GetEncoding('GBK'))
Ok '使用说明.txt (GBK + CRLF)'

# ---------------- 7/7 校验 ----------------
Write-Host ''
Write-Host '[7/7] 校验(拿产物自己验,不是拿仓库验)'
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
    # 【变量名不能叫 $root】—— PowerShell 变量不区分大小写,$root 就是文件开头那个
    # $Root(仓库根)。原来这里一赋值就把仓库根覆盖成了 payload 目录,后面任何用
    # $Root 的代码都会算出 <产物>\payload\... 这种路径。潜伏很久没暴露,是因为
    # 这段之后一直没人再用 $Root;加了压包那步(它要写 server\site\dl)当场就跑偏了。
    # 这个文件里同一个坑踩过两次,另一次是 $SO / $so(见上面 $SoFiles 的注释)。
    $checkRoot = (($check -split "`n" | Where-Object { $_ -match '素材根目录' }) -replace '.*?: ', '').Trim()
    $checkRoot = $checkRoot -replace '^\\\\\?\\', ''
    if ($checkRoot -like "$Out*") { Ok '素材确实在包里(不是读到了开发机的仓库)' }
    else { Fail "自检说完整,但读的是 $checkRoot —— 那是开发机上的仓库,发出去会炸"; exit 1 }
} else {
    Fail '自检没通过,这个包不能发'
    exit 1
}

# 统计只算真正的产物,排除被占用而挪走、还没删掉的 *.__old-* 残留(否则虚报文件数/体积)
$outFiles = Get-ChildItem $Out -Recurse -File | Where-Object { $_.FullName -notmatch '\.__old-' }
$size = ($outFiles | Measure-Object Length -Sum).Sum / 1MB
Write-Host ''
Write-Host ("  完成:{0} 个文件, {1:N0} MB" -f $outFiles.Count, $size)
Write-Host "  $Out"
Write-Host ("  Windows 便携包(手机端架构: {0})" -f (($Packed | ForEach-Object { $_.Abi }) -join '、'))
if ($androidApk) { Write-Host ("  安卓版控制台: {0}" -f (Split-Path $androidApk -Leaf)) }
# 没打齐四个架构就明说少了哪个。【不能默不作声】—— 少一个架构的后果要等到
# 对方插上那种手机、装机页写"不支持"才暴露,而那时候没人会想到是打包时漏了料。
$absent = @($AbiTable | Where-Object { $Packed.Abi -notcontains $_.Abi })
if ($absent) {
    Write-Host ''
    Warn ("这个包不含: " + (($absent | ForEach-Object { "$($_.Abi)($($_.What))" }) -join '、'))
    Warn '那类手机/模拟器插上去会显示"不支持"。要补:先备好该架构的 ncnn + OpenCV 预编库,'
    Warn '跑 agent\yolo\native\build.bat 和 agent\ppocr\native\build.bat,再重打包。'
}
# ---------------- 压包 + 发布到上传暂存区 ----------------
# 【为什么不放 server\site\ 下面】那儿的东西会被打包服务端时拷进 web\,跟着部署包走 ——
# 而这些是几百 MB 的安装包,不该塞进 25MB 的部署包里(两个平台各一份就是 1.5GB),
# 发版节奏也完全不同(改一行 Go 代码不需要重发安装包)。
#
# 落点 dist\exeApk\ 对应线上:
#   /opt/1panel/www/sites/frpc.api-y.cn/index/exeApk/
# 由 nginx 的 location /exeApk/ 直发(见 deploy-server\nginx-autogov.conf)——
# 【必须有那条 nginx 规则】,否则请求会被 location / 代理给 Go,而 Go 的 web 根里
# 没有这些文件,结果是 404。二维码那次就是这么踩的。
#
# 【zip 里不放构建脚本】build-portable.ps1/.sh 是我们自己用的,对客户只是个
# 看不懂的文件,双击还会弹 PowerShell。安卓版 apk 也单独发,不塞进 Windows 包里。
if ($Zip) {
    Write-Host ''
    Write-Host '[+] 压包并放入上传暂存区 dist\exeApk\'
    # 【变量名不能叫 $Zip】—— PowerShell 变量不区分大小写,它就是上面那个
    # [switch]$Zip 参数本身,赋字符串会当场报类型错,而前面 7 步全成功了,
    # 看起来像打包失败。(build-installer.ps1 里踩过同一个坑。)
    $dl = Join-Path $Root 'dist\exeApk'
    New-Item -ItemType Directory -Force $dl | Out-Null

    $zipName = "$AppName-便携版-win-x64.zip"
    $zipPath = Join-Path $dl $zipName
    if (Test-Path $zipPath) { Remove-Item $zipPath -Force }
    $items = Get-ChildItem $Out -Exclude 'build-portable.ps1', 'build-portable.sh', '一键打包.bat',
                                         '*.zip', "$AppName-安卓版.apk", '*.__old-*'
    Info '正在压缩(300+ MB,约 1-3 分钟)…'
    Compress-Archive -Path $items -DestinationPath $zipPath
    $zipMB = [math]::Round((Get-Item $zipPath).Length / 1MB, 1)
    Ok ("$zipName  {0} MB(目录 {1:N0} MB → 压缩率 {2}%)" -f $zipMB, $size, [math]::Round($zipMB / $size * 100))

    # 安卓版控制台单独发一份 —— 它是独立产物,不该让人为了一个 21MB 的 apk 下 300MB
    if ($androidApk) {
        Copy-Item $androidApk (Join-Path $dl (Split-Path $androidApk -Leaf)) -Force
        Ok ("$(Split-Path $androidApk -Leaf)  {0:N1} MB" -f ((Get-Item $androidApk).Length / 1MB))
    }

    # 顺手把体积写回 downloads.json —— 【不然页面上的数字迟早和实际对不上】。
    # 手填的那种"88 MB"就是这么来的:第一次写对了,之后没人回来改。
    $dj = Join-Path $Root 'server\site\downloads.json'
    if (Test-Path $dj) {
        $j = Get-Content $dj -Raw -Encoding UTF8 | ConvertFrom-Json
        foreach ($it in $j.items) {
            switch ($it.id) {
                # 【只写 size 和 url,绝不动 state】。
                # 本脚本知道的是"我在本地压出了这个文件",而 state 表达的是
                # "线上能不能下到" —— 后者还取决于文件传上去了没、nginx 那条
                # location /exeApk/ 加了没。脚本无从判断,擅自改成 ready 的后果是
                # 官网上出现一个点下去 404 的下载按钮 —— 比灰着的"即将上线"糟得多。
                # 所以 state 留给人在验证过线上真能下之后手动改。
                'win-console' {
                    $it.size = "$zipMB MB"; $it.url = "/exeApk/$zipName"
                }
                'android-console' {
                    if ($androidApk) {
                        $n = Split-Path $androidApk -Leaf
                        $it.size = "{0:N1} MB" -f ((Get-Item $androidApk).Length / 1MB)
                        $it.url = "/exeApk/$n"
                    }
                }
            }
        }
        $j.updatedAt = (Get-Date -Format 'yyyy-MM-dd')
        # 【不带 BOM】—— 前端 fetch 后 JSON.parse,BOM 会让它在第一个字符上报错
        [IO.File]::WriteAllText($dj, ($j | ConvertTo-Json -Depth 6), (New-Object Text.UTF8Encoding $false))
        Ok 'downloads.json 已更新(体积 + 下载链接)'
        Info 'state 没动 —— 文件传上去、nginx 规则加好、浏览器验证真能下之后,再手动改成 ready'
    }
    Info "暂存目录: $dl"
    Info '上传到服务器:  <站点根>/exeApk/   (整个目录内容传上去即可)'
    Info '线上地址:      https://frpc.api-y.cn/exeApk/<文件名>'
    Warn '前提:nginx 要有 location /exeApk/ 那条规则,否则请求会走到 Go 那边、404'
}

Write-Host ''
Write-Host '  发给别人:把这个目录压成 zip 整个发过去,'
Write-Host ("  但【别带上 {0} 和 build-portable.sh】—— 那是我们自己打包用的。" -f (Split-Path $PSCommandPath -Leaf))
Write-Host '  对方解压 → 双击 exe → 左边选「装机」。'
Write-Host ''
Write-Host '  要 macOS / Linux 的包:把仓库同步到那台机器,在那儿跑 build-portable.sh。'
Write-Host '  (Tauri 的 webview 是各系统自带的,从 Windows 交叉编译不出来)'
Write-Host ''
