# 构建 launcher APK：APK 壳 + libAutoGo.so（Go c-shared）+ JNI 入口

#

# 用法：powershell -File build-apk.ps1 [-Abi arm64-v8a]

# 产物：<temp>\launcher-build\AutoAgent-launcher.apk

# 依赖：Android SDK build-tools 34、platform android-34、JDK17、NDK、Go



param(

    [string]$ScriptBinary,

    [string]$PreviousScriptBinary,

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

$env:CC = '"{0}\bin\clang.exe" --target={1}' -f $Ndk, $tgt

$env:CXX = '"{0}\bin\clang++.exe" --target={1}' -f $Ndk, $tgt

$env:CGO_LDFLAGS = "-llog"

Push-Location (Join-Path $here "go")

try {

    & $Go build -buildmode=c-shared -o (Join-Path $out "libAutoGo.so") .

    if ($LASTEXITCODE) { throw "Go build failed ($LASTEXITCODE)" }

} finally {

    Pop-Location

}



# Both renderers compile the same Dear ImGui sources from the Android SDK.

$imgui = [IO.Path]::GetFullPath((Join-Path $here "../../../sdk/imgui/native/dearimgui"))

$native = Join-Path $here "native"

$imguiBackend = Join-Path $imgui "backends"

$imguiSources = @("imgui.cpp", "imgui_draw.cpp", "imgui_widgets.cpp", "imgui_tables.cpp") |

    ForEach-Object { Join-Path $imgui $_ }

& "$Ndk/bin/clang++.exe" "--target=$tgt" -std=c++17 -O2 -fPIC -shared -static-libstdc++ `

    -DIMGUI_IMPL_OPENGL_ES3 "-I$imgui" "-I$imguiBackend" @imguiSources `

    "$native/imgui_panel.cpp" "$imguiBackend/imgui_impl_opengl3.cpp" -lGLESv3 `

    -o (Join-Path $out "libagov_imgui.so")

if ($LASTEXITCODE) { throw "ImGui build failed ($LASTEXITCODE)" }



# 2) javac + d8

$cls = Join-Path $out "classes"

Remove-Item $cls -Recurse -Force -ErrorAction SilentlyContinue

New-Item -ItemType Directory -Force -Path $cls | Out-Null

$javaFiles = Get-ChildItem (Join-Path $here "src") -Recurse -Filter "*.java" | ForEach-Object { $_.FullName }

& javac -encoding UTF-8 -source 8 -target 8 -nowarn -classpath "$aj;$here\rhino.jar" -d $cls $javaFiles

if ($LASTEXITCODE) { throw "javac failed ($LASTEXITCODE)" }

& "$bt\d8.bat" --lib $aj --release --min-api 24 --output $out (Get-ChildItem $cls -Recurse -Filter "*.class" | ForEach-Object { $_.FullName }) (Join-Path $here "rhino.jar")

if ($LASTEXITCODE) { throw "d8 failed ($LASTEXITCODE)" }



# 3) aapt2 link + 打包

$base = Join-Path $out "base.apk"

Remove-Item $base -Force -ErrorAction SilentlyContinue

$resZip = Join-Path $out "res.zip"

& "$bt\aapt2.exe" compile --dir (Join-Path $here "res") -o $resZip

if ($LASTEXITCODE) { throw "aapt2 compile failed ($LASTEXITCODE)" }

& "$bt\aapt2.exe" link -I $aj --manifest (Join-Path $here "AndroidManifest.xml") --min-sdk-version 24 --target-sdk-version 27 -o $base $resZip

if ($LASTEXITCODE) { throw "aapt2 link failed ($LASTEXITCODE)" }

$add = Join-Path $out "add"

Remove-Item $add -Recurse -Force -ErrorAction SilentlyContinue

New-Item -ItemType Directory -Force -Path (Join-Path $add "lib\$Abi") | Out-Null

Copy-Item (Join-Path $out "classes.dex") $add -Force

Copy-Item (Join-Path $out "libAutoGo.so") (Join-Path $add "lib\$Abi\libAutoGo.so") -Force

Copy-Item (Join-Path $out "libagov_imgui.so") (Join-Path $add "lib\$Abi\libagov_imgui.so") -Force

$scriptRenderer = Join-Path $here '../../../sdk/imgui/native/build.ps1'

& $scriptRenderer -Ndk ([IO.Path]::GetFullPath((Join-Path $Ndk '../../../..'))) -Output (Join-Path $add 'lib') -Abi $Abi -StaticCpp



foreach ($script in @(

    @{Path = $ScriptBinary; Name = "libagov_script.so"},

    @{Path = $PreviousScriptBinary; Name = "libagov_script_previous.so"}

)) {

    if (!$script.Path) { continue }

    $elf = & "$Ndk/bin/llvm-readelf.exe" -h $script.Path

    $machine = switch ($Abi) {

        "arm64-v8a" { "AArch64" }

        "x86_64" { "Advanced Micro Devices X86-64" }

        "x86" { "Intel 80386" }

        default { throw "Unsupported ABI $Abi" }

    }

    if ($LASTEXITCODE -or !($elf -match "Machine:\s+$([regex]::Escape($machine))\s*$")) {

        throw "Script binary ABI does not match $Abi"

    }

    Copy-Item -LiteralPath $script.Path -Destination (Join-Path $add "lib/$Abi/$($script.Name)")

}

& jar uf $base -C $add classes.dex -C $add lib

if ($LASTEXITCODE) { throw "APK archive update failed ($LASTEXITCODE)" }



# 4) zipalign + 签名

$ks = Join-Path $out "launcher.jks"

if (-not (Test-Path $ks)) {

    & keytool -genkeypair -keystore $ks -alias launcher -storepass autogov123 -keypass autogov123 `

        -keyalg RSA -keysize 2048 -validity 3650 -dname "CN=AutoAgent, O=AutoGov, C=CN"

}

$aligned = Join-Path $out "aligned.apk"

& "$bt\zipalign.exe" -f 4 $base $aligned

if ($LASTEXITCODE) { throw "zipalign failed ($LASTEXITCODE)" }

$signed = Join-Path $out "AutoAgent-launcher.apk"

& "$bt\apksigner.bat" sign --ks $ks --ks-pass pass:autogov123 --key-pass pass:autogov123 --out $signed $aligned

if ($LASTEXITCODE) { throw "apksigner failed ($LASTEXITCODE)" }



Write-Host "OK: $signed"

