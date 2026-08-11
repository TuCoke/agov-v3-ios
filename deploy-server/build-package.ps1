# 打包服务端 + 控制台前端,产物固定输出到 server\pKRDbh\
#
# 之前这套流程一直是手敲命令,每次都要记住"vite 输出在 dist 但 Go 服务的是 server/web"
# 这类细节,漏一步就上线一个旧前端。固化成脚本,顺带把踩过的坑做成校验。
#
# 用法:
#   .\build-package.ps1              # 全量:前端 + 后端
#   .\build-package.ps1 -SkipWeb     # 只重编 Go(前端没改时更快)
#   .\build-package.ps1 -NoEnv       # 不打包 llm.env(里面有 API key)

param(
    [switch]$SkipWeb,   # 跳过前端构建
    [switch]$NoEnv      # 不带 llm.env
)

$ErrorActionPreference = 'Stop'
$Root    = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Definition)
$WebApp  = Join-Path $Root 'server\webapp'
$WebDir  = Join-Path $Root 'server\web'
$OutDir  = Join-Path $Root 'server\pKRDbh'
$Deploy  = Join-Path $Root 'deploy-server'

function Line   { Write-Host ('-' * 62) -ForegroundColor DarkGray }
function Title  ($t) { Write-Host ''; Write-Host "  $t" -ForegroundColor Cyan; Line }
function Step   ($n, $t) { Write-Host ''; Write-Host "[$n/5] $t" -ForegroundColor White -BackgroundColor DarkBlue }
function Ok     ($t) { Write-Host "  [OK]   $t" -ForegroundColor Green }
function Warn   ($t) { Write-Host "  [注意] $t" -ForegroundColor Yellow }
function Fail   ($t) { Write-Host "  [失败] $t" -ForegroundColor Red }
function Info   ($t) { Write-Host "  $t" -ForegroundColor Gray }

Title 'AutoGov 服务端打包'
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
        & npm run build 2>&1 | Select-Object -Last 5 | ForEach-Object { Info $_ }
        if ($LASTEXITCODE -ne 0) { Fail '前端构建失败'; exit 1 }
    } finally { Pop-Location }

    # vite 现在【直接】输出到 server\web(vite.config.ts 的 outDir: '../web'),
    # 不再需要从 webapp\dist 手动同步。
    #
    # 这里原来是"清空 server\web,再从 webapp\dist 复制" —— 那是 outDir 还是 dist
    # 时代的写法。改了 outDir 之后这段就成了【破坏性操作】:先删掉刚构建好的前端,
    # 再从一个已经不存在的 dist 复制,结果是 web 目录被清空、线上白屏。
    # 校验步骤会拦住它(assets 为空直接 exit),但那时前端已经被删了。
    Ok "前端已构建到 server\web(vite outDir 直出)"
}
$assets = Get-ChildItem (Join-Path $WebDir 'assets') -File -ErrorAction SilentlyContinue
if (-not $assets) { Fail 'server\web\assets 是空的,前端没同步成功'; exit 1 }
foreach ($a in $assets) { Info ("  {0}  {1} KB" -f $a.Name, [math]::Round($a.Length / 1KB)) }

# ---------- 2. 后端 ----------
Step 2 '交叉编译 Linux 服务端'
if (Test-Path $OutDir) {
    Set-Location $Root   # 别站在要删的目录里
    try { Remove-Item $OutDir -Recurse -Force -ErrorAction Stop }
    catch { Fail "无法清空 $OutDir —— 关掉正在浏览它的窗口再试"; exit 1 }
}
New-Item -ItemType Directory -Path $OutDir -Force | Out-Null

$env:GOOS = 'linux'; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'
try {
    & go build -C (Join-Path $Root 'server') -trimpath -ldflags '-s -w' -o (Join-Path $OutDir 'autogov-server') .
    $rc = $LASTEXITCODE
} finally {
    $env:GOOS = ''; $env:GOARCH = ''; $env:CGO_ENABLED = ''
}
if ($rc -ne 0) { Fail 'Go 编译失败'; exit 1 }
$bin = Get-Item (Join-Path $OutDir 'autogov-server')
Ok ("autogov-server  {0} MB" -f [math]::Round($bin.Length / 1MB, 1))

