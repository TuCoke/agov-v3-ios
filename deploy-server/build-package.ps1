# 打包服务端 + 控制台前端,产物固定输出到 server\pKRDbh\
#
# 【出两套】:linux\(VPS,systemd 常驻) 和 windows\(本机双击就跑)。
# 两边各自完整、可以单独发出去 —— web\ 各存一份是刻意的:少一份的那种"共享目录"
# 一旦有人只拷走其中一个文件夹,就会变成"程序有了、页面 404"。700KB 不值得省。
#
# 之前这套流程一直是手敲命令,每次都要记住"vite 输出在 dist 但 Go 服务的是 server/web"
# 这类细节,漏一步就上线一个旧前端。固化成脚本,顺带把踩过的坑做成校验。
#
# 用法:
#   .\build-package.ps1              # 全量:前端 + 两个平台的后端
#   .\build-package.ps1 -SkipWeb     # 只重编 Go(前端没改时更快)
#   .\build-package.ps1 -NoEnv       # 不打包 llm.env(里面有 API key)
#   .\build-package.ps1 -Zip         # 顺便各打一个 zip 好发出去

param(
    [switch]$SkipWeb,   # 跳过前端构建
    [switch]$NoEnv,     # 不带 llm.env
    [switch]$Zip        # 额外打 zip
)

$ErrorActionPreference = 'Stop'
$Root    = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Definition)
$WebApp  = Join-Path $Root 'server\webapp'
$WebDir  = Join-Path $Root 'server\web'
# 官网首页(手写静态,不是 vite 产物)。和 server\web 分开放是刻意的 ——
# 见下面组装那一步的注释:放进 web\ 会被 vite 的 emptyOutDir 清掉,也会被打进 exe。
$SiteDir = Join-Path $Root 'server\site'
$OutDir  = Join-Path $Root 'server\pKRDbh'
$Deploy  = Join-Path $Root 'deploy-server'
$OutLin  = Join-Path $OutDir 'linux'
$OutWin  = Join-Path $OutDir 'windows'

function Line   { Write-Host ('-' * 62) -ForegroundColor DarkGray }
function Title  ($t) { Write-Host ''; Write-Host "  $t" -ForegroundColor Cyan; Line }
function Step   ($n, $t) { Write-Host ''; Write-Host "[$n/5] $t" -ForegroundColor White -BackgroundColor DarkBlue }
function Ok     ($t) { Write-Host "  [OK]   $t" -ForegroundColor Green }
function Warn   ($t) { Write-Host "  [注意] $t" -ForegroundColor Yellow }
function Fail   ($t) { Write-Host "  [失败] $t" -ForegroundColor Red }
function Info   ($t) { Write-Host "  $t" -ForegroundColor Gray }

Title 'AutoGov 服务端打包(Linux + Windows)'
Info "仓库: $Root"
Info "产物: $OutDir"

# Go 不一定在 PATH 里
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    $env:PATH = "C:\Program Files\Go\bin;$env:PATH"
}
if (-not (Get-Command go -ErrorAction SilentlyContinue)) { Fail '找不到 go,请先装 Go 或把它加进 PATH'; exit 1 }

