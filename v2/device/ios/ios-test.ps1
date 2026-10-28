#requires -Version 5.1
<#
  iOS 17/18 一键测试:环境检查 → 设备 → 开发者模式 → 找 WDA → 起隧道 → 激活 → 转发 → 验证 :8100
  双击 ios-test.bat 即可;也可直接:  .\ios-test.ps1 -Bundle com.你.WebDriverAgentRunner.xctrunner
  前置:①USB 连上并信任电脑 ②已用【爱思助手】签名安装 WDA 的 ipa 并信任证书
#>
[CmdletBinding()]
param(
    [string]$Bundle = '',      # WDA bundleId;留空=自动从设备探测
    [string]$Udid = '',        # 多设备时指定
    [int]$Port = 8100,
    [switch]$SkipTunnel,       # 隧道已在别处跑着就跳过
    [switch]$NoDetach          # 不加 -detach(默认加,便于验"脱机")
)
# 【必须是 Continue,不能 Stop】go-ios 会往 stderr 写 WARN(如"隧道没起,ios17+ 需要 tunnel start")——
# 那是正常提示。但 $ErrorActionPreference='Stop' 下,原生命令的 stderr 会被 PowerShell 当成
# 终止性错误(NativeCommandError)直接掐掉脚本。我们靠下面每步的显式检查来把关,不靠它。
$ErrorActionPreference = 'Continue'
# 【不要动 [Console]::OutputEncoding】控制台若在 936(GBK) 代码页,强推 UTF-8 字节反而乱码。
# 本文件存成 UTF-8 带 BOM,PowerShell 按控制台默认编码输出,936/65001 下中文都正常。

# RunOut 跑外部命令并把 stdout+stderr 合成纯文本返回,绝不因 stderr 抛错。
function RunOut([string]$exe, [string[]]$argv) {
    try { return (& $exe @argv 2>&1 | ForEach-Object { "$_" } | Out-String) }
    catch { return "$_" }
}
# MuxUp:usbmuxd(Apple Mobile Device Service)是否在监听 27015。
function MuxUp { [bool](Get-NetTCPConnection -LocalPort 27015 -State Listen -ErrorAction SilentlyContinue) }
# AmdsSvc:找 Apple Mobile Device 服务(可能装了但没启动)。Get-Service 枚举时个别服务会 PermissionDenied,吞掉即可。
function AmdsSvc {
    try { return (Get-Service -ErrorAction SilentlyContinue | Where-Object { $_.DisplayName -like '*Apple Mobile Device*' } | Select-Object -First 1) }
    catch { return $null }
}
# Elevate:用管理员跑一段 PowerShell 并等它结束(装服务/起服务都要管理员)。
function Elevate([string]$cmd) {
    Start-Process powershell -Verb RunAs -ArgumentList '-NoProfile', '-Command', $cmd -Wait
}
# WaitFor:轮询等条件成立。在同一行实时刷新“已等 Ns / 上限 Ns / 当前状态”,
# 让人一眼看出是在动还是卡死了(光打点看不出死活)。$status 可选,返回一段状态文字。
function WaitFor([scriptblock]$test, [int]$timeoutSec, [string]$label, [scriptblock]$status = $null) {
    $t0 = Get-Date
    while ($true) {
        if (& $test) { Write-Host ("`r  {0} … 就绪 ✔{1}" -f $label, (' ' * 50)); return $true }
        $sec = [int]((Get-Date) - $t0).TotalSeconds
        if ($sec -ge $timeoutSec) { Write-Host ("`r  {0} … 超时({1}s){2}" -f $label, $timeoutSec, (' ' * 50)); return $false }
        $ex = if ($status) { ' | ' + (& $status) } else { '' }
        Write-Host ("`r  {0} … 已等 {1}s / 上限 {2}s{3}{4}" -f $label, $sec, $timeoutSec, $ex, (' ' * 20)) -NoNewline
        Start-Sleep -Seconds 2
    }
}

function Step($n, $m) { Write-Host "`n[$n] $m" -ForegroundColor Cyan }
function Ok($m)   { Write-Host "  ✔ $m" -ForegroundColor Green }
function Warn($m) { Write-Host "  ! $m" -ForegroundColor Yellow }
function Die($m)  { Write-Host "  ✘ $m" -ForegroundColor Red; Write-Host ''; Read-Host '按回车退出' | Out-Null; exit 1 }

