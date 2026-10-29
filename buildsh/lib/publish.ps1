<#
发布脚本 —— 把"打好的东西"推到线上，并归档。

目标：以后发版只需要双击一个 bat，或者一条命令：

  .\buildsh\lib\publish.ps1 -Task apk -Version 0.1.2

它做四件事：
  1. 打包（可选跳过）：调用各组件原有构建脚本
  2. 归档：产物统一收进 dist-release/<版本>/，并写 SHA256SUMS.txt
  3. 上传：APK 传到 /exeApk/，服务端传到 /opt/autogo-server
  4. 验证：改 downloads.json → 上传 → 用真实域名 curl 200/206

【为什么不把上传写成 sed 一把梭】
downloads.json 是下载中心的唯一数据源，改错了线上直接点不动。
所以这里：先在本地改、本地校验 JSON 能解析、再上传，上传后立刻用
公开域名验证"清单能取到 + 文件能下载"，任一步失败就报错停下。
#>
param(
  [Parameter(Mandatory = $true)]
  [ValidateSet("apk", "apk-build-only", "server", "portable")]
  [string]$Task,

  # 版本号，写成 0.1.2 这种；同时决定 APK 文件名与归档目录名
  [string]$Version = "0.1.2",

  # 打包哪些架构（只在 apk 任务用）
  [string[]]$Abi = @("arm64-v8a", "x86_64"),

  # 跳过打包，直接拿这些目录里现成的 APK 发布（本地调试/补发时用）
  [string]$From = "",

  # ---- 服务器 ----
  [string]$SshKey = (Join-Path $env:USERPROFILE ".ssh\meli_deploy"),
  [string]$SshHost = "root@49.235.187.13",
  [string]$Domain = "frpc.api-y.cn",
  [string]$ApkDir = "/opt/1panel/www/sites/frpc.api-y.cn/index/exeApk",
  [string]$Manifest = "/opt/autogo-server/web/downloads.json",
  [string]$ManifestMirror = "/opt/1panel/www/sites/frpc.api-y.cn/index/web/downloads.json",
  [string]$ServerInstallDir = "/opt/autogo-server",
  [string]$Service = "autogo-server",

  # 只归档不上传
  [switch]$NoUpload,
  [switch]$NoPause
)

$ErrorActionPreference = "Stop"
$script:failed = $false

# 环境默认值：别依赖调用方已经设过环境变量（双击 bat 的时候通常什么都没设）
if (-not $env:JAVA_HOME -and (Test-Path "C:\Users\Public\jdk17")) { $env:JAVA_HOME = "C:\Users\Public\jdk17" }
if (-not $env:ANDROID_SDK_ROOT -and (Test-Path "C:\Users\Public\android-sdk")) { $env:ANDROID_SDK_ROOT = "C:\Users\Public\android-sdk" }
if (-not $env:ANDROID_HOME) { $env:ANDROID_HOME = $env:ANDROID_SDK_ROOT }
if (-not $env:ANDROID_NDK_HOME -and (Test-Path "C:\Users\Public\android-ndk-r27c")) { $env:ANDROID_NDK_HOME = "C:\Users\Public\android-ndk-r27c" }
if (-not $env:OPENCV_ANDROID_HOME -and (Test-Path "C:\Users\Public\OpenCV-android-sdk")) { $env:OPENCV_ANDROID_HOME = "C:\Users\Public\OpenCV-android-sdk" }

$buildsh = $PSScriptRoot
$repo = (Resolve-Path (Join-Path $buildsh "..\..")).Path
$v2 = Join-Path $repo "v2"
$releaseRoot = Join-Path $repo "dist-release"
$stage = Join-Path $releaseRoot "v$Version"

function Say($t) { Write-Host $t }
function Step($t) { Write-Host ""; Write-Host "=== $t ===" -ForegroundColor Cyan }
function Ok($t) { Write-Host "  [OK] $t" -ForegroundColor Green }
function Warn($t) { Write-Host "  [注意] $t" -ForegroundColor Yellow }
function Fail($t) { Write-Host "  [失败] $t" -ForegroundColor Red; $script:failed = $true }

function Need-File($path, $hint) {
  if (-not (Test-Path -LiteralPath $path)) { throw "找不到 $path`n  $hint" }
  return (Resolve-Path $path).Path
}

function Run-Remote([string[]]$remote) {
  $args = @("-o", "BatchMode=yes", "-i", $SshKey, $SshHost) + $remote
  return (& ssh @args 2>&1)
}

