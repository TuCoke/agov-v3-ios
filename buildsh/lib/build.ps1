<#
统一构建入口 —— 所有 .bat 都调这个脚本。

设计原则:
  1. 这里只做"探测环境 + 转发参数 + 打结果"。真正的构建逻辑在各自的脚本里,
     不复制第二份(复制出来的第二份一定会和第一份跑偏)。
  2. 按需检查依赖:打服务端不需要 NDK,就别因为没装 NDK 报错。
  3. 失败要说清是哪一步、缺什么,并返回非 0,让 bat 能停在窗口上。
#>
param(
  [Parameter(Mandatory = $true)]
  [ValidateSet(
    "server-windows", "server-linux",
    "agent-arm64", "agent-x86",
    "console", "local-kernel",
    "magisk", "portable", "phone-installer",
    "all", "install-agent"
  )]
  [string]$Task,

  # 安卓内核版本(留空=UTC 时间)。只对 agent/local-kernel 生效。
  [string]$Version = $env:AGOV_VERSION,

  # 装到手机时用的设备 id(留空=从 adb 里挑第一台真机)
  [string]$DeviceID = "",

  # 结束时等按键(bat 用)。命令行调试可传 -NoPause。
  [switch]$NoPause
)

$ErrorActionPreference = "Stop"
$script:failed = $false

# ---------- 基础 ----------
$buildsh = $PSScriptRoot
$repo = (Resolve-Path (Join-Path $buildsh "..\..")).Path
$v2 = Join-Path $repo "v2"

function Say($text) { Write-Host $text }
function Step($text) { Write-Host ""; Write-Host "=== $text ===" -ForegroundColor Cyan }
function Ok($text) { Write-Host "  [OK] $text" -ForegroundColor Green }
function Warn($text) { Write-Host "  [注意] $text" -ForegroundColor Yellow }
function Fail($text) { Write-Host "  [失败] $text" -ForegroundColor Red; $script:failed = $true }

function Find-First($candidates, $what) {
  foreach ($c in $candidates) {
    if ($c -and (Test-Path $c)) { return (Resolve-Path $c).Path }
  }
  return $null
}

# ---------- 环境探测 ----------
function Resolve-Go {
  if ($env:GO_HOME) {
    $exe = Join-Path $env:GO_HOME "bin\go.exe"
    if (Test-Path $exe) { return $exe }
  }
  $cmd = Get-Command go -ErrorAction SilentlyContinue
  if ($cmd) { return $cmd.Source }
  return (Find-First @("C:\Program Files\Go\bin\go.exe", "C:\Go\bin\go.exe") "go")
}

function Resolve-Android {
  $ndk = Find-First @($env:ANDROID_NDK_HOME, "C:\Users\Public\android-ndk-r27c", "C:\Users\Public\android-ndk-r26d") "NDK"
  $ocv = Find-First @($env:OPENCV_ANDROID_HOME, "C:\Users\Public\OpenCV-android-sdk") "OpenCV"
  $sdk = Find-First @($env:ANDROID_SDK_ROOT, "C:\Users\Public\android-sdk", (Join-Path $env:LOCALAPPDATA "Android\Sdk")) "SDK"
  $jdk = Find-First @($env:JAVA_HOME, "C:\Users\Public\jdk17", "C:\Program Files\Java\jdk-17") "JDK"
  return @{ NDK = $ndk; OpenCV = $ocv; SDK = $sdk; JDK = $jdk }
}

# ---------- 任务实现 ----------
function Build-ServerWindows {
  Step "服务端 (Windows)"
  $go = Resolve-Go
  if (-not $go) { Fail "找不到 go.exe，请装 Go 1.25+ 或设 GO_HOME"; return }
  Ok "go: $go"
  $out = Join-Path $repo "dist-server\windows"
  New-Item -ItemType Directory -Force -Path $out | Out-Null
  $env:GOCACHE = Join-Path $env:TEMP "agov-build-cache"
  $env:GOTMPDIR = Join-Path $env:TEMP "agov-build-tmp"
  New-Item -ItemType Directory -Force -Path $env:GOCACHE, $env:GOTMPDIR | Out-Null
  Push-Location $v2
  try {
    foreach ($t in @(
        @{ p = "./server/cmd/server"; o = "autogov-server.exe" },
        @{ p = "./server/cmd/token"; o = "token.exe" },
        @{ p = "./server/cmd/dbinit"; o = "dbinit.exe" },
        @{ p = "./server/cmd/import"; o = "import-legacy.exe" },
        @{ p = "./server/cmd/tenant-import"; o = "tenant-import.exe" })) {
      $env:CGO_ENABLED = "0"; $env:GOOS = "windows"; $env:GOARCH = "amd64"
      & $go build -trimpath -ldflags "-s -w" -o (Join-Path $out $t.o) $t.p
      if ($LASTEXITCODE -ne 0) { Fail "编译 $($t.p) 失败"; return }
      Ok $t.o
    }
  } finally { Pop-Location }
  Ok "产物: $out"
}