# ---------- 1. 前端 ----------
Step 1 '构建控制台前端'
if ($SkipWeb) {
    Warn '已跳过(-SkipWeb),将沿用 server\web 里现有的前端'
} else {
    if (-not (Get-Command npm -ErrorAction SilentlyContinue)) { Fail '找不到 npm'; exit 1 }
    Push-Location $WebApp
    try {
        # 【必须用 cmd /c,不能直接写 & npm】,而且这一段要把 ErrorActionPreference 放开。
        #
        # 在 Windows PowerShell 5.1 里,"npm" 解析到的是 npm.ps1 这个 shim;
        # 只要 vite 往 stderr 写一行【警告】,shim 就在 $ErrorActionPreference='Stop'
        # 下抛 NativeCommandError —— 于是构建明明成功(退出码 0),打包却报
        # "Build failed with code 1"。踩过一次:一条无害的
        # "xxx is dynamically imported but also statically imported" 警告就够了。
        #
        # pwsh 7 默认不把原生命令的 stderr 当错误,所以【同一个脚本我这边跑得过、
        # 双击 bat 就炸】—— 这类只在一种环境下出现的失败最难查。
        # 判成败一律看退出码。
        $prev = $ErrorActionPreference
        $ErrorActionPreference = 'Continue'
        try {
            cmd /c "npm run build 2>&1" | Select-Object -Last 6 | ForEach-Object { Info $_ }
            $rc = $LASTEXITCODE
        } finally { $ErrorActionPreference = $prev }
        if ($rc -ne 0) { Fail "前端构建失败(退出码 $rc)"; exit 1 }
    } finally { Pop-Location }

    # vite 现在【直接】输出到 server\web(vite.config.ts 的 outDir: '../web'),
    # 不再需要从 webapp\dist 手动同步。
    #
    # 这里原来是"清空 server\web,再从 webapp\dist 复制" —— 那是 outDir 还是 dist
    # 时代的写法。改了 outDir 之后这段就成了【破坏性操作】:先删掉刚构建好的前端,
    # 再从一个已经不存在的 dist 复制,结果是 web 目录被清空、线上白屏。
    Ok "前端已构建到 server\web(vite outDir 直出)"
}
$assets = Get-ChildItem (Join-Path $WebDir 'assets') -File -ErrorAction SilentlyContinue
if (-not $assets) { Fail 'server\web\assets 是空的,前端没同步成功'; exit 1 }
foreach ($a in $assets) { Info ("  {0}  {1} KB" -f $a.Name, [math]::Round($a.Length / 1KB)) }

# ---------- 2. 后端(两个平台) ----------
Step 2 '编译服务端(Linux + Windows)'
if (Test-Path $OutDir) {
    Set-Location $Root   # 别站在要删的目录里
    try { Remove-Item $OutDir -Recurse -Force -ErrorAction Stop }
    catch { Fail "无法清空 $OutDir —— 关掉正在浏览它的窗口再试"; exit 1 }
}
New-Item -ItemType Directory -Path $OutLin, $OutWin -Force | Out-Null