$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Write-Host '===== iOS 17/18 投屏链路一键测试 =====' -ForegroundColor White

# ── 1. Go ──────────────────────────────────────────────
Step 1 '检查 Go'
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    foreach ($g in @("C:\Program Files\Go\bin", "$env:LOCALAPPDATA\Programs\Go\bin", 'C:\Go\bin')) {
        if (Test-Path (Join-Path $g 'go.exe')) { $env:Path = "$g;$env:Path"; break }
    }
}
if (-not (Get-Command go -ErrorAction SilentlyContinue)) { Die '未找到 Go。装:https://go.dev/dl/' }
# go-ios v1.3.2 要 Go>=1.26,靠自动下工具链;GOSUMDB=off 会挡下载,这里指到国内镜像。
$env:GOTOOLCHAIN = 'auto'
$env:GOSUMDB = 'sum.golang.google.cn'
Ok ((RunOut 'go' @('version')).Trim())

# ── 2. go-ios ──────────────────────────────────────────
Step 2 '检查 go-ios(隧道/设备操作都靠它)'
$goios = $null
foreach ($n in @('ios', 'go-ios')) { $c = Get-Command $n -ErrorAction SilentlyContinue; if ($c) { $goios = $c.Source; break } }
if (-not $goios) {
    foreach ($p in @("$env:USERPROFILE\go\bin\go-ios.exe", "$env:USERPROFILE\go\bin\ios.exe")) { if (Test-Path $p) { $goios = $p; break } }
}
if (-not $goios) {
    Warn '没找到 go-ios,现在自动安装(首次要几分钟,会连带下 Go1.26 工具链)…'
    Write-Host (RunOut 'go' @('install', 'github.com/danielpaulus/go-ios@v1.3.2'))
    $p = "$env:USERPROFILE\go\bin\go-ios.exe"
    if (Test-Path $p) { $goios = $p } else { Die '自动安装失败。手动跑:go install github.com/danielpaulus/go-ios@v1.3.2' }
}
$env:Path = (Split-Path $goios) + ';' + $env:Path
Ok "go-ios = $goios"

