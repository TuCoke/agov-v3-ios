# 所有路径均由当前脚本定位到 v2；不读取或修改旧版源码及其运行数据。
param(
  [ValidateSet("server", "agent", "local-kernel", "console")][string]$Target = "server",
  [ValidateSet("arm64-v8a", "x86_64", "x86", "armeabi-v7a")][string]$Abi = "arm64-v8a",
  [string]$NDK = $env:ANDROID_NDK_HOME,
  [string]$OpenCV = $env:OPENCV_ANDROID_HOME,
  [string]$SDK = $env:ANDROID_SDK_ROOT,
  [string]$BuildTools = "35.0.0",
  [string]$Platform = "android-34"
)
$ErrorActionPreference = "Stop"
$v2Root = (Resolve-Path (Join-Path $PSScriptRoot "../..")).Path
$nativeRoot = Join-Path $v2Root "device/android"
$outputRoot = Join-Path $v2Root "dist"
New-Item -ItemType Directory -Force -Path $outputRoot | Out-Null
$environmentNames = @("GOWORK", "CGO_ENABLED", "GOOS", "GOARCH", "GOARM", "CC", "CXX", "CGO_CPPFLAGS", "CGO_CXXFLAGS", "CGO_LDFLAGS")
$savedEnvironment = @{}
foreach ($name in $environmentNames) { $savedEnvironment[$name] = [Environment]::GetEnvironmentVariable($name, "Process") }
function Invoke-Checked([string]$Program, [string[]]$Arguments) {
  & $Program @Arguments
  if ($LASTEXITCODE -ne 0) { throw "执行失败: $Program，退出码 $LASTEXITCODE" }
}
try {
  $env:GOWORK = Join-Path $v2Root "go.work"
  Push-Location $v2Root
  if ($Target -eq "console") {
    Push-Location (Join-Path $v2Root "apps/console")
    try {
      Invoke-Checked "npm" @("ci")
      Invoke-Checked "npm" @("run", "build")
    } finally { Pop-Location }
    return
  }
  if ($Target -eq "server") {
    $env:CGO_ENABLED = "0"
    $env:GOOS = (& go env GOHOSTOS).Trim()
    $env:GOARCH = (& go env GOHOSTARCH).Trim()
    $serverFile = if ($env:GOOS -eq "windows") { "server.exe" } else { "server" }
    Invoke-Checked "go" @("build", "-mod=readonly", "-trimpath", "-o", (Join-Path $outputRoot $serverFile), "./server/cmd/server")
    return
  }
  if (-not $NDK -or -not $OpenCV -or -not $SDK) { throw "Android 构建需要 ANDROID_NDK_HOME、OPENCV_ANDROID_HOME、ANDROID_SDK_ROOT" }
  $abiTable = @{
    "arm64-v8a" = @("arm64", "aarch64-linux-android21", "arm64")
    "x86_64" = @("amd64", "x86_64-linux-android21", "amd64")
    "x86" = @("386", "i686-linux-android21", "386")
    "armeabi-v7a" = @("arm", "armv7a-linux-androideabi21", "arm")
  }
  $arch, $triple, $suffix = $abiTable[$Abi]
  $toolchain = Join-Path $NDK "toolchains/llvm/prebuilt/windows-x86_64/bin"
  $libs = Join-Path $nativeRoot "resources/libs/$Abi"
  $env:CC = Join-Path $toolchain "$triple-clang.cmd"
  $env:CXX = Join-Path $toolchain "$triple-clang++.cmd"
  foreach ($required in @($env:CC, $env:CXX, "$libs/libyolo.so", "$libs/libppocr.so", "$OpenCV/sdk/native/libs/$Abi/libopencv_java4.so")) {
    if (-not (Test-Path -LiteralPath $required -PathType Leaf)) { throw "缺少构建依赖: $required" }
  }
  # Java 桥在 v2 工作目录重新生成；不复用旧版 dex。
  $bridge = Join-Path $nativeRoot "bridge/java"
  $bridgeBuild = Join-Path $v2Root ("work/bridge-" + [guid]::NewGuid().ToString("N"))
  $classes = Join-Path $bridgeBuild "classes"
  New-Item -ItemType Directory -Force -Path $classes | Out-Null
  $androidJar = Join-Path $SDK "platforms/$Platform/android.jar"
  $d8 = Join-Path $SDK "build-tools/$BuildTools/d8.bat"
  if (-not (Test-Path -LiteralPath $androidJar) -or -not (Test-Path -LiteralPath $d8)) { throw "Android SDK 平台或 build-tools 不完整" }
  $javaSources = @(Get-ChildItem -LiteralPath $bridge -Filter *.java | ForEach-Object FullName)
  Invoke-Checked "javac" (@("-source", "8", "-target", "8", "-classpath", $androidJar, "-d", $classes) + $javaSources)
  $jarFile = Join-Path $bridgeBuild "bridge.jar"
  Invoke-Checked "jar" @("cf", $jarFile, "-C", $classes, ".")
  Invoke-Checked $d8 @("--lib", $androidJar, "--output", $bridgeBuild, $jarFile)
  foreach ($resource in @("device/android/resources", "agent/internal/app/resources", "apps/local-kernel/internal/app/resources")) {
    Copy-Item -LiteralPath (Join-Path $bridgeBuild "classes.dex") -Destination (Join-Path $v2Root "$resource/utils.dex") -Force
  }
  $env:CGO_ENABLED = "1"; $env:GOOS = "android"; $env:GOARCH = $arch
  $env:GOARM = if ($arch -eq "arm") { "7" } else { $null }
  $include = (Join-Path $OpenCV "sdk/native/jni/include").Replace("\", "/")
  $env:CGO_CPPFLAGS = "-I`"$include`""
  $env:CGO_CXXFLAGS = "-I`"$include`" -std=c++11"
  $opencvLibs = (Join-Path $OpenCV "sdk/native/libs/$Abi").Replace("\", "/")
  $env:CGO_LDFLAGS = "-L`"$opencvLibs`" -lopencv_java4 -L`"$($libs.Replace('\', '/'))`" -lyolo -lppocr -llog"
  $entry = if ($Target -eq "agent") { "./agent/cmd/agent" } else { "./apps/local-kernel/cmd/kernel" }
  $fileName = if ($Target -eq "agent") { "agent-$suffix.bin" } else { "kernel-$suffix.bin" }
  Invoke-Checked "go" @("build", "-mod=readonly", "-trimpath", "-ldflags", "-s -w -checklinkname=0", "-o", (Join-Path $outputRoot $fileName), $entry)
} finally {
  Pop-Location
  foreach ($name in $environmentNames) { [Environment]::SetEnvironmentVariable($name, $savedEnvironment[$name], "Process") }
}
