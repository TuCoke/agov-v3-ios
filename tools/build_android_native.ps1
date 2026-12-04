param(
    [Parameter(Mandatory)] [string] $Ndk,
    [Parameter(Mandatory)] [string] $Ncnn,
    [string[]] $OpenCvInclude = @("$PSScriptRoot/../android/sdk/opencv/include"),
    [Parameter(Mandatory)] [string] $OpenCvLibs,
    [Parameter(Mandatory)] [string] $Output,
    [ValidateSet('arm64-v8a', 'x86_64', 'x86')] [string[]] $Abi = @('arm64-v8a')
)
$ErrorActionPreference = 'Stop'
$targets = @{
    'arm64-v8a' = 'aarch64-linux-android24'
    'x86_64' = 'x86_64-linux-android24'
    'x86' = 'i686-linux-android24'
}
$toolBin = Join-Path $Ndk 'toolchains/llvm/prebuilt/windows-x86_64/bin'
$yolo = Join-Path $PSScriptRoot '../android/native/yolo/yolo.cpp'
$ocr = Join-Path $PSScriptRoot '../android/native/ppocr'
$omp = Join-Path $ocr 'simpleomp.cpp'
$versions = @{
    yolo = 'global: yolo_*;'
    ppocr = 'global: ppocr_*;'
}

foreach ($targetAbi in $Abi) {
    $compiler = Join-Path $toolBin ($targets[$targetAbi] + '-clang++.cmd')
    $ncnnAbi = Join-Path $Ncnn $targetAbi
    $archive = Join-Path $ncnnAbi 'lib/libncnn.a'
    $cv = Join-Path (Join-Path $OpenCvLibs $targetAbi) 'libopencv_java4.so'
    $triple = $targets[$targetAbi] -replace '24$', ''
    $cpp = Join-Path $Ndk "toolchains/llvm/prebuilt/windows-x86_64/sysroot/usr/lib/$triple/libc++_shared.so"
    foreach ($inputPath in @($compiler, $archive, $cv, $cpp) + $OpenCvInclude) {
        if (-not (Test-Path -LiteralPath $inputPath)) { throw "Missing build input $inputPath" }
    }
    $dest = Join-Path $Output $targetAbi
    New-Item -ItemType Directory -Path $dest -Force | Out-Null
    $stage = Join-Path $dest ('.native-' + [guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $stage | Out-Null
    try {
        foreach ($name in @('yolo', 'ppocr')) {
            $soname = "lib$name.so"
            $map = Join-Path $stage "$name.map"
            "{ $($versions[$name]) local: *; };" | Set-Content -LiteralPath $map -Encoding ascii
            $common = @('-shared', '-fPIC', '-O2', '-std=c++11', "-I$ncnnAbi/include/ncnn")
            $source = @($yolo)
            $extra = @('-fno-rtti')
            if ($name -eq 'ppocr') {
                $source = @((Join-Path $ocr 'ppocrv5.cpp'), (Join-Path $ocr 'ppocr_c.cpp'))
                $extra = @(foreach ($headerDir in $OpenCvInclude) { "-I$headerDir" }) + @($cv)
            }
            $link = @("-Wl,--version-script=$map", "-Wl,-soname,$soname", '-Wl,--no-undefined', '-Wl,-z,max-page-size=16384', '-Wl,-z,common-page-size=16384', '-llog', '-landroid')
            & $compiler @common @source $omp $archive @extra @link '-o' (Join-Path $stage $soname)
            if ($LASTEXITCODE -ne 0) { throw "$targetAbi $name build failed with exit code $LASTEXITCODE" }
        }
        foreach ($name in @('libyolo.so', 'libppocr.so')) {
            Move-Item -LiteralPath (Join-Path $stage $name) -Destination (Join-Path $dest $name) -Force
        }
        foreach ($dependency in @($cv, $cpp)) {
            $installed = Join-Path $dest (Split-Path $dependency -Leaf)
            if ([IO.Path]::GetFullPath($installed) -ne [IO.Path]::GetFullPath($dependency)) {
                Copy-Item -LiteralPath $dependency -Destination $installed -Force
            }
        }
    } finally {
        foreach ($name in @('yolo.map', 'ppocr.map', 'libyolo.so', 'libppocr.so')) {
            $file = Join-Path $stage $name
            if (Test-Path -LiteralPath $file) { Remove-Item -LiteralPath $file -Force }
        }
        Remove-Item -LiteralPath $stage
    }
}

# The Go ImGui bindings link against the renderer for each target ABI.
& (Join-Path $PSScriptRoot "../android/native/imgui/build.ps1") -Ndk $Ndk -Output $Output -Abi $Abi
