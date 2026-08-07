# 组装「烧录包」:把 adb、APK、脚本、说明拼成一个可以整个发给别人的文件夹。
#
# 用法:
#   .\make-kit.ps1                                   # 用默认服务端地址
#   .\make-kit.ps1 -Server 1.2.3.4:9091 -Token xx123 # 指定服务端(小白拿到后直接回车即可)
#   .\make-kit.ps1 -Zip                              # 顺便打成 zip 方便发送
#
# 产物在 flash\dist\AutoAgent-烧录包\

param(
    [string]$Server = 'ws://49.235.187.13:9091/agent',
    [string]$Token  = '',
    [string]$Apk    = '',
    [switch]$Zip
)

$ErrorActionPreference = 'Stop'
$Root = Split-Path -Parent $MyInvocation.MyCommand.Definition
$Src  = Join-Path $Root 'src'
$Out  = Join-Path $Root 'dist\AutoAgent-烧录包'

function Ok   ($t) { Write-Host "  [OK]   $t" -ForegroundColor Green }
function Info ($t) { Write-Host "  $t" -ForegroundColor Gray }
function Fail ($t) { Write-Host "  [失败] $t" -ForegroundColor Red }

Write-Host ''
Write-Host '  组装 AutoAgent 烧录包' -ForegroundColor Cyan
Write-Host ('-' * 60) -ForegroundColor DarkGray

# ---- 找 APK:优先参数,其次最新的构建产物 ----
if (-not $Apk) {
    $cands = @(
        (Join-Path $Root '..\AutoAgent\app\build\outputs\apk\debug\app-debug.apk'),
        (Join-Path $Root '..\AutoAgent-latest.apk')
    ) | Where-Object { Test-Path $_ } | ForEach-Object { Get-Item $_ }
    if (-not $cands) { Fail '找不到 APK,请先构建 AutoAgent 或用 -Apk 指定路径'; exit 1 }
    $Apk = ($cands | Sort-Object LastWriteTime -Descending | Select-Object -First 1).FullName
}
if (-not (Test-Path $Apk)) { Fail "APK 不存在: $Apk"; exit 1 }
$apkItem = Get-Item $Apk
Info ("APK: {0}  ({1} MB, {2})" -f $apkItem.Name, [math]::Round($apkItem.Length / 1MB, 1), $apkItem.LastWriteTime)

# ---- 找 adb:三件套必须齐(adb.exe 少了任一 dll 都跑不起来) ----
$adbDirs = @('E:\leidian\LDPlayer9', 'E:\Program Files\Nox\bin', 'C:\Users\Public\Android\platform-tools')
$adbDir = $null
foreach ($d in $adbDirs) {
    if ((Test-Path (Join-Path $d 'adb.exe')) -and
        (Test-Path (Join-Path $d 'AdbWinApi.dll')) -and
        (Test-Path (Join-Path $d 'AdbWinUsbApi.dll'))) { $adbDir = $d; break }
}
if (-not $adbDir) { Fail '找不到完整的 adb(需 adb.exe + AdbWinApi.dll + AdbWinUsbApi.dll)'; exit 1 }
Info "adb: $adbDir"

# ---- 服务端地址容错:允许只写 IP 或 IP:端口 ----
if ($Server -notmatch '^wss?://') { $Server = 'ws://' + $Server }
if ($Server -notmatch '/agent\s*$') { $Server = $Server.TrimEnd('/') + '/agent' }
if ($Server -notmatch '^wss?://[^/]+:\d+/') { $Server = $Server -replace '^(wss?://[^/:]+)(/.*)$', '$1:9091$2' }
Info "服务端: $Server"
Info ("token : " + $(if ($Token) { $Token } else { '(空)' }))