function Copy-Remote([string]$localPath, [string]$remotePath) {
  & scp -i $SshKey -q $localPath "$($SshHost):$remotePath"
  if ($LASTEXITCODE -ne 0) { throw "scp 失败: $localPath -> $remotePath" }
}

# Get-FileHash 在精简/受限的 PowerShell 会话里可能不存在（实测隐藏窗口里就没有）。
# 自己用 .NET 算，哪儿都能跑。
function Get-Sha256([string]$path) {
  $sha = [System.Security.Cryptography.SHA256]::Create()
  try {
    $fs = [System.IO.File]::OpenRead($path)
    try { return ([BitConverter]::ToString($sha.ComputeHash($fs)) -replace '-', '').ToLower() }
    finally { $fs.Dispose() }
  } finally { $sha.Dispose() }
}
# ---------- 归档 ----------
function Archive([string[]]$files) {
  Step "归档到 dist-release\v$Version"
  New-Item -ItemType Directory -Force -Path $stage | Out-Null
  $sums = @()
  foreach ($f in $files) {
    $name = Split-Path $f -Leaf
    Copy-Item $f (Join-Path $stage $name) -Force
    $hash = (Get-Sha256 $f)
    $mb = [math]::Round((Get-Item $f).Length / 1MB, 1)
    $sums += ("{0}  {1}" -f $hash, $name)
    Ok ("{0,-34} {1} MB  sha256={2}" -f $name, $mb, $hash.Substring(0, 12))
  }
  Set-Content -LiteralPath (Join-Path $stage "SHA256SUMS.txt") -Value $sums -Encoding ASCII
  Ok "校验清单: $(Join-Path $stage 'SHA256SUMS.txt')"
}

