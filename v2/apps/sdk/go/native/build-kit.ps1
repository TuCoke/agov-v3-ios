# 编 libagovkit.so(SDK 闭源原生库)→ 随 SDK 发二进制。
# 内容:kit_color.c(找色)+ inject.c(注入)+ match.cpp(OpenCV 模板找图)。
# 输出到 testdemoSDK 的 resources/libs/<abi>/(样板工程),真实产品由 agov 内嵌分发。
# 用法:powershell -File build-kit.ps1 [-Abi arm64-v8a|x86_64|x86] [-All]
param([string]$Abi = "arm64-v8a", [switch]$All)
$ErrorActionPreference = "Stop"
$Here = Split-Path -Parent $MyInvocation.MyCommand.Path
$Repo = (Resolve-Path (Join-Path $Here "..\..\..\..")).Path
$NDK = "C:\Users\Public\android-ndk-r27c"
$OCV = "C:\Users\Public\OpenCV-android-sdk\sdk\native"
$TC = "$NDK\toolchains\llvm\prebuilt\windows-x86_64\bin"
$OutRoot = Join-Path $Here "..\..\examples\resources\libs"

$abis = if ($All) { @("arm64-v8a", "x86_64", "x86") } else { @($Abi) }
foreach ($abi in $abis) {
    switch ($abi) {
        "arm64-v8a" { $triple = "aarch64-linux-android21" }
        "x86_64"    { $triple = "x86_64-linux-android21" }
        "x86"       { $triple = "i686-linux-android21" }
        default     { throw "unknown abi $abi" }
    }
    $cc = "$TC\$triple-clang.cmd"
    $cxx = "$TC\$triple-clang++.cmd"
    $out = Join-Path $OutRoot $abi
    New-Item -ItemType Directory -Force $out | Out-Null
    $so = Join-Path $out "libagovkit.so"
    Write-Host "== libagovkit.so [$abi] ..."
    # 一步编译+链接:C 与 C++ 混编,链 OpenCV(match.cpp 需要)与 log。
    & $cxx `
        "-shared" "-fPIC" "-O2" "-s" `
        "-I$Here" "-I$OCV/jni/include" "-std=c++11" `
        "$Here\kit_color.c" "$Here\inject.c" "$Here\match.cpp" `
        "-L$OCV/libs/$abi" "-lopencv_java4" "-llog" `
        "-o" "$so"
    if ($LASTEXITCODE -ne 0) { throw "build failed ($abi)" }
    $sz = (Get-Item $so).Length
    Write-Host ("   -> {0} ({1:N2} MB)" -f $so, ($sz / 1MB))
}