# CGO_ENABLED=0 是硬要求:sqlite 用的是纯 Go 实现(modernc.org/sqlite),
# 一旦开了 cgo,交叉编译就要一整套目标平台的 C 工具链,这条路当场断掉。
function Build-Platform($goos, $dir, $suffix) {
    $env:GOOS = $goos; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'
    try {
        $targets = @(
            @{ pkg = '.';            out = "autogov-server$suffix" },
            # token 管理命令必须一起打包 —— 多租户之后,token 是【每个部署实例各自库里的一行记录】,
            # 不是全局密钥。本机生成的在别处无效,所以每个部署都必须能自己发/吊销/查看。
            @{ pkg = './cmd/token';  out = "token$suffix" },
            # 迁移工具:把改造前的 JSON 档案导进库。一次性,但要能在目标机上跑。
            @{ pkg = './cmd/import'; out = "import-legacy$suffix" },
            # 建库工具。服务端【不会自己建 database】—— 那需要 CREATE DATABASE 权限,
            # 不该让一个常驻服务一直握着。首次部署先用它建库,之后服务端只管建表。
            @{ pkg = './cmd/dbinit'; out = "dbinit$suffix" }
        )
        foreach ($t in $targets) {
            & go build -C (Join-Path $Root 'server') -trimpath -ldflags '-s -w -checklinkname=0' `
                -o (Join-Path $dir $t.out) $t.pkg
            if ($LASTEXITCODE -ne 0) { return $false }
            $b = Get-Item (Join-Path $dir $t.out)
            Ok ("{0,-8} {1,-24} {2} MB" -f $goos, $t.out, [math]::Round($b.Length / 1MB, 1))
        }
        return $true
    } finally {
        $env:GOOS = ''; $env:GOARCH = ''; $env:CGO_ENABLED = ''
    }
}

if (-not (Build-Platform 'linux'   $OutLin '')) { Fail 'Linux 编译失败'; exit 1 }
if (-not (Build-Platform 'windows' $OutWin '.exe')) { Fail 'Windows 编译失败'; exit 1 }

# ---------- 3. 组装 ----------
Step 3 '组装部署包'

# 前端两边各放一份。
#
# 只有 vite 生成的 index.html 该进包。server\web 根目录下的【其它】.html 都是手工放的
# (index.legacy.html = React 重写前的旧控制台,uptest.html = 上传测试页),
# vite 的 emptyOutDir 清不掉它们,于是一路跟着发出去。
#
# 这不只是多几个文件的事:旧控制台【不走 TokenGate】,等于一个绕过门页的入口。
# 真正的防线是后端 withAuth(严格模式下它只能拿到一堆 401、界面是空的),
# 但宽松模式下它就是个能用的后门界面 —— 没有任何理由把它发出去。
#
# 用"除 index.html 外全排除"而不是列黑名单:以后再多一个测试页会自动挡掉,
# 不用指望有人记得回来改这里。
foreach ($d in @($OutLin, $OutWin)) {
    $w = Join-Path $d 'web'
    Copy-Item $WebDir $w -Recurse
    Get-ChildItem $w -Filter *.html -File |
        Where-Object { $_.Name -ne 'index.html' } |
        ForEach-Object { Remove-Item $_.FullName -Force }

    # ---- 官网首页占根,控制台挪到 /console/ ----
    #
    # 【这一步是纯目录搬运,服务端一行路由代码都没有】。摆成:
    #     web/index.html          官网首页(来自 server\site)
    #     web/downloads.json      下载列表
    #     web/console/index.html  控制台入口(就是 vite 产的那份,整份挪进去)
    #     web/assets/…            控制台资源,【留在根不动】
    # http.FileServer 天然把 /console/ 解析成 console/index.html;而那份 index.html
    # 引用的是绝对路径 /assets/xxx.js,正好命中根下的 assets —— 所以 vite 的 base
    # 不用改。base 一改 Tauri 客户端就废(它加载 exe 内 bundle 根的 index.html,
    # 会去找不存在的 /console/assets/…),一份产物同时供服务端和客户端就靠这个。
    #
    # 官网【不放在 server\web 里】也是同一个原因:Tauri 的 frontendDist 指着整个
    # server\web,放进去会被一起打进 exe —— 客户端根本不需要官网。
    if (Test-Path $SiteDir) {
        New-Item -ItemType Directory -Path (Join-Path $w 'console') -Force | Out-Null
        Move-Item (Join-Path $w 'index.html') (Join-Path $w 'console\index.html') -Force
        # 【dl\ 不进部署包】那是几百 MB 的下载产物(便携包 zip / apk),两个平台各拷一份
        # 就是 1.5GB 的部署包,而它们和服务端二进制的发版节奏根本不同。
        # 做法:部署包不带,单独 scp 到线上的 <install>/web/dl/;install-server.sh 会在
        # 覆盖 web/ 时把它保下来(见那边的注释)。
        Copy-Item (Join-Path $SiteDir '*') $w -Recurse -Force -Exclude 'dl'
        if (Test-Path (Join-Path $w 'dl')) { Remove-Item (Join-Path $w 'dl') -Recurse -Force }
        if (-not (Test-Path (Join-Path $w 'index.html'))) {
            Fail "server\site 里没有 index.html —— 根路径会变成目录列表(而且控制台已挪进 console\,原来那份不在根了)"
            exit 1
        }
    } else {
        # 没有官网目录时保持老样子:控制台仍在根。宁可这样,也不要把根变成 404。
        Warn "没找到 $SiteDir,本次不带官网首页;控制台仍在根路径 /"
    }
}
if (Test-Path $SiteDir) { Ok 'web(官网首页占根 + 控制台在 /console/,两边各一份)' }
else { Ok 'web(两边各一份,已排除非构建产物 html)' }

# Linux:安装脚本 + nginx 配置
Copy-Item (Join-Path $Deploy 'install-server.sh')   $OutLin
Copy-Item (Join-Path $Deploy 'nginx-autogov.conf')  $OutLin
# WebRTC TURN 凭证(gitignored 的 webrtc.env)。带上它,线上 install-server.sh 会自动 source,
# 不用每次手动传 AUTOGO_TURN_* env。没有这个文件时不报错(留空=线上无 TURN,启动日志会警告)。
$WebrtcEnv = Join-Path $Deploy 'webrtc.env'
if (Test-Path $WebrtcEnv) {
    Copy-Item $WebrtcEnv $OutLin
    Ok 'linux: install-server.sh / nginx-autogov.conf / webrtc.env(含 TURN)'
} else {
    Warn 'linux: install-server.sh / nginx-autogov.conf(没找到 deploy-server\webrtc.env,线上将无 TURN 中继)'
}

# Windows:启动脚本。必须是 GBK —— cmd 按当前代码页解析 .bat,
# 存成 UTF-8 的话中文会被拆成乱码字节,轻则显示乱码、重则被当命令执行(踩过)。
$gbk = [Text.Encoding]::GetEncoding('GBK')
$srcBat = Join-Path $Deploy '启动服务端.bat'
$txt = [IO.File]::ReadAllText($srcBat, $gbk)
$txt = ($txt -replace "`r`n", "`n") -replace "`n", "`r`n"   # 统一 CRLF
[IO.File]::WriteAllText((Join-Path $OutWin '启动服务端.bat'), $txt, $gbk)
Ok 'windows: 启动服务端.bat (GBK + CRLF)'

# 数据库连接串写进包里,这样部署时【一个字都不用输】。
#
# 只从打包机的环境变量取,不从任何提交进 git 的文件读 —— 密码不进仓库。
# 产物目录本身已经 gitignore,所以 db.env 只存在于本地和发出去的包里。
$dbDsn = $env:AUTOGO_MYSQL_DSN
if ($dbDsn) {
    foreach ($d in @($OutLin, $OutWin)) {
        # 写成 LF:这个文件要在 Linux 上被 grep/cut 解析,带 \r 的话
        # 连接串尾巴会多一个回车符,报错还特别难看懂(连不上却说不出为什么)。
        [IO.File]::WriteAllText((Join-Path $d 'db.env'), "AUTOGO_MYSQL_DSN=$dbDsn`n")
    }
    Ok 'db.env(连接串,部署时自动读 —— 这个包别外传)'
} else {
    Warn '未设 AUTOGO_MYSQL_DSN,包里不带连接串;部署时要手动传或写 /etc/autogo-server.env'
}

# 【卡密加密密钥【不】打进包里】。
#
# 它和 db.env(库地址+密码)必须分开走:放一起的话,这个包一泄露就是
# 库、密码、解密钥匙一锅端 —— 加密就白做了。加密的全部意义就在于
# "拿到库的人拿不到钥匙"。
#
# 密钥怎么过去:部署时用环境变量传一次,装脚本会存进 /etc/autogo-server.env(600),
# 以后升级会自动沿用,不用再传。

$envSrc = Join-Path $Root 'llm.env'
if ($NoEnv) {
    Warn 'llm.env 未打包(-NoEnv);没有它会提示"缺 LLM_API_KEY",AI 执行不可用'
} elseif (Test-Path $envSrc) {
    foreach ($d in @($OutLin, $OutWin)) { Copy-Item $envSrc (Join-Path $d 'llm.env') }
    Ok 'llm.env(含 API key —— 这个包别外传)'
} else {
    Warn '仓库根没有 llm.env,跳过'
}

# ---------- 4. 校验 ----------
Step 4 '校验(都是踩过的坑)'
$bad = 0

# install-server.sh 必须是 LF:带 \r 的 shebang 在 Linux 上会报
# "/usr/bin/env: 'bash\r': No such file or directory" —— 线上踩过
$shBytes = [IO.File]::ReadAllBytes((Join-Path $OutLin 'install-server.sh'))
$crlf = 0
for ($i = 1; $i -lt $shBytes.Length; $i++) { if ($shBytes[$i] -eq 10 -and $shBytes[$i - 1] -eq 13) { $crlf++ } }
if ($crlf -gt 0) { Fail "install-server.sh 有 $crlf 处 CRLF,到 Linux 上跑不起来"; $bad++ }
else { Ok 'install-server.sh 行尾是 LF' }

# Windows 启动脚本反过来:必须 CRLF + GBK + 自己 chcp 936。
# 少了 chcp 那行,Win11 开了"UTF-8 全球语言支持"的机器上整屏中文都是乱码(踩过)。
$bb = [IO.File]::ReadAllBytes((Join-Path $OutWin '启动服务端.bat'))
if ($bb[0] -eq 0xEF -and $bb[1] -eq 0xBB) { Fail '启动服务端.bat 带 UTF-8 BOM,cmd 会报错'; $bad++ }
else { Ok '启动服务端.bat 无 BOM' }
if ($gbk.GetString($bb) -match 'chcp\s+936') { Ok '启动服务端.bat 有 chcp 936' }
else { Fail '启动服务端.bat 缺 chcp 936,在 UTF-8 代码页的机器上会乱码'; $bad++ }

# 二进制里应该能找到这些字符串,找不到说明编的是旧代码。
#
# 后两条是【install-server.sh 与二进制之间的暗契约】,断了不会报错、只会静默失效:
#   "初始 token"  —— 安装脚本从 journalctl 里 grep 这句话把 bootstrap token 捞给用户。
#                    日志文案一改,脚本捞到空,用户拿不到 token 又看不出哪儿错了。
#   "AUTOGO_STRICT" —— 严格模式的开关名。脚本往 systemd 里写这个环境变量,
#                    二进制里没有就说明打的是多租户改造【之前】的版本,--strict 形同虚设。
#
# 【挑标记的规矩:能对结构就别对文案】。
# 这里原来有一条 "llm.env 已加载",那是启动日志的原话。模型配置从 llm.env 挪进数据库
# 之后那句话不存在了,于是打包直接报两条失败 —— 而代码是【对的】,坏的是校验本身。
# 换成两个不会随文案漂的标记:
#   "llm_models"                 建表语句,模型进库这件事在不在,一目了然
#   "llm.env 导入成公共模型"      升级路径:老部署的 llm.env 会被自动导入,没有它
#                                升上去就变成"一个模型都没配",而配置文件还在原地躺着
foreach ($pair in @(@{d = $OutLin; f = 'autogov-server' }, @{d = $OutWin; f = 'autogov-server.exe' })) {
    $t = [Text.Encoding]::UTF8.GetString([IO.File]::ReadAllBytes((Join-Path $pair.d $pair.f)))
    foreach ($k in @('llm_models', 'llm.env 导入成公共模型', '/mcp', '设备上线', '初始 token', 'AUTOGO_STRICT', '已创建账号')) {
        if ($t.Contains($k)) { Ok "$($pair.f) 含 `"$k`"" } else { Fail "$($pair.f) 里找不到 `"$k`""; $bad++ }
    }
}

# 前端产物要跟 index.html 引用的文件名对得上(改了文件名却没同步会 404 白屏)。
# 【要核的是控制台那份 index.html,不是根上的官网首页】—— 带官网时控制台已挪进
# console\,而根上换成了官网(它当然不引用 /assets)。拿错文件核会把一个好包判成坏包。
$consoleIdx = Join-Path $OutLin 'web\console\index.html'
if (-not (Test-Path $consoleIdx)) { $consoleIdx = Join-Path $OutLin 'web\index.html' }
$idx = Get-Content $consoleIdx -Raw
foreach ($a in (Get-ChildItem (Join-Path $OutLin 'web\assets') -File)) {
    if ($idx.Contains($a.Name)) { Ok "控制台 index.html 引用了 $($a.Name)" }
    else { Warn "web\assets\$($a.Name) 没被控制台 index.html 引用(可能是残留)" }
}

# 官网首页必须在根,且必须能读到下载列表 —— 少任何一个,访客打开 / 看到的是
# 目录列表或者一个空表格,而这两种都不会报错。
if (Test-Path $SiteDir) {
    foreach ($f in @('web\index.html', 'web\downloads.json', 'web\console\index.html')) {
        if (Test-Path (Join-Path $OutLin $f)) { Ok $f } else { Fail "包里缺 $f"; $bad++ }
    }
    # downloads.json 是运行时 fetch 的,格式坏了页面上只会显示"读取失败" —— 这儿先验一遍
    try {
        $dl = Get-Content (Join-Path $OutLin 'web\downloads.json') -Raw | ConvertFrom-Json
        Ok ("downloads.json 合法,共 {0} 个下载项" -f $dl.items.Count)
    } catch { Fail "downloads.json 不是合法 JSON: $_"; $bad++ }
}

if ($bad -gt 0) { Write-Host ''; Fail "$bad 项校验未通过,先修掉再上线"; exit 1 }

# ---------- 5. 汇总 ----------
Step 5 '完成'
foreach ($d in @($OutLin, $OutWin)) {
    $fs = Get-ChildItem $d -Recurse -File
    Ok ("{0,-8} {1} 个文件, {2} MB" -f (Split-Path $d -Leaf), $fs.Count,
        [math]::Round(($fs | Measure-Object Length -Sum).Sum / 1MB, 1))
}

if ($Zip) {
    foreach ($d in @($OutLin, $OutWin)) {
        $zip = Join-Path $OutDir ("autogov-server-{0}.zip" -f (Split-Path $d -Leaf))
        if (Test-Path $zip) { Remove-Item $zip -Force }
        Compress-Archive -Path (Join-Path $d '*') -DestinationPath $zip
        Ok ("已压缩 {0} ({1} MB)" -f (Split-Path $zip -Leaf), [math]::Round((Get-Item $zip).Length / 1MB, 1))
    }
}

Write-Host ''
Info '上线步骤:'
Write-Host @"
  [0] 数据库(MySQL)。第一次部署先建库,服务端自己【不会】建 database ——
      那需要 CREATE DATABASE 权限,不该让常驻服务一直握着。
        dbinit -dsn "user:pass@tcp(host:3306)/" -db autogov
      建好之后,服务端启动时会自动建表/补 schema。

  [Linux / VPS]
    scp -r "$OutLin\*"  root@<服务器>:/root/autogov/
    ssh root@<服务器>
    cd /root/autogov
    AUTOGO_MYSQL_DSN='user:pass@tcp(host:3306)/autogov' sudo -E bash install-server.sh --strict
                                                             ↑ -E 必须带,否则环境变量传不进 sudo
    连接串会存进 /etc/autogo-server.env (600,只有 root 可读),
    升级时不用再传一遍 —— 装脚本会自己从那儿读回来。

  [Windows / 本机]
    把 windows\ 整个目录拷到目标机器
    先用记事本打开「启动服务端.bat」,填上 AUTOGO_MYSQL_DSN 那一行,再双击
    (那个文件是 GBK 编码,别用按 UTF-8 保存的编辑器改,中文会全毁)

  数据分两处:租户/账号/卡/设备档案在 MySQL;素材图、脚本、内核包在 DATA_DIR。
  【两边连同一个 DSN 就是同一套数据】—— 账号和卡在哪台机器上发的都通用。

  首次连一个空库时会打印初始 token 和 admin 密码,只此一次。
  忘了用 token 命令重置:  token -db "<DSN>" -reset admin -password 新密码

  --strict 公网必加:不加就是"不带 token 也放行",多租户隔离等于没有。

  注意:install-server.sh 用的是 systemctl restart,不是 enable --now ——
  后者对已在运行的服务不重启,会出现"部署了但还是旧版本"(踩过)。
"@ -ForegroundColor Gray
Write-Host ''
