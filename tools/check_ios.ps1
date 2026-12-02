param([string]$ToolchainRoot = 'D:/Program Files/OpenIDEA')
$ErrorActionPreference = 'Stop'
$sdk = "$ToolchainRoot/ios/sdk/iPhoneOS.sdk"
$bin = "$ToolchainRoot/android/ndk-r27c/toolchains/llvm/prebuilt/windows-x86_64/bin"
$env:GOOS='ios'
$env:GOARCH='arm64'
$env:CGO_ENABLED='1'
$env:CC = '"' + "$bin/clang.exe" + '" -target arm64-apple-ios13.0 -isysroot "'+$sdk+'" "-F'+$sdk+'/System/Library/SubFrameworks" "-F'+$sdk+'/System/Library/Frameworks/Accelerate.framework/Frameworks" -fblocks -Wno-deprecated-declarations'
$env:CXX = $env:CC.Replace('clang.exe','clang++.exe')
& "$PSScriptRoot/build_ios_imgui.ps1" -ToolchainRoot $ToolchainRoot
Push-Location "$PSScriptRoot/../ios/sdk"
try {
    $packages = go list ./... | Where-Object { $_ -notlike '*/examples/*' }
    if ($LASTEXITCODE) { throw "iOS package discovery failed" }
    go build @packages
    if ($LASTEXITCODE) { throw "iOS SDK compile failed ($LASTEXITCODE)" }
    $env:AR = "$bin/llvm-ar.exe"
    $out = [IO.Path]::GetFullPath("$PSScriptRoot/../out/ios")
    [IO.Directory]::CreateDirectory($out) | Out-Null
    & "$bin/clang.exe" -target arm64-apple-ios13 -isysroot $sdk -fblocks -c "$PSScriptRoot/../ios/runtime/main.m" -o "$out/main.o"
    if ($LASTEXITCODE) { throw "iOS launcher compile failed" }
    foreach ($example in 'display', 'avc', 'imgui') {
        $archive = if ($example -eq 'display') { "$out/script.a" } else { "$out/$example.a" }
        go -C "$PSScriptRoot/../ios/examples" build -ldflags ('-extar "' + $env:AR + '"') -buildmode=c-archive -o "$archive" "./ios-$example"
        if ($LASTEXITCODE) { throw "iOS Go archive failed" }
        $launcher = "$out/main.o"
        $extra = @()
        if ($example -eq 'imgui') {
            $launcher = "$out/imgui-main.o"
            & "$bin/clang.exe" -target arm64-apple-ios13 -isysroot $sdk "-F$sdk/System/Library/SubFrameworks" -fobjc-arc -fblocks -c "$PSScriptRoot/../ios/imgui/example_main.m" -o $launcher
            if ($LASTEXITCODE) { throw "ImGui example launcher compile failed" }
            $extra = @("$out/imgui/libagov_imgui.a",'-lc++','-framework','Metal','-framework','MetalKit')
        }
        & "$ToolchainRoot/ios/llvm/bin/ld64.lld.exe" -arch arm64 -platform_version ios 13.0 26.2 -syslibroot $sdk -o "$out/v3-$example" $launcher "$archive" @extra -framework ImageIO -lSystem -lobjc -framework Foundation -framework UIKit -framework CoreFoundation -framework CoreGraphics -framework QuartzCore -framework IOKit -framework Security -framework VideoToolbox -framework CoreVideo -framework CoreMedia -framework Accelerate -framework IOSurface -framework NetworkExtension
        if ($LASTEXITCODE) { throw "iOS executable link failed" }
        $symbols = & "$bin/llvm-nm.exe" "$out/v3-$example"
        if ($LASTEXITCODE) { throw "Cannot inspect iOS executable symbols" }
        if ($symbols -match 'OBJC_(META)?CLASS_\$_STKit$') {
            throw "v3-$example still contains the STKit Objective-C class"
        }
        # The standalone Metal example does not import the Go core package.
        if ($example -eq 'imgui') { continue }
        foreach ($symbol in '_AGInput', '_AGCopyScreenImage', '_AGH264Start') {
            if (!($symbols -match " T $symbol$")) {
                throw "v3-$example is missing native source implementation $symbol"
            }
        }
    }
} finally { Pop-Location }


