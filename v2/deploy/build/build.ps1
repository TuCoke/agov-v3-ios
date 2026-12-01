# 所有路径均由当前脚本定位到 v2；不读取或修改旧版源码及其运行数据。
param(
  [ValidateSet("server", "agent", "local-kernel", "console")][string]$Target = "server",
  [ValidateSet("arm64-v8a", "x86_64", "x86", "armeabi-v7a")][string]$Abi = "arm64-v8a",
  [string]$NDK = $env:ANDROID_NDK_HOME,
  [string]$OpenCV = $env:OPENCV_ANDROID_HOME,
  [string]$SDK = $env:ANDROID_SDK_ROOT,
  [string]$BuildTools = "35.0.0",
  [string]$Platform = "android-34",
  [ValidatePattern("^[0-9A-Za-z.+-]{1,96}$")][string]$Version = ([DateTime]::UtcNow.ToString("yyyyMMddHHmmss"))
)
$ErrorActionPreference = "Stop"
if ($Target -eq "agent") {
  if ($Version -match '^\d{8}(?:\d{4}(?:\d{2})?)?$') {
    $parsedReleaseTime = [DateTime]::MinValue
    $formats = [string[]]@("yyyyMMdd", "yyyyMMddHHmm", "yyyyMMddHHmmss")
    if (-not [DateTime]::TryParseExact($Version, $formats, [Globalization.CultureInfo]::InvariantCulture, [Globalization.DateTimeStyles]::None, [ref]$parsedReleaseTime)) { throw "内核时间版本无效" }
  } else {
    $number = '(?:0|[1-9][0-9]*)'
    $identifier = '(?:0|[1-9][0-9]*|[0-9]*[A-Za-z-][0-9A-Za-z-]*)'
    $versionPattern = '^v?' + $number + '\.' + $number + '\.' + $number + '(?:-' + $identifier + '(?:\.' + $identifier + ')*)?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$'
    if ($Version -notmatch $versionPattern) { throw "内核版本必须为有效时间版本或语义版本" }
  }
}