# ── 3. 设备 ────────────────────────────────────────────
Step 3 '查设备'
# 【前置:usbmuxd 必须在跑】go-ios 在 Windows 上靠 Apple Mobile Device Service(usbmuxd,
# 监听 127.0.0.1:27015)跟 iPhone 通信。爱思助手用自己那套驱动,【不提供】这个服务 ——
# 只装爱思会报 "dial tcp 127.0.0.1:27015: 目标计算机积极拒绝"。
if (-not (MuxUp)) {
    Warn 'usbmuxd(127.0.0.1:27015) 没在跑 —— go-ios 靠它跟 iPhone 通信,现在自动处理。'
    $svc = AmdsSvc
    if ($svc) {
        Warn "已装但没启动:$($svc.DisplayName) —— 自动启动(会弹一次 UAC)…"
        Elevate ("Set-Service -Name '" + $svc.Name + "' -StartupType Automatic -EA SilentlyContinue; Start-Service -Name '" + $svc.Name + "' -EA SilentlyContinue")
    } else {
        Warn '没装 Apple Mobile Device Support(爱思助手【不提供】这个服务)。'
        # 装完服务后设为自动并拉起 —— 下面几条安装路径共用这段。
        $svcStart = "Start-Sleep 3; `$s = Get-Service | Where-Object { `$_.DisplayName -like '*Apple Mobile Device*' } | Select-Object -First 1; " +
                    "if (`$s) { Set-Service -Name `$s.Name -StartupType Automatic -EA SilentlyContinue; Start-Service -Name `$s.Name -EA SilentlyContinue; " +
                    "Write-Host ('服务: ' + `$s.DisplayName + ' -> ' + (Get-Service -Name `$s.Name).Status) -ForegroundColor Green } " +
                    "else { Write-Host '装完仍没找到 Apple Mobile Device 服务' -ForegroundColor Yellow }; " +
                    "Write-Host '本窗口 8 秒后关闭…'; Start-Sleep 8"

        # ① 【最优先:项目自带的驱动包】agent-ios/deps/AppleMobileDeviceSupport64.msi(38MB)。
        # 换机器/给别人用都开箱即用 —— 不用下载、不用解包、不需要 7-Zip。
        $bundled = @((Join-Path $root 'deps\AppleMobileDeviceSupport64.msi'), (Join-Path $root 'AppleMobileDeviceSupport64.msi')) |
                   Where-Object { Test-Path $_ } | Select-Object -First 1
        if ($bundled) {
            Ok "用项目自带驱动包:$bundled"
            Warn '静默安装(会弹一次 UAC)…'
            Elevate ("Write-Host '正在安装 Apple Mobile Device Support(项目自带,38MB)…' -ForegroundColor Cyan; " +
                     "Start-Process msiexec -ArgumentList '/i','`"$bundled`"','/qn','/norestart' -Wait; " + $svcStart)
            [void](WaitFor { MuxUp } 180 'usbmuxd(27015)' { $s = AmdsSvc; if ($s) { "服务=$($s.Status)" } else { '服务=未安装' } })
            if (MuxUp) { Ok 'usbmuxd 已就绪(项目自带包)' }
        }

        # ② 退而求其次:目录下有 iTunes64Setup.exe 就解出那一个 MSI 装。
        $localExe = Join-Path $root 'iTunes64Setup.exe'
        if (-not (MuxUp) -and (Test-Path $localExe)) {
            Warn "发现本地安装包(免下载):$localExe"
            # 【只装驱动那一个 MSI】iTunes64Setup.exe 里 AppleMobileDeviceSupport64.msi 才 38MB,
            # iTunes64.msi 那 167MB 我们根本不需要。用 7-Zip 把 exe 当压缩包解开,只装前者。
            $z = $null
            $g = Get-Command 7z -ErrorAction SilentlyContinue
            if ($g) { $z = $g.Source } else { foreach ($c in @('C:\Program Files\7-Zip\7z.exe', 'C:\Program Files (x86)\7-Zip\7z.exe')) { if (Test-Path $c) { $z = $c; break } } }
            $msiPath = $null
            if ($z) {
                $outDir = Join-Path $env:TEMP ('itn_' + (Get-Random))
                New-Item -ItemType Directory -Path $outDir -Force | Out-Null
                Warn '用 7-Zip 解出 AppleMobileDeviceSupport64.msi(只要这一个,约 38MB)…'
                [void](RunOut $z @('x', $localExe, ('-o' + $outDir), '-y'))
                $m = Get-ChildItem $outDir -Recurse -Filter 'AppleMobileDeviceSupport64.msi' -ErrorAction SilentlyContinue | Select-Object -First 1
                if ($m) {
                    $msiPath = $m.FullName
                    Ok ("解出 {0} ({1:N1} MB)" -f $m.Name, ($m.Length / 1MB))
                    # 顺手存进 deps/,下次(或别人拿到仓库)直接用,不必再解包。
                    try {
                        $dd = Join-Path $root 'deps'
                        New-Item -ItemType Directory -Path $dd -Force | Out-Null
                        Copy-Item $msiPath (Join-Path $dd 'AppleMobileDeviceSupport64.msi') -Force
                        Ok '已存入 deps/,以后免解包'
                    } catch {}
                }
            } else { Warn '没装 7-Zip,只能退回整包安装(198MB,慢一些)' }
            if ($msiPath) {
                Warn '静默安装驱动(会弹一次 UAC)…'
                Elevate ("Write-Host '正在安装 Apple Mobile Device Support(38MB)…' -ForegroundColor Cyan; " +
                         "Start-Process msiexec -ArgumentList '/i','`"$msiPath`"','/qn','/norestart' -Wait; " + $svcStart)
            } else {
                Warn '整包静默安装 iTunes(会弹一次 UAC,几分钟)…'
                Elevate ("Write-Host '正在静默安装 iTunes…' -ForegroundColor Cyan; " +
                         "Start-Process -FilePath '$localExe' -ArgumentList '/quiet','/norestart' -Wait; " + $svcStart)
            }
            [void](WaitFor { MuxUp } 180 'usbmuxd(27015)' { $s = AmdsSvc; if ($s) { "服务=$($s.Status)" } else { '服务=未安装' } })
            if (MuxUp) { Ok 'usbmuxd 已就绪(本地包安装)' }
        }
        if (-not (MuxUp) -and -not (Get-Command winget -ErrorAction SilentlyContinue)) {
            Die '本机没有 winget,自动装不了。把 iTunes64Setup.exe 放到 agent-ios 目录下再重跑,或手动装 iTunes。'
        }
        Warn '自动安装 iTunes(内含该服务)—— 会弹一次 UAC,包约 200MB。'
        Warn '【进度在新弹出的那个管理员窗口里看】,本窗口会一直等它装完,别关任何一个。'
        # 【必须 --source winget】本机 msstore 源常因证书报错(0x8a15005e)挂掉,导致包名有歧义、
        # winget 拒绝安装并要求指定源。Apple.iTunes 就在 winget 源里,直接钉死它,绕开 msstore。
        $c = "Write-Host '正在安装 Apple iTunes(含 Apple Mobile Device Service),请勿关闭本窗口…' -ForegroundColor Cyan; " +
             "winget install --id Apple.iTunes -e --source winget --silent --accept-package-agreements --accept-source-agreements; " +
             "Write-Host ('winget 退出码=' + `$LASTEXITCODE); " +
             "Start-Sleep 3; " +
             "`$s = Get-Service | Where-Object { `$_.DisplayName -like '*Apple Mobile Device*' } | Select-Object -First 1; " +
             "if (`$s) { Set-Service -Name `$s.Name -StartupType Automatic -EA SilentlyContinue; Start-Service -Name `$s.Name -EA SilentlyContinue; " +
             "Write-Host ('服务: ' + `$s.DisplayName + ' -> ' + (Get-Service -Name `$s.Name).Status) -ForegroundColor Green } " +
             "else { Write-Host '装完仍没找到 Apple Mobile Device 服务(看上面 winget 的报错)' -ForegroundColor Yellow }; " +
             "Write-Host '本窗口 8 秒后关闭,有报错请先看清楚…'; Start-Sleep 8"
        Elevate $c
    }
    # 实时显示等待进度 + 服务状态(未安装/Stopped/StartPending/Running),不再只打点。
    [void](WaitFor { MuxUp } 120 'usbmuxd(27015)' { $s = AmdsSvc; if ($s) { "服务=$($s.Status)" } else { '服务=未安装' } })
}
if (-not (MuxUp)) {
    Warn '装完/启动后仍没监听 27015。可能要【重新插拔手机并点信任】,或重启一次电脑。'
    Warn '也可手动确认:services.msc → Apple Mobile Device Service → 启动(启动类型设自动)。'
    Die '缺 usbmuxd,无法继续。'
}
Ok 'usbmuxd(127.0.0.1:27015) 在跑'

