# AutoAgent 一键烧录
#
# 给没有任何开发环境的人用:整个文件夹拷过去,双击「一键烧录.bat」即可。
# adb 自带在 tools\,不依赖系统 PATH,也不需要装 Android SDK。
#
# 为什么逻辑写在 .ps1 而不是 .bat:
#   cmd 按当前代码页(简中默认 GBK)逐字节解析批处理文件,中文提示一旦编码对不上
#   就会被拆成乱码并当命令执行 —— 这个坑我们踩过。所以 .bat 只留一行纯 ASCII 的启动器,
#   中文交互全部交给 PowerShell(它按 BOM 正确识别 UTF-8,不受 cmd 代码页影响)。

# 参数都可以不给 —— 双击运行时会逐项问。给了就跳过对应提问,
# 方便批量部署/无人值守:  一键烧录.bat -Server 1.2.3.4:9091 -Name shop -Yes
param(
    [string]$Server,
    [string]$Token,
    [string]$Name,
    [string]$Serial,  # 只烧这一台(adb 序列号)。多台同插又要无人值守时必须给,否则脚本会停下来等人选
    [switch]$Yes      # 跳过"确认开始"和结尾的按键等待
)

$ErrorActionPreference = 'Continue'
$Root = Split-Path -Parent $MyInvocation.MyCommand.Definition
$ADB  = Join-Path $Root 'tools\adb.exe'
$APK  = Join-Path $Root 'AutoAgent.apk'
$CFG  = Join-Path $Root 'config.txt'
$PKG  = 'com.autoagent'

# ---------- 输出小工具 ----------
function Line   { Write-Host ('-' * 60) -ForegroundColor DarkGray }
function Title  ($t) { Write-Host ''; Write-Host "  $t" -ForegroundColor Cyan; Line }
function Step   ($n, $all, $t) { Write-Host ''; Write-Host "[$n/$all] $t" -ForegroundColor White -BackgroundColor DarkBlue }
function Ok     ($t) { Write-Host "  [OK]   $t" -ForegroundColor Green }
function Warn   ($t) { Write-Host "  [注意] $t" -ForegroundColor Yellow }
function Fail   ($t) { Write-Host "  [失败] $t" -ForegroundColor Red }
function Info   ($t) { Write-Host "  $t" -ForegroundColor Gray }

function Bye ($code) {
    # 停掉自己起的 adb 常驻进程:不停的话它会一直占着 USB 设备和本目录下的 adb.exe,
    # 用户想删除/移动这个文件夹时会提示"正在被占用"。
    if (Test-Path $ADB) { & $ADB kill-server 2>&1 | Out-Null }
    Write-Host ''
    Line
    if (-not $Yes) {   # 无人值守模式(-Yes)不卡在等按键
        Write-Host '  按回车键关闭窗口...' -ForegroundColor DarkGray
        [void](Read-Host)
    }
    exit $code
}

# adb 调用:统一收 stdout+stderr,返回单个字符串
function Adb {
    param([string]$Serial, [Parameter(ValueFromRemainingArguments = $true)][string[]]$Args)
    $a = @()
    if ($Serial) { $a += @('-s', $Serial) }
    $a += $Args
    $out = & $ADB @a 2>&1 | Out-String
    return $out.Trim()
}
function Sh { param([string]$Serial, [string]$Cmd) return (Adb $Serial 'shell' $Cmd) }

# ---------- 0. 自检 ----------
Clear-Host
Title 'AutoAgent 一键烧录工具'
Write-Host '  把手机连上电脑,按提示走完即可。全程不需要安装任何开发环境。' -ForegroundColor Gray

if (-not (Test-Path $ADB)) { Fail "缺少 tools\adb.exe,烧录包不完整,请重新获取整个文件夹"; Bye 1 }
if (-not (Test-Path $APK)) { Fail "缺少 AutoAgent.apk,烧录包不完整,请重新获取整个文件夹"; Bye 1 }

# 制作烧录包的人预设的默认值(config.txt),小白直接回车就行
$defServer = 'ws://127.0.0.1:9091/agent'
$defToken  = ''
if (Test-Path $CFG) {
    foreach ($l in (Get-Content $CFG -Encoding UTF8)) {
        $t = $l.Trim()
        if ($t -match '^\s*#' -or $t -notmatch '=') { continue }
        $k = $t.Split('=', 2)[0].Trim(); $v = $t.Split('=', 2)[1].Trim()
        if ($k -eq 'server') { $defServer = $v }
        if ($k -eq 'token')  { $defToken  = $v }
    }
}