$v2Root = (Resolve-Path (Join-Path $PSScriptRoot "../..")).Path
$nativeRoot = Join-Path $v2Root "sdk"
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
  # Java 桥的【唯一源码】在 SDK 里(v2/sdk/utils),这里只做编译。
  # 以前这里另存了一份(bridge/java),于是 SDK 与实机 dex 长期分叉 ——
  # 关键帧 1 秒、三通道桥、UA 线程生命周期这些修复只进了实机那份,SDK 里没有。
  $bridge = Join-Path $v2Root "sdk/utils"
  $bridgeBuild = Join-Path $v2Root ("work/bridge-" + [guid]::NewGuid().ToString("N"))
  $classes = Join-Path $bridgeBuild "classes"
  New-Item -ItemType Directory -Force -Path $classes | Out-Null
  $androidJar = Join-Path $SDK "platforms/$Platform/android.jar"
  $d8 = Join-Path $SDK "build-tools/$BuildTools/d8.bat"
  if (-not (Test-Path -LiteralPath $androidJar) -or -not (Test-Path -LiteralPath $d8)) { throw "Android SDK 平台或 build-tools 不完整" }
  $rhino = Join-Path $bridge "rhino.jar"
  $javaSources = @(Get-ChildItem -LiteralPath $bridge -Filter *.java | ForEach-Object FullName)
  Invoke-Checked "javac" (@("-encoding", "UTF-8", "-source", "8", "-target", "8", "-classpath", "$androidJar;$rhino", "-d", $classes) + $javaSources)
  $jarFile = Join-Path $bridgeBuild "bridge.jar"
  Invoke-Checked "jar" @("cf", $jarFile, "-C", $classes, ".")
  Invoke-Checked $d8 @("--min-api", "24", "--lib", $androidJar, "--output", $bridgeBuild, $jarFile, $rhino)
  # 除三处 embed 目录外，SDK（v2/sdk）自己也要一份：它由 agent/ 整棵复制而来，
  # 里面的 assets_dex.go 同样 embed resources/utils.dex。少这一处，干净 clone 下
  # `go build ./sdk/...` 会直接报 "no matching files found"。
  foreach ($resource in @("sdk/resources", "agent/internal/app/resources", "apps/local-kernel/internal/app/resources", "sdk/script/internal/bridge")) {
    Copy-Item -LiteralPath (Join-Path $bridgeBuild "classes.dex") -Destination (Join-Path $v2Root "$resource/utils.dex") -Force
  }
  $env:CGO_ENABLED = "1"; $env:GOOS = "android"; $env:GOARCH = $arch
  $env:GOARM = if ($arch -eq "arm") { "7" } else { $null }
  $include = (Join-Path $OpenCV "sdk/native/jni/include").Replace("\", "/")
  $opencvLibs = (Join-Path $OpenCV "sdk/native/libs/$Abi").Replace("\", "/")
  # 【CGO 标志里不能有引号】。cgo 把 CGO_*FLAGS 拆成参数后原样写进
  # //go:cgo_ldflag 指令,带引号的 -L"C:/..." 会被当成非法指令,报
  #   usage: //go:cgo_ldflag "arg"
  # 这个错误跟 OpenCV 一点关系都没有,极难联想到这里。所以这里不加引号,
  # 并提前把"路径里有空格"这种没法表达的情况拦下来,给一句人话。
  foreach ($path in @($include, $opencvLibs, $libs)) {
    if ($path -match "\s") {
      throw "构建路径里有空格，cgo 标志无法正确表达: $path`n请把 NDK/OpenCV/仓库放到不含空格的路径下"
    }
  }
  $env:CGO_CPPFLAGS = "-I$include"
  $env:CGO_CXXFLAGS = "-I$include -std=c++11"
  $env:CGO_LDFLAGS = "-L$opencvLibs -lopencv_java4 -L$($libs.Replace('\', '/')) -lyolo -lppocr -llog"
  $entry = if ($Target -eq "agent") { "./agent/cmd/agent" } else { "./apps/local-kernel/cmd/kernel" }
  $fileName = if ($Target -eq "agent") { "agent-$suffix.bin" } else { "kernel-$suffix.bin" }
  $linkFlags = "-s -w -checklinkname=0"
  if ($Target -eq "agent") { $linkFlags += " -X autogov1/v2/agent/selfupdate.BuildVersion=$Version" }
  Invoke-Checked "go" @("build", "-mod=readonly", "-trimpath", "-ldflags", $linkFlags, "-o", (Join-Path $outputRoot $fileName), $entry)
  if ($Target -eq "agent") {
    # 保留安装器使用的文件名，同时输出服务端可直接识别的内核制品及摘要清单。
    $releaseFile = Join-Path $outputRoot "kernel-$Version-$arch.bin"
    if (Test-Path -LiteralPath $releaseFile) {
      $existingDigest = (Get-FileHash -Algorithm SHA256 -LiteralPath $releaseFile).Hash
      $builtDigest = (Get-FileHash -Algorithm SHA256 -LiteralPath (Join-Path $outputRoot $fileName)).Hash
      if ($existingDigest -ne $builtDigest) { throw "同一版本和架构已有不同内容的制品，请使用新版本号" }
    }
    Copy-Item -LiteralPath (Join-Path $outputRoot $fileName) -Destination $releaseFile -Force
    $hash = (Get-FileHash -Algorithm SHA256 -LiteralPath $releaseFile).Hash.ToLowerInvariant()
    $manifest = [ordered]@{ version=$Version; arch=$arch; abi=$Abi; sha256=$hash; size=(Get-Item -LiteralPath $releaseFile).Length; scope="agent.bin" }
    [IO.File]::WriteAllText("$releaseFile.manifest.json", ($manifest | ConvertTo-Json), [Text.UTF8Encoding]::new($false))
  }
} finally {
  Pop-Location
  foreach ($name in $environmentNames) { [Environment]::SetEnvironmentVariable($name, $savedEnvironment[$name], "Process") }
}