$list = RunOut $goios @('list')
Write-Host ('  ' + $list.Trim())
if (-not $Udid) {
    # go-ios 会把 WARN(隧道没起之类)混进输出,只挑含 deviceList 的那一行解析。
    $jl = ($list -split "`r?`n" | Where-Object { $_ -match '"deviceList"' } | Select-Object -First 1)
    if ($jl) { try { $j = $jl | ConvertFrom-Json; if ($j.deviceList.Count -gt 0) { $Udid = [string]$j.deviceList[0] } } catch {} }
    # 兜底:直接从文本里抓 UDID(40 位十六进制 或 新款 8位-16位 格式)
    if (-not $Udid) {
        $m = [regex]::Match($list, '\b[0-9a-fA-F]{40}\b|\b[0-9]{8}-[0-9A-Fa-f]{16}\b')
        if ($m.Success) { $Udid = $m.Value }
    }
}
if (-not $Udid) { Die '没检测到设备。USB 连好 + 手机点“信任此电脑”,再重跑。' }
Ok "UDID = $Udid"
$U = @('--udid', $Udid)

# ── 4. 开发者模式(iOS16+ 必开,默认在设置里是隐藏的)────
Step 4 '开发者模式'
$dm = RunOut $goios (@('devmode', 'get') + $U)
Write-Host ('  ' + $dm.Trim())
if ($dm -match '(?i)true|enabled') {
    Ok '已启用'
} else {
    Warn '未启用,现在尝试打开(reveal=让设置里的入口显形 / enable=打开)…'
    Write-Host ('  ' + (RunOut $goios (@('devmode', 'reveal') + $U)).Trim())
    Write-Host ('  ' + (RunOut $goios (@('devmode', 'enable') + $U)).Trim())
    Write-Host ''
    Warn '手机多半要【重启】。重启后:解锁 → 弹窗点“打开” → 输锁屏密码。'
    Warn '(没弹窗就去 设置→隐私与安全性→最下面 开发者模式)'
    Warn '搞定后【重新双击本脚本】继续。'
    Read-Host '按回车退出' | Out-Null; exit 0
}