$apkMB = [math]::Round((Get-Item $APK).Length / 1MB, 1)
Info "安装包: AutoAgent.apk ($apkMB MB)"
Info "默认服务端: $defServer"

# ---------- 1. 等设备 ----------
Step 1 6 '连接手机'
Write-Host @'
  请先在手机上做这两件事:
    1) 打开「设置 → 关于手机」,连点 7 次「版本号」,开启开发者选项
    2) 回到「设置 → 系统 → 开发者选项」,打开【USB 调试】
       (小米/红米还要额外打开【USB 安装】,否则装不上)
  然后用数据线把手机连到电脑。手机弹出「是否允许 USB 调试」时点【允许】。
'@ -ForegroundColor Gray

& $ADB start-server 2>&1 | Out-Null
$devs = @()
$spin = '|/-\'; $i = 0
Write-Host ''
while ($devs.Count -eq 0) {
    $raw = (Adb $null 'devices' '-l') -split "`n" | Select-Object -Skip 1
    $unauth = @()
    $devs = @()
    foreach ($l in $raw) {
        $t = $l.Trim(); if (-not $t) { continue }
        $sn = ($t -split '\s+')[0]
        if ($t -match '\bunauthorized\b') { $unauth += $sn }
        elseif ($t -match '\bdevice\b')   { $devs += $sn }
    }
    if ($devs.Count -gt 0) { break }
    $msg = if ($unauth.Count -gt 0) { "检测到手机但未授权 —— 请在手机屏幕上点【允许 USB 调试】" } else { "等待手机连接中" }
    Write-Host "`r  $($spin[$i % 4]) $msg ...   " -NoNewline -ForegroundColor Yellow
    $i++
    Start-Sleep -Milliseconds 700
}
Write-Host "`r" -NoNewline
Ok "已连接 $($devs.Count) 台设备"

# 多设备:让用户选一台或全烧
$targets = @()
if ($Serial) {
    # 命令行点名了某一台
    if ($devs -notcontains $Serial) {
        Fail "指定的设备 $Serial 不在已连接列表里(当前: $($devs -join ', '))"; Bye 1
    }
    $targets = @($Serial)
    $m = Sh $Serial 'getprop ro.product.model'
    Info "指定设备: $m ($Serial)"
} elseif ($Yes -and $devs.Count -gt 1) {
    # 无人值守 + 多台:默认全烧(不能停下来等人选,否则脚本会卡死)
    $targets = $devs
    Warn "无人值守模式下检测到 $($devs.Count) 台,将全部烧录。只想烧其中一台请加 -Serial <序列号>"
} elseif ($devs.Count -eq 1) {
    $targets = @($devs[0])
    $m = Sh $devs[0] 'getprop ro.product.model'
    Info "设备: $m ($($devs[0]))"
} else {
    Write-Host ''
    for ($k = 0; $k -lt $devs.Count; $k++) {
        $m = Sh $devs[$k] 'getprop ro.product.model'
        Write-Host ("    [{0}] {1}  ({2})" -f ($k + 1), $m, $devs[$k]) -ForegroundColor White
    }
    Write-Host '    [A] 全部烧录' -ForegroundColor White
    $sel = Read-Host "`n  选择要烧录的设备(输入序号或 A,回车默认 A)"
    if ([string]::IsNullOrWhiteSpace($sel) -or $sel -match '^[Aa]$') { $targets = $devs }
    else {
        $n = 0
        if ([int]::TryParse($sel, [ref]$n) -and $n -ge 1 -and $n -le $devs.Count) { $targets = @($devs[$n - 1]) }
        else { Fail '输入无效'; Bye 1 }
    }
}

# ---------- 2. 参数 ----------
Step 2 6 '填写连接参数'
Info '直接回车 = 用默认值'
if ($Server) { $server = $Server; Info "  服务端地址(命令行已指定): $server" }
else { $server = Read-Host "  服务端地址 [默认 $defServer]" }
if ([string]::IsNullOrWhiteSpace($server)) { $server = $defServer }
# 容错:用户可能只填 IP 或 IP:端口,自动补成完整 ws 端点
if ($server -notmatch '^wss?://') { $server = 'ws://' + $server }
if ($server -notmatch '/agent\s*$') { $server = $server.TrimEnd('/') + '/agent' }
if ($server -notmatch '^wss?://[^/]+:\d+/') { $server = $server -replace '^(wss?://[^/:]+)(/.*)$', '$1:9091$2' }

if ($PSBoundParameters.ContainsKey('Token')) { $token = $Token }
else {
    $tokPrompt = if ($defToken) { '(回车用预设值)' } else { '(没有就直接回车)' }
    $token = Read-Host "  鉴权 token $tokPrompt"
}
if ([string]::IsNullOrWhiteSpace($token)) { $token = $defToken }

