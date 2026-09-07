# 本地内核构建脚本。
#
# 和 aa.bat 编云控 agent 用的是同一套材料(NDK + OpenCV + libyolo/libppocr):
# 本模块 import 了 agent 的能力包,那些包是 cgo 的,所以链接参数必须一致。
#
# 用法:  powershell -ExecutionPolicy Bypass -File build.ps1 [-Abi x86_64|arm64-v8a]
param([string]$Abi = "x86_64")

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
$ndk  = "C:\Users\Public\android-ndk-r27c"
$tc   = "$ndk\toolchains\llvm\prebuilt\windows-x86_64\bin"
$ocv  = "C:/Users/Public/OpenCV-android-sdk/sdk/native"
$go   = "C:\Program Files\Go\bin\go.exe"

# ABI → (GOARCH, clang 前缀, 产物名)
$map = @{
  "x86_64"      = @("amd64", "x86_64-linux-android21",  "kernel-amd64.bin")
  "arm64-v8a"   = @("arm64",  "aarch64-linux-android21", "kernel-arm64.bin")
  # 32 位两档:老机型和一部分模拟器实例还在用(雷电就有 x86/Android 7 的配置)。
  # armeabi-v7a 必须钉 GOARM=7:NDK 的 v7a clang 只出 v7 指令,而 Go 的默认值随版本变,
  # 不一致的话编得过、上机 SIGILL(云控那边的注释里也记着这一条)。
  "x86"         = @("386",   "i686-linux-android21",    "kernel-386.bin")
  "armeabi-v7a" = @("arm",   "armv7a-linux-androideabi21", "kernel-arm.bin")
}
if (-not $map.ContainsKey($Abi)) { throw "不支持的 ABI: $Abi" }
$goarch, $cp, $out = $map[$Abi]

$libs = "$root\agent\resources\libs\$Abi"
foreach ($f in @("libyolo.so", "libppocr.so")) {
  if (-not (Test-Path "$libs\$f")) { throw "缺 $libs\$f(先用 agent\yolo\native\build.bat 之类编出来)" }
}
if (-not (Test-Path "$tc\$cp-clang.cmd")) { throw "缺 NDK clang: $tc\$cp-clang.cmd" }

# utils.dex:go:embed 不能引用模块外的路径,所以从 agent 拷进来。
# 【必须每次拷】dex 和二进制要配套,协议对不上的表现是"控件树拿不到"而两边日志都正常。
Copy-Item "$root\agent\resources\utils.dex" "$PSScriptRoot\resources\utils.dex" -Force

$env:CC = "$tc\$cp-clang.cmd"
$env:CXX = "$tc\$cp-clang++.cmd"
$env:CGO_ENABLED = "1"
$env:GOOS = "android"
$env:GOARCH = $goarch
# 32 位 ARM 钉死 v7(见上面 map 里的说明);其它架构必须清空,否则会被上一次调用污染。
$env:GOARM = if ($goarch -eq "arm") { "7" } else { $null }
$env:CGO_CPPFLAGS = "-I$ocv/jni/include"
$env:CGO_CXXFLAGS = "-I$ocv/jni/include -std=c++11"
# -lppocr 必须给:agent 的 ppocr 包总是 cgo 链接它,少了会 undefined ppocr_*
$env:CGO_LDFLAGS = "-L$ocv/libs/$Abi -lopencv_java4 -L$root/agent/resources/libs/$Abi -lyolo -lppocr -llog"

Write-Host "编译 $Abi -> $out ..."
# -checklinkname=0:依赖链里的 anet 用 //go:linkname 引了 net.zoneCache,Go 1.23+ 默认禁止。
# 这是 pion(WebRTC)在安卓上绕 netlink 限制的既有做法,云控那边也是这么编的。
# 【必须切到本模块目录】go build 用的是【当前工作目录】,而这个脚本常被别的脚本
# 调用(build-apk.ps1),那时 cwd 是调用方的目录 —— 会报 "cannot find main module"。
Push-Location $PSScriptRoot
try {
  & $go build -trimpath -ldflags "-s -w -checklinkname=0" -o $out .
} finally { Pop-Location }
if ($LASTEXITCODE -ne 0) { throw "编译失败" }
Write-Host "[OK] $PSScriptRoot\$out  $((Get-Item "$PSScriptRoot\$out").Length) 字节"
