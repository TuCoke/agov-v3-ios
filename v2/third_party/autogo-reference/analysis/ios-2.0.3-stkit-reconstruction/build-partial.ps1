param(
    [Parameter(Mandatory)][string]$OutputDirectory,
    [string]$OpenIdeaDirectory = 'D:\Program Files\OpenIDEA'
)
$ErrorActionPreference = 'Stop'
$bin = Join-Path $OpenIdeaDirectory 'android/ndk-r27c/toolchains/llvm/prebuilt/windows-x86_64/bin'
$sdk = Join-Path $OpenIdeaDirectory 'ios/sdk/iPhoneOS.sdk'
$out = New-Item -ItemType Directory -Force $OutputDirectory
$obj = Join-Path $out.FullName 'STKit.partial.o'
$archive = Join-Path $out.FullName 'libSTKit.partial.a'
& "$bin/clang.exe" -target arm64-apple-ios13 -isysroot $sdk "-F$sdk/System/Library/SubFrameworks" "-F$sdk/System/Library/Frameworks/Accelerate.framework/Frameworks" -O2 -fobjc-arc -Werror -Wno-incomplete-implementation -c "$PSScriptRoot/STKit.partial.m" -o $obj
if ($LASTEXITCODE) { throw "Objective-C compilation failed ($LASTEXITCODE)" }
& "$bin/llvm-ar.exe" rcs $archive $obj
if ($LASTEXITCODE) { throw "Archive creation failed ($LASTEXITCODE)" }
& "$bin/llvm-readobj.exe" --file-headers $obj
if ($LASTEXITCODE) { throw "Object verification failed ($LASTEXITCODE)" }
Write-Output $archive