# 设备名:控制台里就靠它认人。不问的话只能拿序列号当名字,
# 烧了十台之后在控制台上全是一串序列号,根本分不清哪台是哪台。
if ($PSBoundParameters.ContainsKey('Name')) {
    $devName = $Name
} elseif ($targets.Count -eq 1) {
    $defName = (Sh $targets[0] 'getprop ro.product.model') -replace '[^A-Za-z0-9_-]', ''
    if (-not $defName) { $defName = 'phone' }
    $devName = Read-Host "  给这台设备起个名字,用英文或数字如 phone1 [默认 $defName]"
    if ([string]::IsNullOrWhiteSpace($devName)) { $devName = $defName }
} else {
    $devName = Read-Host "  设备名前缀,用英文或数字(会自动加 -1 -2 … 区分;回车则各自用手机型号)"
}
# 设备 ID 会一路传到 agent 命令行和服务端,中文在部分 ROM 上会变成乱码,这里挡掉
if ($devName -match '[^\x00-\x7F]') {
    Warn '设备名含中文,已自动去掉 —— 请改用英文或数字(例如 phone1、xiaomi-a)'
    $devName = $devName -replace '[^A-Za-z0-9_-]', ''
}

Write-Host ''
Ok "服务端: $server"
Ok ("token : " + $(if ($token) { '已设置' } else { '空(服务端未开鉴权时用这个)' }))
Ok ("设备名: " + $(if ($devName) { $devName } else { '各自用手机型号' }))

if (-not $Yes) {
    $go = Read-Host "`n  确认开始烧录?(Y/n)"
    if ($go -match '^[Nn]') { Warn '已取消'; Bye 0 }
}

