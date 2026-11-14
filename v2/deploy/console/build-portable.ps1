# v2 便携包（Windows 控制台）打包脚本
#
# 【它解决什么问题】
# 之前 `deploy-phone/` 是手工拼的，结果和 `flash/payload.rs` 的约定对不上：
#   · adb 少了 `adb/` 这一层（要 tools/adb/adb.exe）
#   · 内核文件名不对（要 agent/agent.bin + agent-amd64.bin，而不是 kernel-*.bin）
#   · 少了 agent/resources/libs 与 models（payload.rs 判定"有料"要求 bin + libs 同时存在）
# 于是装机页直接报「安装包不完整」。这个脚本按 v2 的真实产物一次性装配：
#
#   1. 用 apps/android-local/build-apk.ps1 -Merge 出一个多架构 APK（真机 + 模拟器通吃）
#   2. 从 device/android/resources 取 libs / models（就是 sdk/resources 的同一份料）
#   3. 从 dist 取 agent-<suffix>.bin，按 payload.rs 的 ABI_TABLE 改名
#   4. 从 Android SDK platform-tools 取 adb（放进 tools/adb/）
#   5. 复用已编译的 Tauri exe，打成 zip
#   6. 解压到临时目录跑 --selfcheck，确认 abis 真的齐 —— 不是"我这能跑"就算数
#
# 用法：
#   powershell -ExecutionPolicy Bypass -File build-portable.ps1
#   powershell -ExecutionPolicy Bypass -File build-portable.ps1 -SkipApk      # 复用已打好的合并 APK
#   powershell -ExecutionPolicy Bypass -File build-portable.ps1 -Abi arm64-v8a

param(
  [string[]]$Abi = @("arm64-v8a", "x86_64"),
  [switch]$SkipApk,        # 不重打 APK，直接用 release 目录里已有的合并包
  [switch]$SkipKernel,     # 打 APK 时不重编内核（内核没改时省时间）
  [string]$OutDir = "",    # 默认 dist/AutoAgent云控台-便携版-<版本>-win-x64
  [string]$AdbDir = "D:\Program Files\AS_SDK\platform-tools"
)

$ErrorActionPreference = "Stop"
$v2 = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)   # deploy/console -> v2
$console = Join-Path $v2 "apps\console"
$exe = Join-Path $console "src-tauri\target\release\app.exe"

function Say($m) { Write-Host "  $m" }
function Step($m) { Write-Host "`n[$m]" -ForegroundColor Cyan }

# ---------- ABI 表：与 apps/console/src-tauri/src/flash/payload.rs 的 ABI_TABLE 保持一致 ----------
# 加架构时两处一起改：这里决定装进 payload 的文件名，payload.rs 决定运行时去找哪个名字。
$AbiTable = @{
  "arm64-v8a"   = "agent.bin"
  "x86_64"      = "agent-amd64.bin"
  "armeabi-v7a" = "agent-arm.bin"
  "x86"         = "agent-386.bin"
}
# agent 二进制在 dist 里的名字（deploy/android/install.ps1 也按这个找）
$AgentBin = @{
  "arm64-v8a"   = "agent-arm64.bin"
  "x86_64"      = "agent-amd64.bin"
  "armeabi-v7a" = "agent-arm.bin"
  "x86"         = "agent-386.bin"
}

$Abi = $Abi | ForEach-Object { $_ -split "[,; ]+" } | Where-Object { $_ }
foreach ($a in $Abi) {
  if (-not $AbiTable.ContainsKey($a)) { throw "不支持的 ABI: $a（只有 $($AbiTable.Keys -join ' / ')）" }
}

# 版本号从安卓 build.gradle 读（和 APK / 官网下载区同一个来源，不在这里写第二份）
$ver = "0.1.0"
$vm = Select-String -LiteralPath (Join-Path $v2 "apps\android-local\app\build.gradle") -Pattern 'versionName\s+"([^"]+)"' | Select-Object -First 1
if ($vm) { $ver = $vm.Matches[0].Groups[1].Value }
if (-not $OutDir) { $OutDir = Join-Path $v2 ("dist\AutoAgent云控台-便携版-" + $ver + "-win-x64") }

Step "目标"
Say ("版本 " + $ver)
Say ("架构 " + ($Abi -join ", "))
Say ("输出 " + $OutDir)

# ---------- 1. 多架构 APK ----------
$apkTag = $Abi -join "-"
$apk = Join-Path $v2 ("apps\android-local\app\build\outputs\apk\release\Gomaton-" + $ver + "-" + $apkTag + ".apk")
if ($SkipApk) {
  Step "复用已有 APK"
  if (-not (Test-Path $apk -PathType Leaf)) {
    throw "要复用但文件不在: $apk`n去掉 -SkipApk 重新打一次。"
  }
} else {
  Step "打多架构 APK（真机 + 模拟器通吃）"
  $apkArgs = @("-ExecutionPolicy", "Bypass", "-File", (Join-Path $v2 "apps\android-local\build-apk.ps1"), "-Merge", "-Abi", ($Abi -join ","))
  if ($SkipKernel) { $apkArgs += "-SkipKernel" }
  & powershell @apkArgs
  if ($LASTEXITCODE -ne 0) { throw "APK 打包失败（看上面 build-apk.ps1 的输出）" }
  if (-not (Test-Path $apk -PathType Leaf)) { throw "没看到合并包: $apk" }
}
Say ("app.apk  " + [math]::Round((Get-Item $apk).Length / 1MB, 1) + " MB")