# ---------- 3. 组装 ----------
Step 3 '组装部署包'
Copy-Item $WebDir (Join-Path $OutDir 'web') -Recurse
Copy-Item (Join-Path $Deploy 'install-server.sh')   $OutDir
Copy-Item (Join-Path $Deploy 'nginx-autogov.conf')  $OutDir
Ok 'web / install-server.sh / nginx-autogov.conf'

$envSrc = Join-Path $Root 'llm.env'
if ($NoEnv) {
    Warn 'llm.env 未打包(-NoEnv);线上没有它会提示"缺 LLM_API_KEY",AI 执行不可用'
} elseif (Test-Path $envSrc) {
    Copy-Item $envSrc (Join-Path $OutDir 'llm.env')
    Ok 'llm.env(含 API key —— 这个包别外传)'
} else {
    Warn '仓库根没有 llm.env,跳过'
}

# ---------- 4. 校验 ----------
Step 4 '校验(都是踩过的坑)'
$bad = 0

# install-server.sh 必须是 LF:带 \r 的 shebang 在 Linux 上会报
# "/usr/bin/env: 'bash\r': No such file or directory" —— 线上踩过
$shBytes = [IO.File]::ReadAllBytes((Join-Path $OutDir 'install-server.sh'))
$crlf = 0
for ($i = 1; $i -lt $shBytes.Length; $i++) { if ($shBytes[$i] -eq 10 -and $shBytes[$i - 1] -eq 13) { $crlf++ } }
if ($crlf -gt 0) { Fail "install-server.sh 有 $crlf 处 CRLF,到 Linux 上跑不起来"; $bad++ }
else { Ok 'install-server.sh 行尾是 LF' }

# 二进制里应该能找到这些字符串,找不到说明编的是旧代码
$txt = [Text.Encoding]::UTF8.GetString([IO.File]::ReadAllBytes((Join-Path $OutDir 'autogov-server')))
foreach ($k in @('llm.env 已加载', '/mcp', '设备上线')) {
    if ($txt.Contains($k)) { Ok "二进制含 `"$k`"" } else { Fail "二进制里找不到 `"$k`""; $bad++ }
}

# 前端产物要跟 index.html 引用的文件名对得上(改了文件名却没同步会 404 白屏)
$idx = Get-Content (Join-Path $OutDir 'web\index.html') -Raw
foreach ($a in (Get-ChildItem (Join-Path $OutDir 'web\assets') -File)) {
    if ($idx.Contains($a.Name)) { Ok "index.html 引用了 $($a.Name)" }
    else { Warn "web\assets\$($a.Name) 没被 index.html 引用(可能是残留)" }
}

if ($bad -gt 0) { Write-Host ''; Fail "$bad 项校验未通过,先修掉再上线"; exit 1 }

# ---------- 5. 汇总 ----------
Step 5 '完成'
$files = Get-ChildItem $OutDir -Recurse -File
$files | Select-Object @{n = '文件'; e = { $_.FullName.Replace($OutDir + '\', '') } },
                       @{n = 'KB'; e = { [math]::Round($_.Length / 1KB) } } |
    Format-Table -AutoSize
Ok ("共 {0} 个文件, {1} MB" -f $files.Count, [math]::Round(($files | Measure-Object Length -Sum).Sum / 1MB, 1))

Write-Host ''
Info '上线步骤:'
Write-Host @"
    scp -r "$OutDir\*"  root@<服务器>:/root/autogov/
    ssh root@<服务器>
    cd /root/autogov && bash install-server.sh <token>

  注意:install-server.sh 用的是 systemctl restart,不是 enable --now ——
  后者对已在运行的服务不重启,会出现"部署了但还是旧版本"(踩过)。
"@ -ForegroundColor Gray
Write-Host ''