# ---------- APK 发布 ----------
function Publish-Apk {
  Step "APK 发布 v$Version"

  $apkFiles = @()
  if ($From) {
    Warn "跳过打包，使用 $From 里的现成 APK"
    $apkFiles = @(Get-ChildItem -LiteralPath $From -Filter "*.apk" -File |
      Where-Object { $_.Name -match "Gomaton-$([regex]::Escape($Version))" } |
      ForEach-Object { $_.FullName })
    if ($apkFiles.Count -eq 0) { throw "$From 里没有 Gomaton-$Version-*.apk" }
  } else {
    $build = Need-File (Join-Path $v2 "apps\android-local\build-apk.ps1") "v2 工作区不完整？"
    $env:JAVA_HOME = if ($env:JAVA_HOME) { $env:JAVA_HOME } else { "C:\Users\Public\jdk17" }
    $env:ANDROID_SDK_ROOT = if ($env:ANDROID_SDK_ROOT) { $env:ANDROID_SDK_ROOT } else { "C:\Users\Public\android-sdk" }
    $env:ANDROID_HOME = $env:ANDROID_SDK_ROOT
    $env:ANDROID_NDK_HOME = if ($env:ANDROID_NDK_HOME) { $env:ANDROID_NDK_HOME } else { "C:\Users\Public\android-ndk-r27c" }
    $env:OPENCV_ANDROID_HOME = if ($env:OPENCV_ANDROID_HOME) { $env:OPENCV_ANDROID_HOME } else { "C:\Users\Public\OpenCV-android-sdk" }
    $env:PATH = "C:\Program Files\Go\bin;$($env:JAVA_HOME)\bin;$($env:ANDROID_SDK_ROOT)\platform-tools;$env:PATH"

    # 一个架构一个包，且构建脚本每次会清输出目录 —— 必须打一个、收一个
    foreach ($a in $Abi) {
      Step "打包 $a"
      & powershell -NoProfile -ExecutionPolicy Bypass -File $build -Abi $a
      if ($LASTEXITCODE -ne 0) { throw "$a 构建失败" }
      $out = Join-Path $v2 "apps\android-local\app\build\outputs\apk\release"
      $made = @(Get-ChildItem -LiteralPath $out -Filter "Gomaton-$Version-*.apk" -File -ErrorAction SilentlyContinue)
      if ($made.Count -eq 0) { throw "$a 打完了但找不到 Gomaton-$Version-*.apk（版本号对不上？）" }
      # 先落到归档目录，避免被下一个架构的构建清掉
      New-Item -ItemType Directory -Force -Path $stage | Out-Null
      $made | ForEach-Object { Copy-Item $_.FullName (Join-Path $stage $_.Name) -Force; $apkFiles += (Join-Path $stage $_.Name) }
      Ok ("收下 " + ($made | ForEach-Object Name) -join ", ")
    }
  }

  # 校验签名：和线上同证书才能覆盖升级
  $apksigner = Join-Path $env:ANDROID_SDK_ROOT "build-tools\35.0.0\apksigner.bat"
  $env:JAVA_HOME = if ($env:JAVA_HOME) { $env:JAVA_HOME } else { "C:\Users\Public\jdk17" }
  if (Test-Path $apksigner) {
    Step "校验签名"
    foreach ($f in $apkFiles) {
      $cert = (& $apksigner verify --print-certs $f 2>&1 | Select-String "SHA-256 digest" | Select-Object -First 1)
      if ($cert) { Ok ("{0}: {1}" -f (Split-Path $f -Leaf), ($cert.Line -replace '.*digest:\s*', '')) }
      else { Warn ("{0}: 读不到证书（可能未签名）" -f (Split-Path $f -Leaf)) }
    }
  } else { Warn "找不到 apksigner，跳过签名校验" }

  Archive $apkFiles

  if ($NoUpload) { Warn "指定了 -NoUpload，只归档不上传"; return }

  Step "上传 APK"
  foreach ($f in $apkFiles) {
    Copy-Remote $f "$ApkDir/"
    Ok ("上传 " + (Split-Path $f -Leaf))
  }

  Step "更新 downloads.json"
  $template = Need-File (Join-Path $v2 "server\site\downloads.json") "仓库里的站点清单模板"
  # 【只做定点文本替换，不走 ConvertTo-Json 往返】。
  # 往返一次会把文件变成 4 空格缩进、把 < > 转成 \u003c、还会加 BOM，
  # 线上 diff 一片红，人也看不懂改了什么。这里保持原格式，只改该改的字段。
  $text = [IO.File]::ReadAllText($template)
  $pattern = '(?s)("id":\s*"gomaton-local".*?)(?="id":|\]\s*,\s*"_|$)'
  $m = [regex]::Match($text, $pattern)
  if (-not $m.Success) { throw "downloads.json 里找不到 gomaton-local 条目" }
  $seg = $m.Value
  $seg2 = $seg -replace '"ver":\s*"v[0-9.]+"', "`"ver`": `"v$Version`""
  foreach ($a in @("arm64-v8a", "x86_64")) {
    $file = Join-Path $stage "Gomaton-$Version-$a.apk"
    if (-not (Test-Path $file)) { Warn "缺少 $a 的包，清单里这一项保持原样"; continue }
    $size = ("{0:N1}" -f ((Get-Item $file).Length / 1MB)) -replace ",", ""
    # 该架构原来的 url 长什么样就照着它的形状换，避免把别的架构改串
    $seg2 = $seg2 -replace "(/exeApk/Gomaton-[0-9.]+-$([regex]::Escape($a))\.apk)", "/exeApk/Gomaton-$Version-$a.apk"
    $seg2 = $seg2 -replace '("url":\s*"/exeApk/Gomaton-' + [regex]::Escape($Version) + '-' + [regex]::Escape($a) + '\.apk"[\s\S]{0,160}?"size":\s*")[^"]*(")', ('${1}' + $size + ' MB${2}')
  }
  if ($seg2 -eq $seg) { Ok "清单已是最新（重跑同版本时属于正常）" }
  $text = $text.Replace($seg, $seg2)
  $text = $text -replace '"updatedAt":\s*"[0-9-]+"', "`"updatedAt`": `"$(Get-Date -Format 'yyyy-MM-dd')`""

  $newManifest = Join-Path $stage "downloads.json"
  [IO.File]::WriteAllText($newManifest, ($text -replace "`r`n", "`n"), (New-Object System.Text.UTF8Encoding($false)))
  # 本地先自检，别把坏 JSON 推上去
  $null = [IO.File]::ReadAllText($newManifest) | ConvertFrom-Json
  Ok "清单已生成（本地 JSON 校验通过，未改动的部分保持原样）"

  $backup = "cp -a $Manifest $Manifest.bak-$(Get-Date -Format 'yyyyMMdd-HHmmss')"
  Run-Remote @($backup) | Out-Null
  Copy-Remote $newManifest $Manifest
  Copy-Remote $newManifest $ManifestMirror
  Ok "已上传 downloads.json（线上旧文件已备份）"

  Step "线上验证"
  $check = @"
echo -n '  manifest: '; curl -s -o /tmp/v.json -w '%{http_code} %{size_download}\n' https://$Domain/downloads.json
grep -oE 'Gomaton-$Version-[a-z0-9_-]+\.apk' /tmp/v.json | sort -u | sed 's/^/  清单引用: /'
for f in `$(grep -oE 'Gomaton-$Version-[a-z0-9_-]+\.apk' /tmp/v.json | sort -u); do
  printf '  %-34s ' "`$f"
  curl -sk -o /dev/null -w '%{http_code} %{size_download}\n' -r 0-1023 "https://$Domain/exeApk/`$f"
done
"@
  $result = Run-Remote @($check)
  $result | ForEach-Object { Say $_ }
  if (($result -join "`n") -notmatch "200") { Fail "线上清单没能取到（见上）" }
}

