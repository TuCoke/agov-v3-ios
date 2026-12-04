$bin = "$ToolchainRoot/android/ndk-r27c/toolchains/llvm/prebuilt/windows-x86_64/bin"
$sdk = "$ToolchainRoot/ios/sdk/iPhoneOS.sdk"
$clang = "$bin/clang.exe"
$clangxx = "$bin/clang++.exe"
$ar = "$bin/llvm-ar.exe"
$ranlib = "$bin/llvm-ranlib.exe"
$linker = "$ToolchainRoot/ios/llvm/bin/ld64.lld.exe"
$sdkVersion = '26.2'
$sdkName = 'iphoneos'
$platform = 'ios'
$triple = 'arm64-apple-ios13.0'
if ($env:AGOV_IOS_SDK -eq 'iphonesimulator') {
    if (!$IsMacOS) { throw 'Simulator builds require Xcode' }
    $sdkName = 'iphonesimulator'
    $platform = 'ios-simulator'
    $triple += '-simulator'
}
if ($IsMacOS) {
    $sdk = xcrun --sdk $sdkName --show-sdk-path
    $sdkVersion = xcrun --sdk $sdkName --show-sdk-version
    $clang = xcrun --sdk $sdkName -f clang
    $clangxx = xcrun --sdk $sdkName -f clang++
    $linker = xcrun --sdk $sdkName -f ld
    $ar = xcrun -f ar
    $ranlib = xcrun -f ranlib
}
