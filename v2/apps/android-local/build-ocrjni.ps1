# 编 libocrjni.so —— APK 里用 PaddleOCR 的 JNI 桥。
#
# 【为什么不走 AGP 的 externalNativeBuild】那条路要 SDK 里的 cmake,这台机器没装;
# 而内核/agent 本来就是直接用 NDK clang 编的,保持一致,少一个依赖。
#
# 产物直接落到 app/src/main/jniLibs/<abi>/,gradle 打包时会自动带进 APK。
param([string[]]$Abi = @("arm64-v8a"))

$ErrorActionPreference = "Stop"
$ndk  = "C:\Users\Public\android-ndk-r27c"
$tc   = "$ndk\toolchains\llvm\prebuilt\windows-x86_64\bin"
$root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
$src  = Join-Path $PSScriptRoot "app\src\main\cpp\ocr_jni.cpp"

# NDK 的三元组和 ABI 名字对不上,单独列一张表。api 24 = 和 app 的 minSdk 一致。
$TRIPLE = @{ "arm64-v8a" = "aarch64-linux-android24"; "x86_64" = "x86_64-linux-android24" }

if (-not (Test-Path $tc)) { throw "缺 NDK: $ndk" }

foreach ($a in $Abi) {
  if (-not $TRIPLE.ContainsKey($a)) { throw "不支持的 ABI: $a" }
  $libs = Join-Path $root "device\android\resources\libs\$a"
  if (-not (Test-Path (Join-Path $libs "libppocr.so"))) { throw "缺 libppocr.so: $libs" }

  $out = Join-Path $PSScriptRoot "app\src\main\jniLibs\$a"
  New-Item -ItemType Directory -Force -Path $out | Out-Null

  # 【NDK 没有裸 clang++,只有带三元组+API 级别前缀的包装脚本】
  # 比如 aarch64-linux-android24-clang++.cmd —— 目标平台已经烧在名字里,不用再 --target。
  $cc = Join-Path $tc ($TRIPLE[$a] + "-clang++.cmd")
  if (-not (Test-Path $cc)) { throw "缺 NDK clang: $cc" }

  Write-Host "[编] $a  ($(Split-Path -Leaf $cc))"
  # 【不链 libppocr,运行时 dlopen】它没有 SONAME,链接进来之后 APK 里的
  # libocrjni 会按名字找不到它(dlopen failed: library "libppocr.so" not found),
  # 真机实测就是这么炸的 —— 详见 ocr_jni.cpp 里那段注释。所以这里只要 -ldl。
  & $cc -O2 -fPIC -shared `
      -o (Join-Path $out "libocrjni.so") $src `
      -ljnigraphics -llog -ldl
  if ($LASTEXITCODE -ne 0) { throw "编译失败: $a" }

  $f = Get-Item (Join-Path $out "libocrjni.so")
  Write-Host ("  -> {0}  {1} KB" -f $f.FullName, [math]::Round($f.Length/1KB))
}
Write-Host "完成。gradle 打包时会自动把 jniLibs 带进 APK。"