# ---- 清空输出目录 ----
# 先离开输出目录:当前 shell 的工作目录若在里面(或资源管理器开着它),删除会被占用挡下
Set-Location $Root
if (Test-Path $Out) {
    # 上一次烧录跑过包里的 adb.exe,它会常驻成 adb server 并锁住自己的 exe 文件,
    # 不先停掉就删不动整个目录。只停从这个目录启动的那个。
    $oldAdb = Join-Path $Out 'tools\adb.exe'
    if (Test-Path $oldAdb) { & $oldAdb kill-server 2>&1 | Out-Null; Start-Sleep -Milliseconds 500 }
    try { Remove-Item $Out -Recurse -Force -ErrorAction Stop }
    catch { Fail "无法清空 $Out —— 请先关掉正在浏览该目录的窗口/程序再重试"; exit 1 }
}
New-Item -ItemType Directory -Path (Join-Path $Out 'tools') -Force | Out-Null

# ---- 拷贝 ----
Copy-Item $Apk (Join-Path $Out 'AutoAgent.apk') -Force
foreach ($f in @('adb.exe', 'AdbWinApi.dll', 'AdbWinUsbApi.dll')) {
    Copy-Item (Join-Path $adbDir $f) (Join-Path $Out "tools\$f") -Force
}

# ---- 脚本 + 说明:按各自要求的编码写出 ----
# .bat  -> 纯 ASCII + CRLF(cmd 按代码页解析,非 ASCII 会被拆成乱码当命令跑;
#          纯 LF 还会让 call :label 按字节偏移找不到标签 —— 两个坑都踩过)
$bat = Get-Content (Join-Path $Src '一键烧录.bat') -Raw
$bat = $bat -replace "`r`n", "`n" -replace "`n", "`r`n"
$nonAscii = [regex]::Matches($bat, '[^\x00-\x7F]')
if ($nonAscii.Count -gt 0) { Fail "一键烧录.bat 含 $($nonAscii.Count) 个非 ASCII 字符,必须全改成英文"; exit 1 }
[IO.File]::WriteAllText((Join-Path $Out '一键烧录.bat'), $bat, [Text.Encoding]::ASCII)

# .ps1 / .txt -> UTF-8 **带 BOM**:Windows PowerShell 5.1 和记事本都靠 BOM 认 UTF-8,
#                没 BOM 会按 GBK 解释,中文全变乱码
$utf8bom = New-Object Text.UTF8Encoding($true)
foreach ($f in @('flash.ps1', '使用说明.txt')) {
    $c = Get-Content (Join-Path $Src $f) -Raw -Encoding UTF8
    [IO.File]::WriteAllText((Join-Path $Out $f), $c, $utf8bom)
}

# ---- config.txt:制作方预设,烧录时直接回车即可 ----
$cfg = @"
# 烧录默认参数(烧录时直接回车就用这里的值)
server=$Server
token=$Token
"@
[IO.File]::WriteAllText((Join-Path $Out 'config.txt'), $cfg, $utf8bom)

# ---- 汇总 ----
Write-Host ''
$files = Get-ChildItem $Out -Recurse -File
$total = [math]::Round(($files | Measure-Object Length -Sum).Sum / 1MB, 1)
$files | Select-Object @{n = '文件'; e = { $_.FullName.Replace($Out + '\', '') } },
                       @{n = 'MB'; e = { [math]::Round($_.Length / 1MB, 2) } } |
    Format-Table -AutoSize
Ok "烧录包已生成: $Out  (共 $total MB)"

if ($Zip) {
    $zip = "$Out.zip"
    if (Test-Path $zip) { Remove-Item $zip -Force }
    Info '正在压缩(APK 已是压缩格式,这一步省不了多少体积)...'
    Compress-Archive -Path $Out -DestinationPath $zip -CompressionLevel Fastest
    Ok ("已打包: $zip  ({0} MB)" -f [math]::Round((Get-Item $zip).Length / 1MB, 1))
}

Write-Host ''
Info '把这个文件夹整个发给对方,让他双击里面的「一键烧录.bat」即可。'
Write-Host ''
