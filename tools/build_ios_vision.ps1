param(
    [string]$ToolchainRoot = 'D:/Program Files/OpenIDEA',
    [string]$BuildRoot = "$PSScriptRoot/../out/ios",
    [string]$CMake = 'cmake',
    [string]$Ninja = 'ninja',
    [ValidateSet('opencv','ncnn')][string]$Library = 'opencv',
    [int]$Jobs = 4
)
$ErrorActionPreference = 'Stop'
$BuildRoot = [IO.Path]::GetFullPath($BuildRoot)
$source = "$BuildRoot/$Library-src"
$build = "$BuildRoot/$Library-build"
if ($Library -eq 'opencv') {
    $url = 'https://github.com/opencv/opencv.git'
    $tag = '4.10.0'
    $commit = '71d3237a093b60a27601c20e9ee6c3e52154e8b1'
} else {
    $url = 'https://github.com/Tencent/ncnn.git'
    $tag = '20260526'
    $commit = 'e54f7b1f88434e1d844ea0551b880a1cfb079ce1'
}
if (!(Test-Path "$source/.git")) {
    git clone --depth 1 --branch $tag $url $source
    if ($LASTEXITCODE) { throw "$Library download failed" }
}
$head = git -C $source rev-parse HEAD
if ($head -ne $commit) { throw "Unexpected $Library revision $head in $source" }
$bin = "$ToolchainRoot/android/ndk-r27c/toolchains/llvm/prebuilt/windows-x86_64/bin"
$sdk = "$ToolchainRoot/ios/sdk/iPhoneOS.sdk"
$ninjaPath = (Get-Command $Ninja).Source
$flags = @(
    '-G','Ninja',"-DCMAKE_MAKE_PROGRAM=$ninjaPath",'-DCMAKE_SYSTEM_NAME=Generic',
    '-DCMAKE_SYSTEM_PROCESSOR=aarch64','-DCMAKE_TRY_COMPILE_TARGET_TYPE=STATIC_LIBRARY',
    "-DCMAKE_C_COMPILER=$bin/clang.exe","-DCMAKE_CXX_COMPILER=$bin/clang++.exe",
    '-DCMAKE_C_COMPILER_TARGET=arm64-apple-ios13.0','-DCMAKE_CXX_COMPILER_TARGET=arm64-apple-ios13.0',
    "-DCMAKE_SYSROOT=$sdk","-DCMAKE_AR=$bin/llvm-ar.exe","-DCMAKE_RANLIB=$bin/llvm-ranlib.exe",
    '-DCMAKE_BUILD_TYPE=Release','-DBUILD_SHARED_LIBS=OFF'
)
if ($Library -eq 'opencv') {
    $target = 'opencv_imgcodecs'
    $flags += @('-DBUILD_LIST=core,imgproc,imgcodecs',
    '-DBUILD_TESTS=OFF','-DBUILD_PERF_TESTS=OFF','-DBUILD_EXAMPLES=OFF','-DBUILD_opencv_apps=OFF',
    '-DWITH_IPP=OFF','-DWITH_ITT=OFF','-DWITH_OPENCL=OFF','-DWITH_OPENEXR=OFF','-DWITH_JASPER=OFF',
    '-DWITH_TIFF=OFF','-DWITH_WEBP=OFF','-DWITH_OPENJPEG=OFF','-DWITH_LAPACK=OFF',
    '-DPNG_ARM_NEON=off','-DBUILD_JPEG=ON','-DBUILD_PNG=ON','-DBUILD_ZLIB=ON','-DWITH_JPEG=ON','-DWITH_PNG=ON'
)
} else {
    $target = 'ncnn'
    $flags += @('-DNCNN_VULKAN=OFF','-DNCNN_OPENMP=OFF','-DNCNN_BUILD_TOOLS=OFF',
        '-DNCNN_BUILD_EXAMPLES=OFF','-DNCNN_BUILD_BENCHMARK=OFF','-DNCNN_BUILD_TESTS=OFF')
}
& $CMake -S $source -B $build @flags
if ($LASTEXITCODE) { throw "$Library configuration failed" }
& $CMake --build $build --target $target --parallel $Jobs
if ($LASTEXITCODE) { throw "$Library iOS archive build failed" }
& "$PSScriptRoot/package_ios_vision.ps1" -Library $Library -BuildRoot $BuildRoot -ToolchainRoot $ToolchainRoot
