param(
    [ValidateSet('opencv','ncnn')][string]$Library,
    [string]$BuildRoot,
    [string]$ToolchainRoot = 'D:/Program Files/OpenIDEA'
)
$ErrorActionPreference = 'Stop'
$repo = (Resolve-Path "$PSScriptRoot/..").Path
$out = New-Item -Force -ItemType Directory "$repo/out/ios/vision"
. "$PSScriptRoot/ios_toolchain.ps1"
$build = "$BuildRoot/$Library-build"
if ($Library -eq 'opencv') {
    $inputs = @(Get-ChildItem "$build/lib/*.a","$build/3rdparty/lib/*.a" -File)
    foreach ($module in 'core','imgproc','imgcodecs') {
        if ("libopencv_$module.a" -notin $inputs.Name) { throw "Missing OpenCV $module archive" }
    }
    if ($IsMacOS) {
        & xcrun libtool -static -o "$out/libagov_opencv.a" @($inputs.FullName)
        if ($LASTEXITCODE) { throw 'Could not merge OpenCV and codec archives' }
        return
    }
    $stage = New-Item -Force -ItemType Directory "$build/agov-archive"
    Copy-Item -LiteralPath $inputs.FullName -Destination $stage
    Push-Location $stage
    try {
        $instructions = @('CREATE combined.a') + @($inputs | ForEach-Object { "ADDLIB $($_.Name)" }) + @('SAVE','END')
        $instructions | & $ar -M
        if ($LASTEXITCODE) { throw 'Could not merge OpenCV and codec archives' }
        Copy-Item combined.a "$out/libagov_opencv.a" -Force
    } finally { Pop-Location }
    return
}
$src = "$repo/ios/native/vision"
$flags = @('-target','arm64-apple-ios13.0','-isysroot',$sdk,'-std=c++17','-O2','-fPIC',
    "-I$BuildRoot/ncnn-src/src","-I$build/src","-I$repo/ios/sdk/opencv/include-ios")
foreach ($file in 'yolo.cpp','ppocrv5.cpp','ppocr_ios.mm') {
    & $clangxx @flags -c "$src/$file" -o "$build/$file.o"
    if ($LASTEXITCODE) { throw "Failed to compile $file" }
}
Copy-Item "$build/src/libncnn.a" "$out/libncnn.a" -Force
& $ar rcs "$out/libagov_yolo.a" "$build/yolo.cpp.o"
if ($LASTEXITCODE) { throw 'YOLO archive failed' }
& $ar rcs "$out/libagov_ppocr.a" "$build/ppocrv5.cpp.o" "$build/ppocr_ios.mm.o"
if ($LASTEXITCODE) { throw 'PPOCR archive failed' }
