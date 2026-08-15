# 把打好的包发到 VPS 并装上去。
#
# 【打包 ≠ 部署】。打包服务端.bat 只在本地生成 server\pKRDbh\,不碰任何远程机器 ——
# 踩过一次:以为双击那个 bat 就上线了,结果公网跑的还是旧版,
# 而"为什么修了还不生效"查了很久。这个脚本补的就是缺的那一步。
#
# 用法:
#   .\deploy-to-server.ps1 -Server 1.2.3.4
#   .\deploy-to-server.ps1 -Server 1.2.3.4 -User root -Key C:\path\id_rsa
#
# 没配免密的话 ssh/scp 会各问一次密码,照着提示输就行。
[CmdletBinding()]
param(
    [string]$Server,
    [string]$User = 'root',
    [string]$Key,                 # 私钥路径(配了免密就不用)
    [string]$RemoteDir = '/root/autogov',
    [switch]$NoStrict             # 默认 --strict。公网【必须】严格,除非你在测内网
)

$ErrorActionPreference = 'Stop'
$Root = Split-Path -Parent $PSScriptRoot
$Pkg  = Join-Path $Root 'server\pKRDbh\linux'
$Last = Join-Path $PSScriptRoot '.last-target'   # 记住上次发到哪,省得每次敲(已 gitignore)

function Info($m) { Write-Host "  $m" }
function Ok($m)   { Write-Host "  [OK]   $m" -ForegroundColor Green }
function Fail($m) { Write-Host "  [失败] $m" -ForegroundColor Red }

Write-Host ''
Write-Host '  AutoGov 服务端 —— 部署到远程'
Write-Host '--------------------------------------------------------------'

# ---------------- 目标 ----------------
if (-not $Server -and (Test-Path $Last)) {
    $Server = (Get-Content $Last -Raw).Trim()
    Info "沿用上次的目标: $Server"
}
if (-not $Server) {
    Fail '没指定服务器。用法: .\deploy-to-server.ps1 -Server <IP或域名>'
    exit 1
}
$target = "$User@$Server"

# ---------------- 包在不在、新不新 ----------------
if (-not (Test-Path (Join-Path $Pkg 'autogov-server'))) {
    Fail "没找到安装包:$Pkg"
    Info '先双击 打包服务端.bat 出包,再跑这个脚本。'
    exit 1
}
$bin = Get-Item (Join-Path $Pkg 'autogov-server')
$age = [int]((Get-Date) - $bin.LastWriteTime).TotalMinutes
Info ("包:{0}  {1:N1} MB  {2} 分钟前打的" -f $bin.Name, ($bin.Length/1MB), $age)
if ($age -gt 60) {
    # 【提醒但不拦】。发一个旧包上去,现象是"部署了却没生效",
    # 而那正是最难查的一类问题 —— 至少让它在眼前过一遍。
    Write-Host "  [注意] 这个包是 $age 分钟前打的,确认是你要发的那一版吗?" -ForegroundColor Yellow
}

$sshArgs = @()
if ($Key) { $sshArgs += @('-i', $Key) }

# ---------------- 密钥这件事(只提醒,不代传)----------------
# 【卡密密钥不跟包走】。放进包里的话,包一泄露就是"库地址+库密码+解密钥匙"一锅端,
# 加密就白做了。它只需要传【一次】—— 装脚本会存进 /etc/autogo-server.env(600),
# 以后升级自动沿用。所以这里只检查有没有,没有就把命令打出来让人手动做一次。
Write-Host ''
Info '检查远端有没有卡密加密密钥…'
$hasKey = & ssh @sshArgs $target "grep -q '^AUTOGO_TOKEN_KEY=' /etc/autogo-server.env 2>/dev/null && echo yes || echo no" 2>$null
if ($LASTEXITCODE -ne 0) {
    Fail "连不上 $target —— 检查地址/账号/网络"
    exit 1
}
if ($hasKey -match 'yes') {
    Ok '远端已有密钥(升级会自动沿用)'
} else {
    Write-Host '  [一次性] 远端还没有卡密加密密钥。' -ForegroundColor Yellow
    Write-Host '           不设的话它会自己生成一把,于是【本地发的卡在这台上显示不出来】。' -ForegroundColor Yellow
    Write-Host '           本机的密钥在 server\data\token.key,装的时候带上它:' -ForegroundColor Yellow
    Write-Host "           AUTOGO_TOKEN_KEY=<那串> sudo -E bash install-server.sh --strict" -ForegroundColor Yellow
    Write-Host '           (只需要这一次,之后升级不用再带)' -ForegroundColor Yellow
}

# ---------------- 上传 ----------------
Write-Host ''
Info "上传到 ${target}:$RemoteDir …"
& ssh @sshArgs $target "mkdir -p '$RemoteDir'"
if ($LASTEXITCODE -ne 0) { Fail '建目录失败'; exit 1 }
& scp @sshArgs -r "$Pkg\*" "${target}:$RemoteDir/"
if ($LASTEXITCODE -ne 0) { Fail '上传失败'; exit 1 }
Ok '上传完成'

# ---------------- 安装 ----------------
$strict = if ($NoStrict) { '' } else { '--strict' }
Write-Host ''
Info "在远端安装($(if($strict){'严格模式'}else{'非严格 —— 公网别这么用'}))…"
# 装脚本内部用的是 systemctl restart 而不是 enable --now:
# 后者对【已在运行】的服务什么都不做,会出现"部署了但还是旧版本"。
& ssh @sshArgs $target "cd '$RemoteDir' && sudo -E bash install-server.sh $strict"
if ($LASTEXITCODE -ne 0) { Fail '安装脚本失败,看上面的输出'; exit 1 }

$Server | Out-File -Encoding ascii -NoNewline $Last

# ---------------- 验证真的换版本了 ----------------
#
# 【必须回头验一次】。"跑完没报错"证明不了新代码在跑:
# Linux 上替换正在运行的可执行文件不影响已启动的进程,漏了 restart 的话
# 二进制换了、跑的还是旧的。所以拿一个【只有新版才有】的接口去探。
Write-Host ''
Info '验证远端换成新版了没…'
$base = if ($Server -match '^\d+\.\d+\.\d+\.\d+$') { "http://${Server}:9091" } else { "https://$Server" }
Start-Sleep -Seconds 3
try {
    $r = Invoke-WebRequest "$base/api/tokens/reveal?id=probe000000" -UseBasicParsing -TimeoutSec 15
    Ok "新版已上线(/api/tokens/reveal 存在)"
} catch {
    $code = if ($_.Exception.Response) { [int]$_.Exception.Response.StatusCode } else { 0 }
    switch ($code) {
        401 { Ok '新版已上线(/api/tokens/reveal 存在,要登录才能用)' }
        404 { Fail '还是旧版!/api/tokens/reveal 不存在 —— 服务没重启,或者装到了别的目录'
              Info "去机器上看: systemctl status autogo-server; ls -l /opt/autogo-server/autogov-server" }
        0   { Write-Host "  [?] 探不到 $base,可能是走 frp/nginx 转发 —— 手动开一下控制台确认" -ForegroundColor Yellow }
        default { Ok "接口存在(HTTP $code)" }
    }
}
Write-Host ''