# ---------- 逐台烧录 ----------
$okCount = 0; $failCount = 0
$idx = 0
foreach ($sn in $targets) {
    $idx++
    $model = Sh $sn 'getprop ro.product.model'
    $abi   = Sh $sn 'getprop ro.product.cpu.abi'
    $rel   = Sh $sn 'getprop ro.build.version.release'
    $sdk   = Sh $sn 'getprop ro.build.version.sdk'
    Write-Host ''; Line
    Write-Host "  >>> $model   Android $rel (SDK $sdk)   $abi   $sn" -ForegroundColor Cyan
    Line

    # root 探测(有 root 能把权限开得更全,没有也能跑)
    $rootOut = Sh $sn 'su -c id 2>/dev/null'
    $hasRoot = $rootOut -match 'uid=0'
    if ($hasRoot) { Ok 'root: 有(权限可开全)' } else { Info 'root: 无(走 adb 授权,够用)' }

    # ---------- 3. 安装 ----------
    Step 3 6 "安装 App 到 $model"
    Info "包比较大($apkMB MB),这一步通常要 30 秒 ~ 2 分钟,请勿拔线..."
    $inst = Adb $sn 'install' '-r' '-t' $APK
    if ($inst -match 'Success') {
        Ok '安装成功'
    } else {
        Warn "直装失败: $(($inst -split "`n" | Select-Object -Last 1))"
        $done = $false
        # 小米/部分 ROM 会拦 adb 安装,有 root 就绕过去
        if ($hasRoot) {
            Info '检测到 root,改用 root 方式安装...'
            $tmp = "/data/local/tmp/AutoAgent.apk"
            Adb $sn 'push' $APK $tmp | Out-Null
            $r2 = Sh $sn "su -c 'pm install -r -t $tmp'"
            Sh $sn "rm -f $tmp" | Out-Null
            if ($r2 -match 'Success') { Ok 'root 方式安装成功'; $done = $true }
        }
        if (-not $done) {
            if ($inst -match 'USER_RESTRICTED') {
                Fail '被系统拦截:请到「开发者选项」里打开【USB 安装】(小米/红米必须开)'
            } elseif ($inst -match 'UPDATE_INCOMPATIBLE|SIGNATURE') {
                Fail '手机上已装过签名不同的同名 App —— 请先卸载旧的 AutoAgent 再烧'
            } elseif ($inst -match 'INSUFFICIENT_STORAGE') {
                Fail '手机存储空间不足'
            } else {
                Fail '安装失败,详见上面提示'
            }
            $failCount++
            continue
        }
    }

    # ---------- 4. 授权 ----------
    Step 4 6 '开启所需权限'
    # 每条命令在不同 ROM/安卓版本上未必都存在,失败不中断 —— 能开多少开多少。
    $grants = @(
        @{ c = "appops set $PKG SYSTEM_ALERT_WINDOW allow";               d = '悬浮窗(手机上看日志)' },
        @{ c = "pm grant $PKG android.permission.WRITE_SECURE_SETTINGS";  d = '写系统设置(息屏保活用)' },
        @{ c = "pm grant $PKG android.permission.POST_NOTIFICATIONS";     d = '通知栏(前台服务必需)' },
        @{ c = "appops set $PKG RUN_IN_BACKGROUND allow";                 d = '后台运行' },
        @{ c = "appops set $PKG RUN_ANY_IN_BACKGROUND allow";             d = '后台运行(厂商版)' },
        @{ c = "dumpsys deviceidle whitelist +$PKG";                      d = '电池优化白名单' },
        @{ c = "cmd deviceidle whitelist +$PKG";                          d = '电池优化白名单(新版)' },
        @{ c = "am set-standby-bucket $PKG active";                       d = '保持活跃' }
    )
    $gok = 0
    foreach ($g in $grants) {
        $r = if ($hasRoot) { Sh $sn "su -c '$($g.c)'" } else { Sh $sn $g.c }
        # 这些命令成功时基本没输出;报错才有内容
        if ($r -match 'Error|Exception|Unknown|not found|Failure|denied') { Info "  - 跳过: $($g.d)" }
        else { $gok++ }
    }
    Ok "已开启 $gok/$($grants.Count) 项权限"
    if (-not $hasRoot) { Info '无 root 时个别权限开不了属正常,不影响基本使用' }

    # ---------- 5. 写配置并启动 ----------
    Step 5 6 '写入配置并启动'
    # 设备 ID:单台用用户起的名;多台用「前缀-序号」;没填就退回型号,再不行才用序列号
    if ($targets.Count -eq 1 -and $devName) { $devId = $devName }
    elseif ($devName)                       { $devId = "$devName-$idx" }
    else                                    { $devId = $model }
    $devId = $devId -replace '[^A-Za-z0-9_-]', ''
    if (-not $devId) { $devId = ($sn -replace '[^A-Za-z0-9_-]', '') }
    if (-not $devId) { $devId = "dev$idx" }
    Info "设备名: $devId"
    $amArgs = "am start -n $PKG/.MainActivity --es server `"$server`" --es deviceId `"$devId`" --ez autoStart true --ez keepAlive true --ez start true"
    if ($token) { $amArgs += " --es token `"$token`"" }
    $st = Sh $sn $amArgs
    if ($st -match 'Error|Exception') { Warn "启动命令有报错: $st" } else { Ok '已下发配置并启动' }

    # ---------- 6. 验证 ----------
    Step 6 6 '验证是否跑起来'
    Info '等待 App 释放并拉起 agent(约 15 秒)...'
    $alive = $false
    for ($t = 0; $t -lt 15; $t++) {
        Start-Sleep -Seconds 1
        $ps = Sh $sn 'ps -A 2>/dev/null | grep agent.bin'
        if ($ps -match 'agent.bin') { $alive = $true; break }
        Write-Host "`r  等待中 $($t + 1)/15 s   " -NoNewline -ForegroundColor DarkGray
    }
    Write-Host "`r" -NoNewline
    if ($alive) {
        Ok 'agent 已在运行 —— 这台设备烧录完成'
        $okCount++
    } else {
        Warn 'agent 暂未检测到。多数情况是手机弹了权限框在等你点。'
        Info '请拿起手机,看 AutoAgent 界面是否有弹窗需要确认(尤其是「显示在其他应用上层」)。'
        Info '确认后 App 会自己拉起,也可以在 App 里点一下【启动】。'
        $okCount++
    }
}

# ---------- 汇总 ----------
Write-Host ''
Line
if ($failCount -eq 0) {
    Write-Host "  全部完成:$okCount 台已烧录" -ForegroundColor Green
} else {
    Write-Host "  完成 $okCount 台,失败 $failCount 台" -ForegroundColor Yellow
}
Line
Write-Host @"

  接下来:
    · 手机上会出现「AutoAgent」这个 App,它会自己在后台连服务端
    · 在电脑浏览器打开控制台,就能看到这台设备上线
    · 手机重启后 App 会自动恢复运行,不用再烧一次

  如果控制台里看不到设备:
    1) 确认手机和服务端网络能通(同一个 WiFi,或服务端是公网地址)
    2) 打开手机上的 AutoAgent,看界面里的地址对不对,点【启动】
    3) 部分手机需要在「设置 → 应用管理 → AutoAgent」里
       手动允许【自启动】和【后台弹出界面】
"@ -ForegroundColor Gray
Bye 0