# ---------- 服务端发布 ----------
function Publish-Server {
  Step "服务端发布（Linux amd64）"
  $build = Need-File (Join-Path $buildsh "build.ps1") "buildsh 不完整？"
  & powershell -NoProfile -ExecutionPolicy Bypass -File $build -Task server-linux -NoPause
  if ($LASTEXITCODE -ne 0) { throw "服务端构建失败" }

  $out = Join-Path $repo "dist-server\linux"
  $files = @(Get-ChildItem -LiteralPath $out -File | Where-Object { $_.Extension -eq "" } | ForEach-Object { $_.FullName })
  if ($files.Count -eq 0) { throw "$out 里没有产物" }
  Archive $files

  if ($NoUpload) { Warn "指定了 -NoUpload，只归档不上传"; return }

  Step "上传并重启服务"
  $bak = "$ServerInstallDir/backup-$(Get-Date -Format 'yyyyMMdd-HHmmss')"
  Run-Remote @("mkdir -p $bak && cp -a $ServerInstallDir/autogov-server $bak/ 2>/dev/null; echo ok") | Out-Null
  foreach ($f in $files) {
    $name = Split-Path $f -Leaf
    Copy-Remote $f "$ServerInstallDir/$name"
    Run-Remote @("chmod 755 $ServerInstallDir/$name") | Out-Null
    Ok "上传 $name"
  }
  Run-Remote @("systemctl restart $Service") | Out-Null
  Start-Sleep -Seconds 8
  # 远程命令用单引号整段包住，避免 PowerShell 的转义和 bash 的引号打架
  $remoteCheck = @'
systemctl is-active __SVC__
printf '  healthz='
curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:9091/healthz
echo
'@ -replace '__SVC__', $Service
  $verify = Run-Remote @(($remoteCheck -replace "`r`n", "`n"))
  $verify | ForEach-Object { Say $_ }
  if (($verify -join "`n") -notmatch "active") { Fail "服务没起来，回滚: cp -a $bak/autogov-server $ServerInstallDir/autogov-server && systemctl restart $Service" }
  else { Ok "服务已重启（旧二进制备份在 $bak）" }
}

