#requires -Version 5.1
<#
.SYNOPSIS
  Windows 下"激活 WDA"的一键脚本(免 Mac)。

.DESCRIPTION
  装好签名 WDA 后,点图标并不会让它监听 :8100 —— XCUITest 包必须被系统测试管理器以测试身份拉起。
  本脚本构建并调用我们的 wdaflow(单一真源,所有装/激活/轮询逻辑都在 Go 里),借现成拉起器
  (go-ios / tidevice)把 WDA 拉起来 + 把 :8100 转发到本机,并保活。

  前置:
    - 已用爱思助手把【签名后的】WebDriverAgentRunner 装到设备并信任证书(见 ipa/README.md);
    - 装了 go-ios 的 `ios` 或 `tidevice` 其一(脚本会检查并提示);
    - 本机有 Go(用于构建 wdaflow.exe;脚本会自动找常见安装路径)。

.EXAMPLE
  # 激活并保活(单设备,bundleId 用你签名时用的那个)
  .\activate.ps1 -Bundle com.you.WebDriverAgentRunner

.EXAMPLE
  # 先装签名 ipa,再激活,并跑一份脚本
  .\activate.ps1 -Ipa .\WebDriverAgentRunner.ipa -Bundle com.you.WebDriverAgentRunner -Flow .\demo.json
#>
[CmdletBinding()]
param(
    [string]$Udid   = "",                                   # 多设备必填;单设备可空
    [string]$Bundle = "",                                   # 已装 WDA runner 的 bundleId(go-ios 激活必填)
    [string]$Ipa    = "",                                   # 给了就先装这个【已签名】ipa
    [ValidateSet("auto", "go-ios", "tidevice")]
    [string]$Tool   = "auto",
    [int]$Port      = 8100,
    [string]$Flow   = "",                                   # 可选:激活后按这份 flow.json 跑一遍
    [switch]$NoHold                                         # 默认激活后保活;加 -NoHold 则跑完就退
)

$ErrorActionPreference = "Stop"
# 【不要动 [Console]::OutputEncoding】控制台若在 936(GBK),强推 UTF-8 字节反而乱码。
# 本文件存成 UTF-8 带 BOM,让 PowerShell 按控制台默认编码输出即可。

function Info($m) { Write-Host "[activate] $m" -ForegroundColor Cyan }
function Warn($m) { Write-Host "[activate] $m" -ForegroundColor Yellow }
function Die($m)  { Write-Host "[activate] $m" -ForegroundColor Red; exit 1 }

# 目录:脚本在 agentios/wda/ 下,上一级是 agentios。
$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$agentios  = Split-Path -Parent $scriptDir

# 1) 确保 Go 在 PATH(用于构建 wdaflow)。
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    foreach ($g in @("C:\Program Files\Go\bin", "$env:LOCALAPPDATA\Programs\Go\bin", "C:\Go\bin")) {
        if (Test-Path (Join-Path $g "go.exe")) { $env:Path = "$g;$env:Path"; break }
    }
}
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    Die "未找到 Go。装 Go 或把它加进 PATH:https://go.dev/dl/"
}

# 2) 检查拉起器(go-ios / tidevice)—— 友好前置检查(Go 侧也会再检查一次)。
$hasIos = [bool](Get-Command ios -ErrorAction SilentlyContinue)
$hasTi  = [bool](Get-Command tidevice -ErrorAction SilentlyContinue)
if (-not $hasIos -and -not $hasTi) {
    Warn "没检测到 go-ios(`ios`)或 tidevice。装其一:"
    Warn "  go-ios : https://github.com/danielpaulus/go-ios"
    Warn "  tidevice: pip install tidevice"
    Die  "缺少拉起器,无法激活。"
}
if ($Tool -eq "go-ios" -and -not $hasIos) { Die "指定了 -Tool go-ios 但没找到 `ios` 命令。" }
if ($Tool -eq "tidevice" -and -not $hasTi) { Die "指定了 -Tool tidevice 但没找到 tidevice。" }

# 3) 构建 wdaflow.exe(单一真源)。
$exe = Join-Path $scriptDir "wdaflow.exe"
Info "构建 wdaflow.exe …"
Push-Location $agentios
try {
    & go build -o $exe ./cmd/wdaflow
    if ($LASTEXITCODE -ne 0) { Die "go build 失败(EXIT=$LASTEXITCODE)。" }
} finally { Pop-Location }

# 4) 组装参数并运行(装 → 激活 → 跑脚本 → 保活,全在 wdaflow 里按顺序做)。
$wargs = @("-activate", "-tool", $Tool, "-port", "$Port")
if ($Udid)   { $wargs += @("-udid", $Udid) }
if ($Bundle) { $wargs += @("-wdabundle", $Bundle) }
if ($Ipa)    { $wargs += @("-install", $Ipa) }
if ($Flow)   { $wargs += @("-flow", $Flow) }
if (-not $NoHold) { $wargs += "-hold" }

Info ("运行: wdaflow " + ($wargs -join " "))
Info "激活中… 就绪后会打印 http://127.0.0.1:$Port/status(浏览器打开回 JSON 即成功)。"
& $exe @wargs
exit $LASTEXITCODE
