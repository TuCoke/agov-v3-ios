$bin = "$ToolchainRoot/android/ndk-r27c/toolchains/llvm/prebuilt/windows-x86_64/bin"
$sdk = "$ToolchainRoot/ios/sdk/iPhoneOS.sdk"
$clang = "$bin/clang.exe"
$clangxx = "$bin/clang++.exe"
$ar = "$bin/llvm-ar.exe"
$ranlib = "$bin/llvm-ranlib.exe"
$linker = "$ToolchainRoot/ios/llvm/bin/ld64.lld.exe"
$sdkVersion = '26.2'
if ($IsMacOS) {
    $sdk = xcrun --sdk iphoneos --show-sdk-path
    $sdkVersion = xcrun --sdk iphoneos --show-sdk-version
    $clang = xcrun --sdk iphoneos -f clang
    $clangxx = xcrun --sdk iphoneos -f clang++
    $linker = xcrun --sdk iphoneos -f ld
    $ar = xcrun -f ar
    $ranlib = xcrun -f ranlib
}