# ---------- 便携客户端 ----------
function Publish-Portable {
  Step "Windows 便携客户端 v$Version"
  $script = Need-File (Join-Path $repo "client-portable\build-portable.ps1") "client-portable 目录不完整？"
  if (-not $From) {
    & powershell -NoProfile -ExecutionPolicy Bypass -File $script -Zip
    if ($LASTEXITCODE -ne 0) { throw "便携客户端构建失败" }
  } else { Warn "跳过构建，使用 $From 里的现成 zip" }

  # 打包脚本的产物名带版本和架构（AutoAgent云控台-便携版-win-x64.zip），
  # 但下载中心的链接必须是【固定地址】—— 二维码、外部文章里贴的链接改不了。
  # 所以统一上传成 AutoAgent.zip，文件名不随版本变。
  $zip = ""
  if ($From) {
    $zip = (Get-ChildItem -LiteralPath $From -Filter "*.zip" -File |
      Sort-Object LastWriteTime -Descending | Select-Object -First 1).FullName
  } else {
    foreach ($dir in @((Join-Path $repo "dist\exeApk"), (Join-Path $repo "client-portable"))) {
      if (-not (Test-Path $dir)) { continue }
      $cand = Get-ChildItem -LiteralPath $dir -Filter "*.zip" -File |
        Where-Object { $_.LastWriteTime -gt (Get-Date).AddHours(-6) } |
        Sort-Object LastWriteTime -Descending | Select-Object -First 1
      if ($cand) { $zip = $cand.FullName; break }
    }
  }
  if (-not $zip -or -not (Test-Path $zip)) { throw "找不到便携包 zip（找过 dist\exeApk 和 client-portable）" }
  Ok "使用 zip: $(Split-Path $zip -Leaf)"
  Ok ("zip: {0} MB" -f [math]::Round((Get-Item $zip).Length / 1MB, 1))

  Archive @($zip)

  if ($NoUpload) { Warn "指定了 -NoUpload，只归档不上传"; return }

  Step "上传 AutoAgent.zip"
  Copy-Remote $zip "$ApkDir/AutoAgent.zip"
  Ok "已上传（固定文件名，下载中心指向它）"

  Step "更新 downloads.json（win-console 条目）"
  $template = Need-File (Join-Path $v2 "server\site\downloads.json") "仓库里的站点清单模板"
  $text = [IO.File]::ReadAllText($template)
  $pattern = '(?s)("id":\s*"win-console".*?)(?="id":|\]\s*,\s*"_|$)'
  $m = [regex]::Match($text, $pattern)
  if (-not $m.Success) { throw "downloads.json 里找不到 win-console 条目" }
  $seg = $m.Value
  $size = ("{0:N1}" -f ((Get-Item $zip).Length / 1MB)) -replace ",", ""
  $seg2 = $seg -replace '"ver":\s*"v[0-9.]+"', "`"ver`": `"v$Version`""
  $seg2 = $seg2 -replace '("size":\s*")[^"]*(")', ('${1}' + $size + ' MB${2}')
  # 【地址必须固定】。build-portable.ps1 会把 url 写成带版本号的文件名，
  # 但上传时我们统一改名成 AutoAgent.zip（二维码、外部链接都指向它），
  # 这里强制纠正，免得仓库模板和线上对不上、下次发布指向一个不存在的文件。
  $seg2 = $seg2 -replace '("url":\s*")[^"]*(")', '${1}/exeApk/AutoAgent.zip${2}'
  $text = $text.Replace($seg, $seg2)
  $text = $text -replace '"updatedAt":\s*"[0-9-]+"', "`"updatedAt`": `"$(Get-Date -Format 'yyyy-MM-dd')`""
  $newManifest = Join-Path $stage "downloads.json"
  [IO.File]::WriteAllText($newManifest, ($text -replace "`r`n", "`n"), (New-Object System.Text.UTF8Encoding($false)))
  $null = [IO.File]::ReadAllText($newManifest) | ConvertFrom-Json
  Ok "清单已生成（本地 JSON 校验通过）"

  Run-Remote @("cp -a $Manifest $Manifest.bak-$(Get-Date -Format 'yyyyMMdd-HHmmss')") | Out-Null
  Copy-Remote $newManifest $Manifest
  Copy-Remote $newManifest $ManifestMirror

  Step "线上验证"
  $check = @"
echo -n '  manifest: '; curl -s -o /tmp/w.json -w '%{http_code} %{size_download}\n' https://$Domain/downloads.json
echo -n '  AutoAgent.zip: '; curl -sk -o /dev/null -w '%{http_code} %{size_download}\n' -r 0-1023 https://$Domain/exeApk/AutoAgent.zip
"@
  $result = Run-Remote @($check)
  $result | ForEach-Object { Say $_ }
  if (($result -join "`n") -notmatch "206") { Fail "线上 zip 取不到（见上）" }
}

# ---------- 入口 ----------
try {
  Say "仓库: $repo"
  Say "归档: $stage"
  switch ($Task) {
    "apk" { Publish-Apk }
    "apk-build-only" { $NoUpload = $true; Publish-Apk }
    "server" { Publish-Server }
    "portable" { Publish-Portable }
  }
} catch {
  Fail $_.Exception.Message
}

Write-Host ""
if ($script:failed) { Write-Host "===== 有步骤失败，见上面 [失败] =====" -ForegroundColor Red }
else { Write-Host "===== 完成 =====" -ForegroundColor Green }
if (-not $NoPause -and $env:AGOV_NOPAUSE -ne "1") { Write-Host "按任意键关闭…"; $null = $Host.UI.RawUI.ReadKey("NoEcho,IncludeKeyDown") }
if ($script:failed) { exit 1 } else { exit 0 }