function Build-ServerLinux {
  Step "服务端 (Linux amd64)"
  $go = Resolve-Go
  if (-not $go) { Fail "找不到 go.exe"; return }
  Ok "go: $go"
  $out = Join-Path $repo "dist-server\linux"
  New-Item -ItemType Directory -Force -Path $out | Out-Null
  $env:GOCACHE = Join-Path $env:TEMP "agov-build-cache"
  $env:GOTMPDIR = Join-Path $env:TEMP "agov-build-tmp"
  New-Item -ItemType Directory -Force -Path $env:GOCACHE, $env:GOTMPDIR | Out-Null
  Push-Location $v2
  try {
    foreach ($t in @(
        @{ p = "./server/cmd/server"; o = "autogov-server" },
        @{ p = "./server/cmd/token"; o = "token" },
        @{ p = "./server/cmd/dbinit"; o = "dbinit" },
        @{ p = "./server/cmd/import"; o = "import-legacy" },
        @{ p = "./server/cmd/tenant-import"; o = "tenant-import" })) {
      $env:CGO_ENABLED = "0"; $env:GOOS = "linux"; $env:GOARCH = "amd64"
      & $go build -trimpath -ldflags "-s -w -checklinkname=0" -o (Join-Path $out $t.o) $t.p
      if ($LASTEXITCODE -ne 0) { Fail "编译 $($t.p) 失败"; return }
      Ok $t.o
    }
  } finally { Pop-Location }
  Ok "产物: $out"
  Say "  发到服务器: scp $out\* root@<服务器>:/opt/autogo-server/"
}

function Invoke-V2Build([string]$target, [string]$abi, [string]$version) {
  $android = Resolve-Android
  $v2build = Join-Path $v2 "deploy\build\build.ps1"
  if (-not (Test-Path $v2build)) { Fail "找不到 $v2build"; return }
  $argList = @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", $v2build, "-Target", $target)
  if ($abi) { $argList += @("-Abi", $abi) }
  if ($version) { $argList += @("-Version", $version) }
  if ($android.NDK) { $argList += @("-NDK", $android.NDK) }
  if ($android.OpenCV) { $argList += @("-OpenCV", $android.OpenCV) }
  if ($android.SDK) { $argList += @("-SDK", $android.SDK) }
  if ($android.JDK) { $env:JAVA_HOME = $android.JDK }
  & powershell @argList
  if ($LASTEXITCODE -ne 0) { Fail "$target 构建失败"; return }
  Ok "$target 完成"
}

function Build-Agent([string]$abi) {
  Step "安卓 Agent ($abi)"
  $android = Resolve-Android
  foreach ($pair in @(@("NDK", $android.NDK), @("OpenCV", $android.OpenCV), @("SDK", $android.SDK), @("JDK", $android.JDK))) {
    if ($pair[1]) { Ok "$($pair[0]): $($pair[1])" } else { Warn "$($pair[0]) 没找到" }
  }
  if (-not $android.NDK -or -not $android.OpenCV -or -not $android.SDK) {
    Fail "打安卓必须要有 NDK / OpenCV / SDK 三件套，见 buildsh\README.md"
    return
  }
  Invoke-V2Build "agent" $abi $Version
  $dist = Join-Path $v2 "dist"
  if (Test-Path $dist) {
    Get-ChildItem $dist -File -Recurse -ErrorAction SilentlyContinue |
      Where-Object { $_.Name -like "*agent*" -or $_.Name -like "kernel-*" } |
      Select-Object -First 8 |
      ForEach-Object { Say ("  产物: " + $_.FullName) }
  }
}

function Build-Console {
  Step "控制台前端"
  Invoke-V2Build "console" "" ""
}

function Build-LocalKernel([string]$abi) {
  Step "本地内核 ($abi)"
  $android = Resolve-Android
  if (-not $android.NDK -or -not $android.OpenCV -or -not $android.SDK) {
    Fail "打安卓必须要有 NDK / OpenCV / SDK 三件套"; return
  }
  Invoke-V2Build "local-kernel" $abi $Version
}

function Run-Existing([string]$title, [string]$scriptRel, [string[]]$extra) {
  Step $title
  $full = Join-Path $repo $scriptRel
  if (-not (Test-Path $full)) { Fail "找不到 $scriptRel"; return }
  Ok "调用: $scriptRel"
  $argList = @("-NoProfile", "-ExecutionPolicy", "Bypass", "-File", $full)
  if ($extra) { $argList += $extra }
  Push-Location (Split-Path $full)
  try { & powershell @argList } finally { Pop-Location }
  if ($LASTEXITCODE -ne 0) { Fail "$title 失败" } else { Ok "$title 完成" }
}

