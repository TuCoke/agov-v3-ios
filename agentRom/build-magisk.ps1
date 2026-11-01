# 打包 agent 的 Magisk 模块(systemless 自启 agent)。
# 用法: build-magisk.ps1 [-Payload <含 agent.bin+*.so+models 的目录>] [-Server ..] [-Token ..] [-Out xxx.zip]
param(
  [string]$Payload = 'F:\BaiduNetdiskDownload\MIUI V11.0.3.0.ODBCNXM\_agov_build\server',
  [string]$Server  = 'wss://frpc.api-y.cn/agent',
  [string]$Token   = 'dc23f447a00fe617938f0671f9b853ea',
  [string]$Out     = 'F:\BaiduNetdiskDownload\MIUI V11.0.3.0.ODBCNXM\_agov_build_pub\agov-magisk.zip'
)
$ErrorActionPreference = 'Stop'
$skel  = Join-Path $PSScriptRoot 'magisk'
$stage = Join-Path $env:TEMP ('agov-magisk-' + [guid]::NewGuid().ToString('N').Substring(0,8))
New-Item -ItemType Directory -Force $stage | Out-Null
# 白名单只拷模块必需件,避免把同目录的分发物(Magisk apk / 一键刷入.bat / flash-magisk.ps1 / 旧 zip)打进模块 zip
foreach ($item in 'module.prop','service.sh','customize.sh','META-INF','webroot') {
  $p = Join-Path $skel $item
  if (Test-Path $p) { Copy-Item $p $stage -Recurse -Force }
}

# --- 组 payload ---
$pd = Join-Path $stage 'payload'
New-Item -ItemType Directory -Force (Join-Path $pd 'models') | Out-Null
if (-not (Test-Path "$Payload\agent.bin")) { throw "payload 源缺 agent.bin: $Payload" }
Copy-Item "$Payload\agent.bin" $pd -Force
Copy-Item "$Payload\*.so"      $pd -Force
Copy-Item "$Payload\models\*"  (Join-Path $pd 'models') -Force
# 内核版本号随包带:开机脚本据此判断"payload 是否比设备上已装的新"。
# 没有它,service.sh 只能每次开机盲覆盖 agent.bin —— 热更新推上去的版本重启就被打回旧版。
if (Test-Path "$Payload\version.txt") { Copy-Item "$Payload\version.txt" $pd -Force }
else { Write-Host "  [警告] payload 缺 version.txt：开机时只能按 缺文件 才覆盖" }
# framework 桥（注入/剪贴板/输入法）：v2 内核要用它，缺了点击/输入会退化甚至不可用，
# 而且不会报错 —— 所以必须随包带。
if (Test-Path "$Payload\utils.dex") { Copy-Item "$Payload\utils.dex" $pd -Force }
# 【模块页显示的版本号 = 真正装进去的内核版本】module.prop 里写死 v1.2.0 会让人以为
# 装完还是老版本(实际上内核早就换了)，排查时非常容易看错。
$pv = (Get-Content "$Payload\version.txt" -Raw -ErrorAction SilentlyContinue)
if ($pv) {
    $mp = Join-Path $stage 'module.prop'
    if (Test-Path $mp) {
        $txt = [IO.File]::ReadAllText($mp)
        $txt = [regex]::Replace($txt, '(?m)^version=.*$', ('version=' + $pv.Trim()))
        $txt = [regex]::Replace($txt, '(?m)^description=.*$', ('description=开机以 root 自启云控 agent 并连回服务端;内置内核 ' + $pv.Trim() + ',systemless 不改 /system,随时可在面具里停用/删除'))
        [IO.File]::WriteAllText($mp, $txt, (New-Object System.Text.UTF8Encoding($false)))
    }
}
else { Write-Host "  [警告] payload 缺 utils.dex：framework 桥缺失，点击/输入可能退化" }
$utf8 = New-Object System.Text.UTF8Encoding($false)
[IO.File]::WriteAllText((Join-Path $pd 'server.txt'), $Server, $utf8)
[IO.File]::WriteAllText((Join-Path $pd 'token.txt'),  $Token,  $utf8)

# --- 文本文件一律转 LF(Magisk 在 Android 跑,CRLF 会炸)---
$texts = @('module.prop','service.sh','customize.sh','post-fs-data.sh',
           'META-INF\com\google\android\update-binary','META-INF\com\google\android\updater-script')
foreach ($f in $texts) {
  $p = Join-Path $stage $f
  if (Test-Path $p) { $t = ([IO.File]::ReadAllText($p)) -replace "`r`n","`n" -replace "`r","`n"; [IO.File]::WriteAllText($p, $t, $utf8) }
}

# --- 打 zip:手动建条目、条目名强制正斜杠(Android unzip 只认正斜杠;
#     .NET Framework/PS5.1 的 CreateFromDirectory 会写反斜杠,Magisk 就找不到 META-INF/service.sh 了)---
Remove-Item $Out -Force -EA SilentlyContinue
New-Item -ItemType Directory -Force (Split-Path $Out) | Out-Null
Add-Type -AssemblyName System.IO.Compression
Add-Type -AssemblyName System.IO.Compression.FileSystem
$fs = [IO.File]::Open($Out, [IO.FileMode]::Create)
$zip = New-Object System.IO.Compression.ZipArchive($fs, [IO.Compression.ZipArchiveMode]::Create)
foreach ($file in Get-ChildItem $stage -Recurse -File) {
  $rel = $file.FullName.Substring($stage.Length + 1) -replace '\\','/'
  $entry = $zip.CreateEntry($rel, [IO.Compression.CompressionLevel]::Optimal)
  $es = $entry.Open()
  $bytes = [IO.File]::ReadAllBytes($file.FullName)
  $es.Write($bytes, 0, $bytes.Length)
  $es.Dispose()
}
$zip.Dispose(); $fs.Dispose()
Remove-Item $stage -Recurse -Force -EA SilentlyContinue
"OK => $Out  ({0:N1} MB)" -f ((Get-Item $Out).Length/1MB)
"server=$Server"
"token =$Token"
