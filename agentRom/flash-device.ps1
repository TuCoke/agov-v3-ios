<#
  给新设备烧录 Gomaton 模块（一次装好：模块 + 配置 + 开机自启 + 校验）。

  这是把 2026-11-07 给 MI 5X 手工做的那一遍固化成脚本，避免以后每台设备都靠手敲：

    1) 选设备（USB 连着的；多台时用 -Serial 指定）
    2) 检查它是什么 root（Magisk / KernelSU）—— 两者模块格式一样，安装命令不同
    3) 缺模块包就先调 pack-module.ps1 打一个（含最新内核）
    4) 推包 + 安装模块
    5) 写配置 /data/adb/gomaton/{server.txt,token.txt}
    6) 可选：清掉旧的写栅栏（设备改过名/重装过模块时必做，否则写命令会被判"栅栏已过期"）
    7) 重启 → 等开机 → 自动重连 adb（Android 8.x 重启后常卡 offline，脚本会自己 kill-server）
    8) 校验：agent 进程、内核版本、模块目录

  用法：
    powershell -NoProfile -ExecutionPolicy Bypass -File agentRom\flash-device.ps1
    powershell ... flash-device.ps1 -Serial 286a593b9805
    powershell ... flash-device.ps1 -Token <32位token> -Server wss://frpc.api-y.cn/agent
    powershell ... flash-device.ps1 -ResetFence -NoReboot      # 只装不改启动
    powershell ... flash-device.ps1 -SkipBuild                 # 用现成的 zip，不重新打包
#>
[CmdletBinding()]
param(
    # 设备序列号；不传则要求当前只连了一台
    [string]$Serial = '',
    # agent token；不传则沿用手机里已有的 /data/adb/gomaton/token.txt（新机必须给）
    [string]$Token = '',
    # 服务端地址
    [string]$Server = 'wss://frpc.api-y.cn/agent',
    # 模块包路径；不传则用 agentRom\dist\gomaton-agent.zip
    [string]$Zip = '',
    # 装完不重启
    [switch]$NoReboot,
    # 清掉旧写栅栏（改了设备名、换过模块、或出现"写入栅栏已失效"时报这个）
    [switch]$ResetFence,
    # 不重新打包，直接用现成 zip
    [switch]$SkipBuild,
    # 只体检，不安装
    [switch]$Check
)

$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot -Parent          # E:\Code\autogov1

function Step($text) { Write-Host ""; Write-Host "==> $text" -ForegroundColor Cyan }
function Ok($text)   { Write-Host "    [OK] $text" -ForegroundColor Green }
function Warn($text) { Write-Host "    [!]  $text" -ForegroundColor Yellow }
function Die($text)  { Write-Host "    [X]  $text" -ForegroundColor Red; exit 1 }

# ---------------------------------------------------------------- adb
$adb = Join-Path $root 'v2\tools\adb\adb.exe'
if (-not (Test-Path $adb)) {
    $cmd = Get-Command adb.exe -ErrorAction SilentlyContinue
    if ($cmd) { $adb = $cmd.Source } else { Die "找不到 adb.exe（既没有 v2\tools\adb\adb.exe，也不在 PATH 里）" }
}

function Adb {
    param([Parameter(ValueFromRemainingArguments = $true)]$Args)
    & $adb -s $script:dev @Args 2>&1
}
function AdbRaw {
    param([Parameter(ValueFromRemainingArguments = $true)]$Args)
    & $adb @Args 2>&1
}
function Sh($line) {
    # 以 root 执行一行 shell；返回字符串
    (& $adb -s $script:dev shell "su -c '$line'" 2>&1 | Out-String).Trim()
}

Step "查找设备"
$list = (AdbRaw devices) | Where-Object { $_ -match '\tdevice$' }
if ($Serial) {
    if (-not ($list -match [regex]::Escape($Serial))) { Die "设备 $Serial 不在线（当前：$($list -join ', ')）" }
    $script:dev = $Serial
} else {
    if ($list.Count -eq 0) { Die "没有已授权的设备。请插好 USB、打开 USB 调试、在手机上允许调试授权。" }
    if ($list.Count -gt 1) {
        Warn "当前连着多台设备："
        $list | ForEach-Object { Write-Host "        $_" }
        Die "请用 -Serial 指定要烧录的那台"
    }
    $script:dev = ($list[0] -split '\t')[0]
}
Ok "设备 = $script:dev"

