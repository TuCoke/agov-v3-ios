# 构建 launcher APK：APK 壳 + libAutoGo.so（Go c-shared）+ JNI 入口
#
# 用法：powershell -File build-apk.ps1 [-Abi arm64-v8a]
# 产物：<temp>\launcher-build\AutoAgent-launcher.apk
# 依赖：Android SDK build-tools 34、platform android-34、JDK17、NDK、Go

param(
    [string]$Abi = "arm64-v8a",
    [string]$Sdk = "C:\Users\Public\android-sdk",
    [string]$Jdk = "C:\Users\Public\jdk17",
    [string]$Ndk = "E:\Code\AutoAgentIDE-portable\toolchains\android\ndk\toolchains\llvm\prebuilt\windows-x86_64",
    [string]$Go = "E:\Code\AutoAgentIDE-portable\toolchains\go\bin\go.exe"
)

$ErrorActionPreference = "Stop"
$here = Split-Path -Parent $MyInvocation.MyCommand.Path
$out = Join-Path $env:TEMP "launcher-build"
New-Item -ItemType Directory -Force -Path $out | Out-Null
$aj = Join-Path $Sdk "platforms\android-34\android.jar"
$bt = Join-Path $Sdk "build-tools\34.0.0"

$env:PATH = "$Jdk\bin;$env:PATH"
$env:JAVA_HOME = $Jdk
$env:GOWORK = "off"

# 1) Go c-shared
$tgt = if ($Abi -eq "arm64-v8a") { "aarch64-linux-android24" } elseif ($Abi -eq "x86_64") { "x86_64-linux-android24" } else { "i686-linux-android24" }
$arch = if ($Abi -eq "arm64-v8a") { "arm64" } elseif ($Abi -eq "x86_64") { "amd64" } else { "386" }
$env:GOOS = "android"; $env:GOARCH = $arch; $env:CGO_ENABLED = "1"
$env:CC = "$Ndk\bin\clang.exe"; $env:CXX = "$Ndk\bin\clang++.exe"
$env:CGO_CFLAGS = "--target=$tgt --sysroot=$Ndk\sysroot"
$env:CGO_CPPFLAGS = $env:CGO_CFLAGS
$env:CGO_LDFLAGS = "--target=$tgt --sysroot=$Ndk\sysroot -llog"
Push-Location (Join-Path $here "go")
& $Go build -buildmode=c-shared -o (Join-Path $out "libAutoGo.so") .
Pop-Location

# 2) javac + d8
$cls = Join-Path $out "classes"
Remove-Item $cls -Recurse -Force -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force -Path $cls | Out-Null
$javaFiles = Get-ChildItem (Join-Path $here "src") -Recurse -Filter "*.java" | ForEach-Object { $_.FullName }
& javac -source 8 -target 8 -nowarn -classpath "$aj;$here\rhino.jar" -d $cls $javaFiles
& "$bt\d8.bat" --lib $aj --release --min-api 24 --output $out (Get-ChildItem $cls -Recurse -Filter "*.class" | ForEach-Object { $_.FullName }) (Join-Path $here "rhino.jar")

# 3) aapt2 link + 打包
$base = Join-Path $out "base.apk"
Remove-Item $base -Force -ErrorAction SilentlyContinue
$resZip = Join-Path $out "res.zip"
& "$bt\aapt2.exe" compile --dir (Join-Path $here "res") -o $resZip
& "$bt\aapt2.exe" link -I $aj --manifest (Join-Path $here "AndroidManifest.xml") --min-sdk-version 24 --target-sdk-version 27 -o $base $resZip
$add = Join-Path $out "add"
Remove-Item $add -Recurse -Force -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force -Path (Join-Path $add "lib\$Abi") | Out-Null
Copy-Item (Join-Path $out "classes.dex") $add -Force
Copy-Item (Join-Path $out "libAutoGo.so") (Join-Path $add "lib\$Abi\libAutoGo.so") -Force
Push-Location $add
& "D:\Program Files\7-Zip\7z.exe" a -tzip $base "classes.dex" "lib\$Abi\libAutoGo.so" | Out-Null
Pop-Location

# 4) zipalign + 签名
$ks = Join-Path $out "launcher.jks"
if (-not (Test-Path $ks)) {
    & keytool -genkeypair -keystore $ks -alias launcher -storepass autogov123 -keypass autogov123 `
        -keyalg RSA -keysize 2048 -validity 3650 -dname "CN=AutoAgent, O=AutoGov, C=CN"
}
$aligned = Join-Path $out "aligned.apk"
& "$bt\zipalign.exe" -f 4 $base $aligned
$signed = Join-Path $out "AutoAgent-launcher.apk"
& "$bt\apksigner.bat" sign --ks $ks --ks-pass pass:autogov123 --key-pass pass:autogov123 --out $signed $aligned

Write-Host "OK: $signed"