function Install-Agent {
  Step "安装内核到手机（adb）"
  $adb = Find-First @(
    (Join-Path $env:LOCALAPPDATA "Android\Sdk\platform-tools\adb.exe"),
    "C:\Users\Public\android-sdk\platform-tools\adb.exe",
    "D:\leidian\LDPlayer4\adb.exe") "adb"
  if (-not $adb) { Fail "找不到 adb.exe"; return }
  Ok "adb: $adb"
  $lines = & $adb devices | Select-Object -Skip 1 | Where-Object { $_ -match '\sdevice$' }
  if (-not $lines) { Fail "没有插着的设备（adb devices 为空）"; return }
  $serial = if ($DeviceID) { $DeviceID } else { ($lines[0] -split "\s+")[0] }
  Ok "目标设备: $serial"

  $candidates = Get-ChildItem (Join-Path $v2 "dist") -File -Recurse -ErrorAction SilentlyContinue |
    Where-Object { $_.Name -match "agent" -and $_.Extension -in ".bin", "" } |
    Sort-Object LastWriteTime -Descending
  if (-not $candidates) { Fail "v2\dist 里没有 agent 产物，请先跑「打包-安卓Agent」"; return }
  $bin = $candidates[0].FullName
  Ok "内核: $bin"

  & $adb -s $serial push $bin /data/local/tmp/agent.bin
  if ($LASTEXITCODE -ne 0) { Fail "推送失败"; return }
  # 【必须连 .so 和模型一起推】布局规则是"内核所在目录就是根",agent 会在这个目录里
  # 加载 libopencv_java4/libyolo/libppocr 和两套模型。只推 agent.bin 的话,
  # 设备一起来就 CANNOT LINK EXECUTABLE: library "libopencv_java4.so" not found —— 起不来。
  # 这里用 arm64 的资源(装机脚本只装真机;模拟器请走 APK 壳或 debug 包)。
  $libs = Join-Path $v2 "device\android\resources\libs\arm64-v8a"
  $models = Join-Path $v2 "device\android\resources\models"
  if (Test-Path $libs) {
    & $adb -s $serial push "$libs\*.so" /data/local/tmp/ | Out-Null
    Ok "已推送 4 个 so"
  } else { Fail "缺 $libs" ; return }
  if (Test-Path $models) {
    & $adb -s $serial push "$models\yolo\yolov8n.bin"   /data/local/tmp/ | Out-Null
    & $adb -s $serial push "$models\yolo\yolov8n.param" /data/local/tmp/ | Out-Null
    & $adb -s $serial push "$models\ocr\det.bin"        /data/local/tmp/ocr_det.bin | Out-Null
    & $adb -s $serial push "$models\ocr\det.param"      /data/local/tmp/ocr_det.param | Out-Null
    & $adb -s $serial push "$models\ocr\rec.bin"        /data/local/tmp/ocr_rec.bin | Out-Null
    & $adb -s $serial push "$models\ocr\rec.param"      /data/local/tmp/ocr_rec.param | Out-Null
    Ok "已推送 OCR/YOLO 模型（模型名用 agent 硬编码的最终名）"
  } else { Fail "缺 $models" ; return }
  & $adb -s $serial shell "chmod 755 /data/local/tmp/agent.bin"
  Ok "已推送并授权。启动命令（需要 root）:"
  Say "  adb -s $serial shell su -c 'cd /data/local/tmp && LD_LIBRARY_PATH=/data/local/tmp nohup ./agent.bin -server ws://<服务端>/agent -token <卡密> -id <设备id> > agent.log 2>&1 &'"
}

# ---------- 分发 ----------
try {
  Say "仓库: $repo"
  switch ($Task) {
    "server-windows" { Build-ServerWindows }
    "server-linux" { Build-ServerLinux }
    "agent-arm64" { Build-Agent "arm64-v8a" }
    "agent-x86" { Build-Agent "x86_64" }
    "console" { Build-Console }
    "local-kernel" { Build-LocalKernel "arm64-v8a" }
    "magisk" { Run-Existing "Magisk/KernelSU 模块" "agentRom\pack-module.ps1" @() }
    "portable" { Run-Existing "便携客户端" "client-portable\build-portable.ps1" @() }
    "phone-installer" { Run-Existing "手机一键安装器" "deploy-phone\build-installer.ps1" @() }
    "install-agent" { Install-Agent }
    "all" {
      Build-ServerWindows
      Build-ServerLinux
      Build-Console
      Build-Agent "arm64-v8a"
      Build-LocalKernel "arm64-v8a"
    }
  }
} catch {
  Fail $_.Exception.Message
}

Write-Host ""
if ($script:failed) {
  Write-Host "===== 有步骤失败，见上面的 [失败] =====" -ForegroundColor Red
} else {
  Write-Host "===== 全部完成 =====" -ForegroundColor Green
}
if (-not $NoPause -and $env:AGOV_NOPAUSE -ne "1") { Write-Host "按任意键关闭…"; $null = $Host.UI.RawUI.ReadKey("NoEcho,IncludeKeyDown") }
if ($script:failed) { exit 1 } else { exit 0 }