# ---------------------------------------------------------------- 体检
Step "设备体检"
$model   = (Adb shell getprop ro.product.model | Out-String).Trim()
$android = (Adb shell getprop ro.build.version.release | Out-String).Trim()
$sdk     = (Adb shell getprop ro.build.version.sdk | Out-String).Trim()
$abi     = (Adb shell getprop ro.product.cpu.abi | Out-String).Trim()
Write-Host "    型号=$model  安卓=$android (SDK $sdk)  ABI=$abi"
if ($abi -notmatch 'arm64') { Warn "非 arm64 设备，我们的内核是 arm64-v8a，可能跑不起来" }

$whoami = (Sh 'id') | Out-String
$isMagisk   = (Sh '[ -d /data/adb/magisk ] && echo yes || echo no') -match 'yes'
$isKernelsu = (Sh '[ -d /data/adb/ksu ] && echo yes || echo no') -match 'yes'
$hasSu      = (Sh 'command -v su >/dev/null 2>&1 && echo yes || echo no') -match 'yes'

if ($whoami -notmatch 'uid=0') { Die "拿不到 root（su -c id 没返回 uid=0）。请先在 root 管理器里给 adb shell 授权。" }
if ($isMagisk)   { Ok "root 方案 = Magisk" }
elseif ($isKernelsu) { Ok "root 方案 = KernelSU" }
elseif ($hasSu)  { Warn "有 su 但不是 Magisk/KernelSU 目录结构，按 KernelSU 方式尝试" ; $isKernelsu = $true }
else { Die "有 root 但没有可识别的模块管理器（Magisk/KernelSU）" }

# 已装模块与 agent 版本
$modules = (Sh 'ls -1 /data/adb/modules 2>/dev/null') | Out-String
if ($modules -match 'gomaton_agent') { Ok "已存在 gomaton_agent 模块（将覆盖安装）" } else { Ok "尚未安装 gomaton_agent 模块" }
$oldVer = (Sh 'cat /data/local/tmp/agent.bin.ver 2>/dev/null') | Out-String
if ($oldVer.Trim()) { Write-Host "    当前 agent 内核版本 = $($oldVer.Trim())" }

$existingToken = ((Sh 'cat /data/adb/gomaton/token.txt 2>/dev/null') | Out-String).Trim()
if ($existingToken) { Write-Host "    手机里已有 token（长度 $($existingToken.Length)）" }

if ($Check) { Step "只体检，未做任何修改"; exit 0 }

# ---------------------------------------------------------------- 模块包
Step "准备模块包"
if (-not $Zip) { $Zip = Join-Path $PSScriptRoot 'dist\gomaton-agent.zip' }
if (-not $SkipBuild) {
    Write-Host "    调用 pack-module.ps1 重新打包（含最新内核）…"
    & pwsh -NoProfile -File (Join-Path $PSScriptRoot 'pack-module.ps1') -Server $Server -Token $Token 2>&1 |
        Select-Object -Last 3 | ForEach-Object { Write-Host "      $_" }
} else {
    Write-Host "    跳过打包（-SkipBuild）"
}
if (-not (Test-Path $Zip)) { Die "模块包不存在：$Zip" }
Ok "模块包 = $Zip（$([math]::Round((Get-Item $Zip).Length/1MB,1)) MB）"

# ---------------------------------------------------------------- 安装
Step "推送并安装模块"
$remoteZip = '/data/local/tmp/gomaton-agent.zip'
& $adb -s $script:dev push $Zip $remoteZip 2>&1 | ForEach-Object { Write-Host "    $_" }
if ($isMagisk) {
    $out = Sh "magisk --install-module $remoteZip"
} else {
    $out = Sh "ksud module install $remoteZip"
}
$out -split "`n" | Where-Object { $_.Trim() } | ForEach-Object { Write-Host "    $_" }
$after = (Sh 'ls -1 /data/adb/modules 2>/dev/null') | Out-String
if ($after -notmatch 'gomaton_agent') { Die "模块安装后没有出现 gomaton_agent 目录，安装失败" }
Ok "模块已安装"

# ---------------------------------------------------------------- 配置
Step "写入配置（token / 服务器地址）"
$effectiveToken = $Token
if (-not $effectiveToken) {
    if ($existingToken) {
        $effectiveToken = $existingToken
        Write-Host "    沿用手机里已有的 token"
    } else {
        Die "这台设备没有 token，也没有传 -Token。请先取一个 agent token 再跑：-Token <32位>"
    }
}
$cmd = @"
mkdir -p /data/adb/gomaton
echo '$effectiveToken' > /data/adb/gomaton/token.txt
echo '$Server' > /data/adb/gomaton/server.txt
chmod 644 /data/adb/gomaton/token.txt /data/adb/gomaton/server.txt
cat /data/adb/gomaton/server.txt
"@
$writeOut = (Sh ($cmd -replace "`r?`n", '; ')) | Out-String
Write-Host "    server = $($writeOut.Trim())"
Write-Host "    token  = 长度 $($effectiveToken.Length)（前 6 位 $($effectiveToken.Substring(0, [Math]::Min(6,$effectiveToken.Length)))）"
Ok "配置已写入 /data/adb/gomaton"

