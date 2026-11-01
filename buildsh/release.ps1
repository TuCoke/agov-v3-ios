# ============================================================================
#  release.ps1 —— 一条命令：改版本号 → 编全部端 → 传服务器 → 更新下载清单 → 校验
#
#  为什么要有这个脚本
#  ---------------------------------------------------------------------------
#  2026-11-01 的教训：那批包是【手工】一步步打出来的，其中最容易漏的一步是
#  "把新内核同步进 APK 的 assets"。漏了它，官网上的包内置的还是 10-30 的旧内核，
#  用户装上就是会崩的版本 —— 而这一切都不会报错，只会静默地发错东西。
#  所以把整条链路固化下来，让"发版"变成一条命令，而不是一段记忆。
#
#  用法
#  ---------------------------------------------------------------------------
#    powershell -ExecutionPolicy Bypass -File buildsh\release.ps1
#        默认：三个端各把末位版本 +1，全量编译，上传，改清单，校验
#
#    ... -Plan                      只打印计划（版本、产物路径、将上传的文件），不编译不上传
#    ... -NoBump                    不改版本号，用当前仓库里的版本
#    ... -Version 0.1.5             三端统一指定版本
#    ... -SkipWindows               只出安卓两个包（快一半）
#    ... -SkipWindows -SkipAndroid  只出 Gomaton
#    ... -NoUpload                  只编译打包，产物留在本地 dist（联调用）
#    ... -NoKernel                  复用 v2\dist 里已有内核，不重编（内核没改时省 2 分钟）
#    ... -Commit                    成功后自动 git commit + push（版本号与清单）
#
#  前置条件
#  ---------------------------------------------------------------------------
#    Go / NDK / JDK17 / Cargo / Android SDK 与平时手工打包时一致；
#    SSH 私钥能免密登录服务器（默认 ~\.ssh\meli_deploy）。
# ============================================================================

[CmdletBinding()]
param(
    [string]$Version = "",
    [switch]$NoBump,
    [switch]$SkipWindows,
    [switch]$SkipAndroid,
    [switch]$SkipGomaton,
    [switch]$NoKernel,
    [switch]$NoUpload,
    [switch]$NoVerify,
    [switch]$Commit,
    [switch]$Plan,

    [string]$KeyPath = "$env:USERPROFILE\.ssh\meli_deploy",
    [string]$SshTarget = "root@49.235.187.13",
    [string]$RemoteDir = "/opt/1panel/www/sites/frpc.api-y.cn/index/exeApk",
    [string]$RemoteManifest = "/opt/1panel/www/sites/frpc.api-y.cn/index/web/downloads.json",
    [string]$BaseUrl = "https://frpc.api-y.cn"
)