# ── 5. WDA bundleId ────────────────────────────────────
Step 5 '找设备上的 WDA'
if (-not $Bundle) {
    $apps = RunOut $goios (@('apps', '--list') + $U)
    $m = [regex]::Matches($apps, '[A-Za-z0-9_\.\-]*WebDriverAgent[A-Za-z0-9_\.\-]*')
    if ($m.Count -gt 0) { $Bundle = $m[0].Value }
}
if (-not $Bundle) { Die '设备上没找到 WebDriverAgent。先用【爱思助手】签名安装 WDA 的 ipa + 信任证书,再重跑。' }
Ok "bundleId = $Bundle"

# ── 6. RemoteXPC 隧道(iOS17+ 必需,要管理员)────────────
Step 6 'RemoteXPC 隧道(iOS17+ 必需)'
if ($SkipTunnel) {
    Warn '按参数跳过'
} else {
    $tl = RunOut $goios @('tunnel', 'ls')
    if ($tl -match [regex]::Escape($Udid)) {
        Ok '隧道已在跑'
    } else {
        Warn '启动隧道 —— 会弹 UAC 提权,新开的那个窗口【不要关】'
        Start-Process -FilePath $goios -ArgumentList 'tunnel', 'start' -Verb RunAs
        Warn '隧道在新弹出的管理员窗口里跑,【那个窗口别关】。'
        $tunOk = WaitFor { (RunOut $goios @('tunnel', 'ls')) -match ([regex]::Escape($Udid) + '|RsdPort') } 60 '隧道'
        if ($tunOk) { Ok '隧道就绪' } else { Die "隧道没起来。手动用【管理员】开个窗口跑:  $goios tunnel start" }
    }
}

# ── 7. 激活 WDA(新窗口常驻)─────────────────────────────
Step 7 '激活 WDA(新窗口,保持运行)'
$act = Join-Path $root 'activator'
if (-not (Test-Path $act)) { Die "找不到 $act" }
$dt = if ($NoDetach) { '' } else { '-detach' }
$inner = "`$env:GOTOOLCHAIN='auto'; `$env:GOSUMDB='sum.golang.google.cn'; Set-Location '$act'; go run . $dt -udid $Udid -bundleid $Bundle -port $Port"
Start-Process powershell -ArgumentList '-NoExit', '-Command', $inner
Ok '已在新窗口启动 activator(手机上应出现 “Automation Running”)'

# ── 8. 端口转发 ────────────────────────────────────────
Step 8 "端口转发 $Port → 设备 8100"
Start-Process -FilePath $goios -ArgumentList 'forward', "$Port", '8100', '--udid', $Udid
Ok '已在新窗口启动 forward'

# ── 9. 验证 ────────────────────────────────────────────
Step 9 "等 WDA 就绪(轮询 http://127.0.0.1:$Port/status,最多 90 秒)"
$ready = WaitFor {
    try { (Invoke-WebRequest "http://127.0.0.1:$Port/status" -TimeoutSec 3 -UseBasicParsing).StatusCode -eq 200 } catch { $false }
} 90 "WDA /status"
if ($ready) {
    Ok "WDA 已就绪!  http://127.0.0.1:$Port/status 回 JSON = 链路打通 ✅"
    Write-Host ''
    Write-Host '下一步 —— 测真实控制(会截一张 demo.png):' -ForegroundColor Cyan
    Write-Host "  cd $root"
    Write-Host "  `$env:GOTOOLCHAIN='local'; go run ./cmd/wdaflow -wda http://127.0.0.1:$Port"
    Write-Host ''
    Write-Host '验“脱机”:去 activator 窗口按 Ctrl-C 掐掉,再刷一次 /status —— 还通就是脱离成功。' -ForegroundColor Cyan
} else {
    Warn '没等到 /status。去看 activator 那个窗口的报错(多半是 bundleId/签名/开发者模式)。'
}
Read-Host '按回车退出' | Out-Null