# ---------------------------------------------------------------- 栅栏
if ($ResetFence) {
    Step "清除旧写栅栏"
    $r = Sh 'J=/data/local/tmp/execution-journal; if [ -f $J/write-fence.state ]; then cp -a $J/write-fence.state $J/write-fence.state.bak-$(date +%H%M%S); rm -f $J/write-fence.state; echo cleared; else echo none; fi'
    if (($r | Out-String) -match 'cleared') { Ok "已清掉 write-fence.state（会按服务端版本重建）" } else { Ok "本来就没有栅栏文件" }
} else {
    Warn "未清栅栏。若设备改过名/换过模块后出现'写入栅栏已失效'，重跑时加 -ResetFence"
}

# ---------------------------------------------------------------- 重启
if ($NoReboot) {
    Step "跳过重启（-NoReboot）"
    Warn "模块要重启后才由 service.sh 拉起；现在可以手动重启"
} else {
    Step "重启设备并等待开机"
    & $adb -s $script:dev reboot 2>&1 | Out-Null
    Start-Sleep -Seconds 20
    $booted = $false
    for ($i = 1; $i -le 30; $i++) {
        try {
            $state = (& $adb devices 2>&1 | Out-String)
            if ($state -match "$([regex]::Escape($script:dev))\s+offline") {
                # Android 8.x 重启后常见：adbd 起来了但连接没握手，重启服务端 daemon 即可
                if ($i % 3 -eq 0) { & $adb reconnect offline 2>&1 | Out-Null }
                if ($i % 6 -eq 0) { & $adb kill-server 2>&1 | Out-Null; & $adb start-server 2>&1 | Out-Null }
                Write-Host "    等待 adb 握手（$i）…"
            } else {
                $b = (& $adb -s $script:dev shell getprop sys.boot_completed 2>&1 | Out-String).Trim()
                if ($b -eq '1') { $booted = $true; break }
                Write-Host "    等待开机完成（$i）…"
            }
        } catch { Write-Host "    等待设备（$i）…" }
        Start-Sleep -Seconds 6
    }
    if (-not $booted) { Die "等不到开机完成，请手动检查手机屏幕" }
    Ok "已开机"
    # service.sh 会等 boot_completed 再等 5 秒，给足时间
    Start-Sleep -Seconds 12
}

# ---------------------------------------------------------------- 校验
Step "校验"
$ver = ((Sh 'cat /data/local/tmp/agent.bin.ver 2>/dev/null') | Out-String).Trim()
$ps  = ((Sh 'ps -A 2>/dev/null | grep agent.bin | head -1') | Out-String).Trim()
$mods = ((Sh 'ls -1 /data/adb/modules 2>/dev/null') | Out-String).Trim()
Write-Host "    模块目录 : $($mods -replace "`r?`n", ', ')"
Write-Host "    内核版本 : $(if ($ver) { $ver } else { '未写入（agent 可能还没启动）' })"
Write-Host "    进程     : $(if ($ps) { $ps } else { '未在跑' })"

if ($ps -match 'agent.bin') { Ok "agent 已运行" } else { Warn "agent 未运行。看日志：adb -s $script:dev shell su -c 'tail -40 /data/local/tmp/agent.log'" }

$serialNo = ((Sh 'getprop ro.serialno') | Out-String).Trim()
Write-Host ""
Write-Host "  设备序列号 : $serialNo"
Write-Host "  平台里的 ID: mgk-$serialNo （带租户前缀；控制台若还显示旧的裸序列号条目，属于历史遗留记录）"
Write-Host ""
Write-Host "  常用排查命令："
Write-Host "    adb -s $script:dev shell su -c 'tail -50 /data/local/tmp/agent.log'"
Write-Host "    adb -s $script:dev shell su -c 'cat /data/local/tmp/agent.bin.ver'"
Write-Host "    adb -s $script:dev shell su -c 'ls -l /data/adb/modules/gomaton_agent'"
Write-Host ""
Ok "烧录流程结束"