$ErrorActionPreference = 'Stop'
# Windows PowerShell 5.1 默认可能还是 TLS 1.0，访问 https 会握手失败
try { [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12 } catch { }
$Root = Split-Path -Parent $PSScriptRoot          # 仓库根
$LogFile = Join-Path $PSScriptRoot "release.log"
$Tmp = Join-Path $env:TEMP ("agov-release-" + (Get-Date -Format 'HHmmss'))

# ---------------------------------------------------------------- 日志与步骤
function Say  ($m) { $line = "[{0}] {1}" -f (Get-Date -Format 'HH:mm:ss'), $m; Write-Host $line; Add-Content -Path $LogFile -Value $line -Encoding utf8 }
function Step ($m) { Say ""; Say ("=== " + $m + " ===") }
function Ok   ($m) { Say ("  [OK]   " + $m) }
function Info ($m) { Say ("         " + $m) }
function Warn ($m) { Say ("  [!!]   " + $m) }
function Fail ($m) { Say ("  [X]    " + $m); throw $m }

New-Item -ItemType Directory -Force -Path $Tmp | Out-Null
Say "仓库: $Root"
Say ("日志: " + $LogFile)

# ---------------------------------------------------------------- 版本号读写
function Get-VersionFrom($path, $pattern) {
    if (-not (Test-Path $path)) { Fail "找不到 $path" }
    $m = Select-String -Path $path -Pattern $pattern | Select-Object -First 1
    if (-not $m) { Fail "在 $path 里找不到版本号（模式 $pattern）" }
    if ($m.Matches.Count -gt 0) { return $m.Matches[0].Groups[1].Value }
    return $m.Line.Trim()
}

function Set-VersionIn($path, $pattern, $ver) {
    $s = [IO.File]::ReadAllText($path)
    $new = [regex]::Replace($s, $pattern, { param($mm) $mm.Value.Replace($mm.Groups[1].Value, $ver) }, 1)
    if ($new -eq $s) { return }   # 值没变就别写盘，也别报警
    [IO.File]::WriteAllText($path, $new, (New-Object System.Text.UTF8Encoding($false)))
}

function Bump-Patch([string]$v) {
    $p = $v.Split('.')
    if ($p.Length -lt 3) { return ($v + ".1") }
    $p[2] = [string]([int]$p[2] + 1)
    return ($p -join '.')
}

$F = @{
    AgentGradle  = Join-Path $Root 'AutoAgent\app\build.gradle'
    GomatonGradle= Join-Path $Root 'locaAgent\app\build.gradle'
    TauriConf    = Join-Path $Root 'server\webapp\src-tauri\tauri.conf.json'
    CargoToml    = Join-Path $Root 'server\webapp\src-tauri\Cargo.toml'
}
$P = @{
    AgentGradle  = 'versionName\s+"([0-9]+\.[0-9]+\.[0-9]+)"'
    TauriConf    = '"version"\s*:\s*"([0-9]+\.[0-9]+\.[0-9]+)"'
    CargoToml    = '(?m)^version\s*=\s*"([0-9]+\.[0-9]+\.[0-9]+)"'
}

# ---------------------------------------------------------------- 版本确定
Step "1/7 确定版本号"
$vAgent   = Get-VersionFrom $F.AgentGradle   $P.AgentGradle
$vGomaton = Get-VersionFrom $F.GomatonGradle $P.AgentGradle
$vWin     = Get-VersionFrom $F.TauriConf     $P.TauriConf
Info ("当前  Windows 控制台 v{0} / Android 被控端 v{1} / Gomaton v{2}" -f $vWin, $vAgent, $vGomaton)

if ($Version) {
    if ($Version -notmatch '^[0-9]+\.[0-9]+\.[0-9]+$') { Fail "-Version 必须是 x.y.z，收到 '$Version'" }
    $vWin = $vAgent = $vGomaton = $Version
    Info ("指定版本 v{0}（三端统一）" -f $Version)
} elseif (-not $NoBump) {
    $vWin = Bump-Patch $vWin; $vAgent = Bump-Patch $vAgent; $vGomaton = Bump-Patch $vGomaton
    Info ("各末位 +1 -> Windows v{0} / Android v{1} / Gomaton v{2}" -f $vWin, $vAgent, $vGomaton)
} else {
    Info "保持现有版本（-NoBump）"
}

# 【-Plan 只算不写】计划模式下不能动仓库文件，否则"看一眼"就把版本号改了
if (-not $Plan) {
    Set-VersionIn $F.AgentGradle   $P.AgentGradle   $vAgent
    Set-VersionIn $F.GomatonGradle $P.AgentGradle   $vGomaton
    Set-VersionIn $F.TauriConf     $P.TauriConf     $vWin
    Set-VersionIn $F.CargoToml     $P.CargoToml     $vWin
    Ok ("版本号已写入 4 个文件")
} else {
    Info "（-Plan 只计算版本，不写入文件）"
}

# ---------------------------------------------------------------- 产物与上传名
$Art = @{}
$Art.Windows = Join-Path $Root 'dist\exeApk\AutoAgent云控台-便携版-win-x64.zip'
$Art.Agent   = Join-Path $Root 'AutoAgent\app\build\outputs\apk\release\app-release.apk'
$Art.GomA    = Join-Path $Root ("locaAgent\app\build\outputs\apk\release\Gomaton-{0}-arm64-v8a.apk" -f $vGomaton)
$Art.GomX    = Join-Path $Root ("locaAgent\app\build\outputs\apk\release\Gomaton-{0}-x86_64.apk"    -f $vGomaton)

$Up = @{}
$Up.Windows = 'AutoAgent云控台-便携版-win-x64.zip'
$Up.Agent   = "AutoAgent-$vAgent.apk"
$Up.GomA    = "Gomaton-$vGomaton-arm64-v8a.apk"
$Up.GomX    = "Gomaton-$vGomaton-x86_64.apk"

# ---------------------------------------------------------------- 计划模式
if ($Plan) {
    Step "计划（-Plan 不编译、不上传）"
    $todo = @()
    if (-not $SkipGomaton) { $todo += "Gomaton v$vGomaton -> $($Up.GomA) / $($Up.GomX)" }
    if (-not $SkipAndroid) { $todo += "Android 被控端 v$vAgent -> $($Up.Agent)" }
    if (-not $SkipWindows) { $todo += "Windows 控制台 v$vWin -> $($Up.Windows)" }
    if (-not $NoKernel)    { $todo += "重编内核 agent-arm64 / agent-x86（x86_64）" }
    $todo | ForEach-Object { Info ("· " + $_) }
    Info ("上传目录: " + $(if ($NoUpload) { "（-NoUpload，不上传）" } else { "$SshTarget`:$RemoteDir" }))
    Info ("清单:     " + $RemoteManifest)
    Say ""; Ok "计划结束"; exit 0
}

# ---------------------------------------------------------------- 环境检查
Step "2/7 环境检查"
$go = (Get-Command go -ErrorAction SilentlyContinue)
if (-not $go) { Warn "PATH 里没有 go，尝试 C:\Program Files\Go\bin"; $env:PATH = "C:\Program Files\Go\bin;$env:PATH" }
$cargo = (Get-Command cargo -ErrorAction SilentlyContinue)
if (-not $cargo) { $env:PATH = "$env:USERPROFILE\.cargo\bin;$env:PATH" }
if (-not $env:JAVA_HOME) { $env:JAVA_HOME = 'C:\Users\Public\jdk17' }
if (-not $env:ANDROID_HOME) { $env:ANDROID_HOME = 'C:\Users\Public\android-sdk' }
$env:ANDROID_SDK_ROOT = $env:ANDROID_HOME
Info ("go      : " + $env:PATH.Split(';')[0])
Info ("JAVA_HOME: " + $env:JAVA_HOME)
Info ("SDK      : " + $env:ANDROID_HOME)
foreach ($t in @('C:\Users\Public\android-ndk-r27c', 'C:\Users\Public\OpenCV-android-sdk')) {
    if (-not (Test-Path $t)) { Warn "缺工具链目录: $t（编译内核会失败）" } else { Info ("toolchain: " + $t) }
}

# ---------------------------------------------------------------- 编内核
if (-not $NoKernel) {
    Step "3/7 编内核（v2\dist）"
    & powershell -NoProfile -ExecutionPolicy Bypass -File (Join-Path $Root 'buildsh\lib\build.ps1') -Task agent-arm64 -Version ((Get-Date).ToString('yyyyMMddHHmmss')) 2>&1 |
        Select-String -Pattern 'OK\]|X\]|失败' | Select-Object -Last 3 | ForEach-Object { Info $_.Line.Trim() }
    if ($LASTEXITCODE -ne 0) { Fail "agent-arm64 编译失败" }
    & powershell -NoProfile -ExecutionPolicy Bypass -File (Join-Path $Root 'buildsh\lib\build.ps1') -Task agent-x86 -Version ((Get-Date).ToString('yyyyMMddHHmmss')) 2>&1 |
        Select-String -Pattern 'OK\]|X\]|失败' | Select-Object -Last 3 | ForEach-Object { Info $_.Line.Trim() }
    if ($LASTEXITCODE -ne 0) { Fail "agent-x86 编译失败" }
    $k1 = Join-Path $Root 'v2\dist\agent-arm64.bin'; $k2 = Join-Path $Root 'v2\dist\agent-amd64.bin'
    foreach ($k in @($k1, $k2)) {
        if (-not (Test-Path $k)) { Fail "内核没产出: $k" }
        Info ("{0}  {1:N0} 字节  {2}" -f (Split-Path $k -Leaf), (Get-Item $k).Length, (Get-Item $k).LastWriteTime.ToString('HH:mm'))
    }
    Ok "内核已更新"
} else {
    Step "3/7 编内核（跳过 -NoKernel）"
}

# ---------------------------------------------------------------- 安卓被控端
if (-not $SkipAndroid) {
    Step "4/7 Android 被控端 APK"
    # 【关键一步】把 v2\dist 的新内核同步进 APK 的 assets。
    # 漏了它 = 官网上的包内置旧内核，而且不会有任何报错。
    # 【同步内核算这里，不调 sync-assets.bat】
    # 那个 .bat 的长中文 REM 行会被 cmd 当命令解析（'而热更新又只认自己那份' 不是命令），
    # 在 $ErrorActionPreference='Stop' 下 stderr 直接变成致命错误。纯 PowerShell 干同样的事更稳。
    $AS = Join-Path $Root 'AutoAgent\app\src\main\assets'
    $abiMap = @{ 'arm64-v8a' = 'agent-arm64.bin'; 'x86_64' = 'agent-amd64.bin' }
    foreach ($abi in $abiMap.Keys) {
        $bin = Join-Path $Root ("v2\dist\" + $abiMap[$abi])
        $lib = Join-Path $Root ("v2\device\android\resources\libs\" + $abi)
        if (-not (Test-Path $bin)) { Fail "缺内核: $bin" }
        if (-not (Test-Path $lib)) { Fail "缺原生库: $lib" }
        $dst = Join-Path $AS $abi
        New-Item -ItemType Directory -Force -Path $dst | Out-Null
        Copy-Item $bin (Join-Path $dst 'agent.bin') -Force
        foreach ($so in @('libc++_shared.so', 'libopencv_java4.so', 'libyolo.so', 'libppocr.so')) {
            $srcso = Join-Path $lib $so
            if (-not (Test-Path $srcso)) { Fail "缺 $so（$abi）" }
            # .so 存成 .so.bin：AGP 对 .so 后缀强制不压缩，换个后缀能省 ~40% 体积
            Copy-Item $srcso (Join-Path $dst ($so + '.bin')) -Force
            Remove-Item (Join-Path $dst $so) -Force -ErrorAction SilentlyContinue
        }
        Info ("assets\{0}\  agent.bin {1:N0} 字节" -f $abi, (Get-Item $bin).Length)
    }
    # 不在本次清单里的架构要清掉：留着旧内核会让那台设备跑到过期版本
    foreach ($stale in @('x86', 'armeabi-v7a')) {
        $d = Join-Path $AS $stale
        if (Test-Path $d) { Remove-Item $d -Recurse -Force; Info ("已移除 assets\{0}（无对应预编库）" -f $stale) }
    }
    # 模型与 framework 桥
    $mdl = Join-Path $AS 'models'; New-Item -ItemType Directory -Force -Path $mdl | Out-Null
    $M = Join-Path $Root 'v2\device\android\resources\models'
    foreach ($pair in @(@{ s = "$M\yolo\yolov8n.bin"; d = 'yolov8n.bin' },
                        @{ s = "$M\yolo\yolov8n.param"; d = 'yolov8n.param' },
                        @{ s = "$M\ocr\det.bin"; d = 'ocr_det.bin' },
                        @{ s = "$M\ocr\det.param"; d = 'ocr_det.param' },
                        @{ s = "$M\ocr\rec.bin"; d = 'ocr_rec.bin' },
                        @{ s = "$M\ocr\rec.param"; d = 'ocr_rec.param' })) {
        if (Test-Path $pair.s) { Copy-Item $pair.s (Join-Path $mdl $pair.d) -Force } else { Warn ("缺模型 " + $pair.s) }
    }
    $dex = Join-Path $Root 'v2\device\android\resources\utils.dex'
    if (Test-Path $dex) { Copy-Item $dex (Join-Path $AS 'utils.dex') -Force }
    Ok "assets 已同步（内核 + 原生库 + 模型 + utils.dex）"

    Push-Location (Join-Path $Root 'AutoAgent')
    try {
        # 【先把输出整段收下来，再过滤】直接 `gradlew ... | Select-Object -First 2` 会在第 2 行
        # 就掐断管道，等于把 gradlew 提前杀掉 —— 退出码变非 0，脚本就会误报"编译失败"。
        $out = & .\gradlew.bat assembleRelease --console=plain 2>&1
        $rc = $LASTEXITCODE
        $out | Select-String -Pattern 'BUILD SUCCESSFUL|BUILD FAILED|FAILURE:' | Select-Object -First 3 | ForEach-Object { Info $_.Line.Trim() }
        if ($rc -ne 0) { $out | Select-Object -Last 25 | ForEach-Object { Info $_ }; Fail "APK 编译失败（退出码 $rc）" }
    } finally { Pop-Location }
    if (-not (Test-Path $Art.Agent)) { Fail "APK 没产出: $($Art.Agent)" }
    Ok ("APK  {0:N1} MB" -f ((Get-Item $Art.Agent).Length / 1MB))
} else { Step "4/7 Android 被控端 APK（跳过）" }

# ---------------------------------------------------------------- Gomaton
if (-not $SkipGomaton) {
    Step "5/7 Gomaton 脱机版 APK"
    # Gomaton 的离线内核是 local-kernel（和 v2 那套不是同一个），
    # 所以 -NoKernel 只跳过 v2 时，这里仍要跟随同一个开关：不加 -SkipKernel 就重编。
    $gomArg = @('-Abi', 'arm64-v8a,x86_64')
    if ($NoKernel) { $gomArg += '-SkipKernel' }
    & powershell -NoProfile -ExecutionPolicy Bypass -File (Join-Path $Root 'locaAgent\build-apk.ps1') @gomArg 2>&1 |
        Select-String -Pattern 'OK\]|\[X\]|BUILD|完成' | Select-Object -Last 6 | ForEach-Object { Info $_.Line.Trim() }
    foreach ($a in @($Art.GomA, $Art.GomX)) {
        if (-not (Test-Path $a)) { Fail "Gomaton 没产出: $a" }
        Ok ("{0}  {1:N1} MB" -f (Split-Path $a -Leaf), ((Get-Item $a).Length / 1MB))
    }
} else { Step "5/7 Gomaton 脱机版 APK（跳过）" }

# ---------------------------------------------------------------- Windows 控制台
if (-not $SkipWindows) {
    Step "6/7 Windows 便携包"
    & powershell -NoProfile -ExecutionPolicy Bypass -File (Join-Path $Root 'client-portable\build-portable.ps1') -Zip -NoAgentBuild 2>&1 |
        Select-String -Pattern 'OK\]|\[X\]|完成|结论' | Select-Object -Last 8 | ForEach-Object { Info $_.Line.Trim() }
    if (-not (Test-Path $Art.Windows)) { Fail "便携包没产出: $($Art.Windows)" }
    Ok ("{0}  {1:N1} MB" -f (Split-Path $Art.Windows -Leaf), ((Get-Item $Art.Windows).Length / 1MB))
} else { Step "6/7 Windows 便携包（跳过）" }

# ---------------------------------------------------------------- 上传 + 清单
Step "7/7 上传与下载清单"
$payload = @()
if (-not $SkipWindows -and (Test-Path $Art.Windows)) { $payload += @{ Local = $Art.Windows; Name = $Up.Windows } }
if (-not $SkipAndroid -and (Test-Path $Art.Agent))   { $payload += @{ Local = $Art.Agent;   Name = $Up.Agent } }
if (-not $SkipGomaton -and (Test-Path $Art.GomA))    { $payload += @{ Local = $Art.GomA;    Name = $Up.GomA } }
if (-not $SkipGomaton -and (Test-Path $Art.GomX))    { $payload += @{ Local = $Art.GomX;    Name = $Up.GomX } }

if ($payload.Count -eq 0) { Fail "没有任何产物可上传" }
foreach ($p in $payload) { Info ("{0,-46} {1,8:N1} MB" -f $p.Name, ((Get-Item $p.Local).Length / 1MB)) }

if ($NoUpload) {
    Warn "跳过上传（-NoUpload）：产物在 dist / build\outputs 里"
    Say ""; Ok "完成（未上传）"; exit 0
}

foreach ($p in $payload) {
    & scp -i $KeyPath -q $p.Local "$SshTarget`:$RemoteDir/$($p.Name)"
    if ($LASTEXITCODE -ne 0) { Fail "上传失败: $($p.Name)" }
}
Ok ("已上传 {0} 个文件" -f $payload.Count)

# --- 更新清单：以服务器上的清单为准，只改这几个字段，别把别人的条目写丢
$localManifest = Join-Path $Tmp 'downloads.json'
& scp -i $KeyPath -q "$SshTarget`:$RemoteManifest" $localManifest
if ($LASTEXITCODE -ne 0) { Fail "取下载清单失败" }
$d = Get-Content $localManifest -Raw -Encoding utf8 | ConvertFrom-Json

# 跨版本 HEAD 查询：Windows PowerShell 5.1 没有 -SkipHttpErrorCheck，
# 而 Invoke-WebRequest 在 404 时会抛异常。这里直接用 HttpWebRequest，5.1/7 都能跑。
function Get-RemoteHead([string]$url) {
    $req = [System.Net.HttpWebRequest]::Create($url)
    $req.Method = 'HEAD'
    $req.Timeout = 30000
    $req.AllowAutoRedirect = $true
    try {
        $resp = $req.GetResponse()
        $code = [int]$resp.StatusCode
        $len  = [long]$resp.ContentLength
        $resp.Close()
        return @{ Code = $code; Len = $len }
    } catch [System.Net.WebException] {
        $r = $_.Exception.Response
        if ($r) { return @{ Code = [int]$r.StatusCode; Len = [long]$r.ContentLength } }
        return @{ Code = 0; Len = 0 }
    }
}

function MB([long]$n) { return ("{0:N1} MB" -f ($n / 1MB)) }
function Item($id) { $d.items | Where-Object { $_.id -eq $id } | Select-Object -First 1 }

if (-not $SkipWindows) {
    $it = Item 'win-console'
    if ($it) {
        $it.ver = "v$vWin"
        $it.url = "/exeApk/$($Up.Windows)"
        $it.size = MB (Get-Item $Art.Windows).Length
        $it.state = 'ready'
        Info ("win-console      -> v{0}  {1}" -f $vWin, $it.size)
    }
}
if (-not $SkipAndroid) {
    $it = Item 'android-agent'
    if ($it) {
        $it.ver = "v$vAgent"
        $it.url = "/exeApk/$($Up.Agent)"
        $it.size = MB (Get-Item $Art.Agent).Length
        $it.state = 'ready'
        Info ("android-agent    -> v{0}  {1}" -f $vAgent, $it.size)
    }
}
if (-not $SkipGomaton) {
    $it = Item 'gomaton-local'
    if ($it) {
        $it.ver = "v$vGomaton"
        foreach ($v in $it.variants) {
            if ($v.label -match 'arm64') { $v.url = "/exeApk/$($Up.GomA)"; $v.size = MB (Get-Item $Art.GomA).Length }
            elseif ($v.label -match 'x86|模拟器') { $v.url = "/exeApk/$($Up.GomX)"; $v.size = MB (Get-Item $Art.GomX).Length }
        }
        Info ("gomaton-local    -> v{0}  {1} / {2}" -f $vGomaton, $it.variants[0].size, $it.variants[1].size)
    }
}
$d.updatedAt = (Get-Date -Format 'yyyy-MM-dd')
$json = $d | ConvertTo-Json -Depth 12
[IO.File]::WriteAllText($localManifest, $json, (New-Object System.Text.UTF8Encoding($false)))

& scp -i $KeyPath -q $localManifest "$SshTarget`:$RemoteManifest"
if ($LASTEXITCODE -ne 0) { Fail "上传下载清单失败" }
& ssh -o BatchMode=yes -i $KeyPath $SshTarget "chmod 644 $RemoteManifest"
Ok "下载清单已更新"

# 仓库里那份也同步，避免"线上 v0.1.4、仓库 v0.1.1"
Copy-Item $localManifest (Join-Path $Root 'server\site\downloads.json') -Force
Ok "仓库清单已同步"

# ---------------------------------------------------------------- 校验
if (-not $NoVerify) {
    Step "校验（公网 HEAD）"
    $bad = 0
    foreach ($p in $payload) {
        $url = "$BaseUrl/exeApk/" + [uri]::EscapeDataString($p.Name)
        $localLen = (Get-Item $p.Local).Length
        try {
            $h = Get-RemoteHead $url
            if ($h.Code -eq 200 -and $h.Len -eq $localLen) {
                Ok ("{0}  HTTP 200  {1:N1} MB" -f $p.Name, ($h.Len / 1MB))
            } else {
                $bad++; Warn ("{0}  HTTP {1}  远端 {2} 字节 / 本地 {3} 字节" -f $p.Name, $h.Code, $h.Len, $localLen)
            }
        } catch { $bad++; Warn ("{0}  校验异常: {1}" -f $p.Name, $_.Exception.Message) }
    }
    if ($bad -gt 0) { Fail "$bad 个包校验没通过" }
    # 【必须显式 UTF-8】Windows PowerShell 5.1 的 Invoke-WebRequest 在没有 charset 时
    # 会按 Latin-1 解码，中文文件名（AutoAgent云控台-…）就变成乱码、匹配永远失败。
    $wc = New-Object System.Net.WebClient
    $wc.Encoding = [System.Text.Encoding]::UTF8
    $m = $wc.DownloadString("$BaseUrl/downloads.json")
    if ($m -notmatch [regex]::Escape($Up.Windows)) { Warn "线上清单里没看到 Windows 包名" } else { Ok "线上清单可读且包含新条目" }
}

# ---------------------------------------------------------------- 提交
if ($Commit) {
    Step "提交到 git"
    Push-Location $Root
    try {
        git add server/site/downloads.json AutoAgent/app/build.gradle locaAgent/app/build.gradle server/webapp/src-tauri/tauri.conf.json server/webapp/src-tauri/Cargo.toml | Out-Null
        git commit -m ("release: Windows v{0} / Android v{1} / Gomaton v{2}" -f $vWin, $vAgent, $vGomaton) | Out-Null
        git push origin v2 | Out-Null
        Ok "已提交并推送"
    } finally { Pop-Location }
}

Say ""
Ok "全部完成"
Info ("Windows v{0} · Android v{1} · Gomaton v{2}" -f $vWin, $vAgent, $vGomaton)
Info ("下载中心: " + $BaseUrl + "/#download")