# ---------- 2. 控制台 exe ----------
if (-not (Test-Path $exe -PathType Leaf)) {
  throw "缺控制台 exe: $exe`n先编一次: cd apps/console/src-tauri && npx tauri build --no-bundle"
}
Say ("exe       " + [math]::Round((Get-Item $exe).Length / 1MB, 1) + " MB")

# ---------- 3. 装配 payload ----------
Step "装配 payload"
$payload = Join-Path $OutDir "payload"
if (Test-Path $OutDir) { Remove-Item $OutDir -Recurse -Force }
New-Item -ItemType Directory -Force -Path $payload | Out-Null

Copy-Item $apk (Join-Path $payload "app.apk") -Force
Say "app.apk → payload/app.apk"

# adb：必须放 tools/adb/ 这一层（payload.rs 的 adb_rel()）
$adbDst = Join-Path $payload "tools\adb"
New-Item -ItemType Directory -Force -Path $adbDst | Out-Null
$adbSrc = Join-Path $AdbDir "adb.exe"
if (-not (Test-Path $adbSrc)) { throw "缺 adb: $adbSrc（用 -AdbDir 指到你的 platform-tools）" }
foreach ($f in @("adb.exe", "AdbWinApi.dll", "AdbWinUsbApi.dll")) {
  $p = Join-Path $AdbDir $f
  if (Test-Path $p) { Copy-Item $p (Join-Path $adbDst $f) -Force }
}
Say "adb → payload/tools/adb/"

# agent 内核 + 原生库 + 模型
$agentDst = Join-Path $payload "agent"
New-Item -ItemType Directory -Force -Path $agentDst | Out-Null
foreach ($a in $Abi) {
  $binSrc = Join-Path $v2 ("dist\" + $AgentBin[$a])
  if (-not (Test-Path $binSrc -PathType Leaf)) { throw "缺 agent 二进制: $binSrc（先编 agent）" }
  Copy-Item $binSrc (Join-Path $agentDst $AbiTable[$a]) -Force

  $libSrc = Join-Path $v2 ("device\android\resources\libs\" + $a)
  if (-not (Test-Path $libSrc -PathType Container)) { throw "缺原生库目录: $libSrc" }
  $libDst = Join-Path $payload ("agent\resources\libs\" + $a)
  New-Item -ItemType Directory -Force -Path $libDst | Out-Null
  foreach ($l in @("libyolo.so", "libopencv_java4.so", "libc++_shared.so", "libppocr.so")) {
    $p = Join-Path $libSrc $l
    if (-not (Test-Path $p)) { throw "缺原生库: $p" }
    Copy-Item $p (Join-Path $libDst $l) -Force
  }
  Say ("kernel  → payload/agent/" + $AbiTable[$a] + " + libs/" + $a)
}

$modelsSrc = Join-Path $v2 "device\android\resources\models"
Copy-Item $modelsSrc (Join-Path $agentDst "resources\models") -Recurse -Force
Say "models  → payload/agent/resources/models"

# 输入法（可选，缺了不影响装机，只是中文输入退回桥）
$ime = Join-Path $v2 "sdk\resources\ADBKeyboard.apk"
if (Test-Path $ime) { Copy-Item $ime (Join-Path $payload "ADBKeyboard.apk") -Force; Say "ADBKeyboard.apk → payload/" }

# ---------- 4. exe 与 zip ----------
Copy-Item $exe (Join-Path $OutDir "AutoAgent云控台.exe") -Force
Say "AutoAgent云控台.exe"

$zip = Join-Path $v2 ("dist\AutoAgent云控台-便携版-" + $ver + "-win-x64.zip")
if (Test-Path $zip) { Remove-Item $zip -Force }
# 【必须 Compress-Archive】用 tar -a 打出来的 zip，Windows 资源管理器会报"解压无效"（踩过）
Compress-Archive -Path (Join-Path $OutDir "*") -DestinationPath $zip -CompressionLevel Optimal
Say ("zip      " + [math]::Round((Get-Item $zip).Length / 1MB, 1) + " MB  →  " + $zip)

# ---------- 5. 自检：解压 + --selfcheck ----------
Step "自检（解压到临时目录跑 --selfcheck）"
$tmp = Join-Path $env:TEMP ("portable-check-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Force -Path $tmp | Out-Null
Expand-Archive -Path $zip -DestinationPath $tmp -Force
$runExe = Join-Path $tmp "AutoAgent云控台.exe"
if (-not (Test-Path $runExe)) { throw "解压后没找到 exe" }
$out = & $runExe --selfcheck 2>&1 | Out-String
Write-Host $out
foreach ($a in $Abi) {
  if ($out -notmatch [regex]::Escape($a)) { throw "自检里没有 $a —— 包还是不完整" }
}
if ($out -match "找不到|不完整") { throw "自检报告素材缺失，见上面输出" }
Remove-Item $tmp -Recurse -Force -ErrorAction SilentlyContinue

Write-Host ""
Write-Host "======================================================" -ForegroundColor Green
Write-Host "  便携包完成: $zip" -ForegroundColor Green
Write-Host ("  架构: " + ($Abi -join " + ") + "（真机 + 模拟器都能烧录）") -ForegroundColor Green
Write-Host "  下一步: 传到站点 /exeApk/ 并更新 server/site/downloads.json" -ForegroundColor Green
Write-Host "======================================================" -ForegroundColor Green
