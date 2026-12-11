# Build, auto-bump version (+0.1), slim (Deflate .so + -only-used-so), zipalign, and sign AGOVCloud-Agent.apk
# 编译、自动递增版本号（每次 +0.1）、瘦身压缩、对齐并签名安卓云控底座 APK
param(
    [switch]$NoBump
)
$ErrorActionPreference = "Stop"

$repoRoot   = "E:\Code\agov-cloud"
$agentDir   = Join-Path $repoRoot "agent-android"
$outApk     = Join-Path $repoRoot "out\AGOVCloud-Agent.apk"
$verFile    = Join-Path $repoRoot "out\AGOVCloud-Agent.version"
$ks         = Join-Path $repoRoot "out\agov-agent.jks"
$hostDir    = "E:\Code\autogov-v4\android\apk-host"
$gradleFile = Join-Path $hostDir "app\build.gradle.kts"
$shellApk   = Join-Path $hostDir "app\build\outputs\apk\release\app-release-unsigned.apk"
$buildTools = "C:\Users\Public\android-sdk\build-tools\35.0.0"
$gradleBin  = "C:\Users\hb\.gradle\wrapper\dists\gradle-8.11.1-bin\bpt9gzteqjrbo1mjrsomdt32c\gradle-8.11.1\bin\gradle.bat"

$env:JAVA_HOME    = "E:\Code\autogov1-v3\jdk"
$env:ANDROID_HOME = "C:\Users\Public\android-sdk"
$env:PATH         = "$buildTools;E:\Code\autogov1-v3\jdk\bin;" + $env:PATH

# 0. Auto-bump versionCode (+1) and versionName (+0.1) in apk-host/app/build.gradle.kts
# 0. 自动递增 apk-host 版本号（versionCode +1，versionName +0.1，如 4.0 -> 4.1 -> 4.2），便于手机端一眼确认安装成功
$gradleText = Get-Content -Path $gradleFile -Raw -Encoding UTF8
$curCode = 1
if ($gradleText -match 'versionCode\s*=\s*(\d+)') {
    $curCode = [int]$Matches[1]
}
$curVer = 4.0
if ($gradleText -match 'versionName\s*=\s*"(\d+(?:\.\d+)?)(?:\.\d+)?"') {
    $curVer = [double]::Parse($Matches[1], [System.Globalization.CultureInfo]::InvariantCulture)
}
if (-not $NoBump) {
    $newCode = $curCode + 1
    $newVer  = [math]::Round($curVer + 0.1, 1).ToString("0.0", [System.Globalization.CultureInfo]::InvariantCulture)
    $gradleText = [regex]::Replace($gradleText, 'versionCode\s*=\s*\d+', "versionCode = $newCode", 1)
    $gradleText = [regex]::Replace($gradleText, 'versionName\s*=\s*"[^"]+"', "versionName = `"$newVer`"", 1)
    Set-Content -Path $gradleFile -Value $gradleText -Encoding UTF8 -NoNewline
} else {
    $newCode = $curCode
    $newVer  = $curVer.ToString("0.0", [System.Globalization.CultureInfo]::InvariantCulture)
}
Write-Output "=== APK VERSION: v$newVer (versionCode=$newCode) ==="

# 1. Rebuild host shell APK with the bumped versionName/versionCode
# 1. 重新编译带新版本号的宿主壳 APK
Set-Location $hostDir
& $gradleBin assembleRelease --offline
if ($LASTEXITCODE -ne 0) { throw "gradle assembleRelease failed" }

# 2. Build agent-android with -only-used-so (drops ~45MB of unused OCR/OpenCV/YOLO/ImGui libs)
# 2. 编译瘦身版 agent-android 并合入宿主壳
Set-Location $agentDir
& "E:\Code\autogov-v4\out\agov.exe" build -t apk -only-used-so -apk-shell $shellApk
if ($LASTEXITCODE -ne 0) { throw "agov build -t apk failed" }

$rawApk      = Join-Path $agentDir "build\agent-android.apk"
$deflatedApk = Join-Path $agentDir "build\agent-android.deflated.apk"
$alignedApk  = Join-Path $agentDir "build\agent-android.aligned.apk"

# 3. Repackage with Go archive/zip: Deflate for .so, strict zip.Store for resources.arsc (Android 11+ requirement)
if (Test-Path $deflatedApk) { Remove-Item -Force $deflatedApk }
& "C:\Program Files\Go\bin\go.exe" run (Join-Path $repoRoot "scripts\repack_apk.go") $rawApk $deflatedApk
if ($LASTEXITCODE -ne 0) { throw "repack_apk.go failed" }

# 4. zipalign (aligns resources.arsc on 4-byte boundary) + verify alignment + apksigner v1+v2+v3
& "$buildTools\zipalign.exe" -f -p 4 $deflatedApk $alignedApk
if ($LASTEXITCODE -ne 0) { throw "zipalign failed" }
& "$buildTools\zipalign.exe" -c -p 4 $alignedApk
if ($LASTEXITCODE -ne 0) { throw "zipalign verify failed" }

& "$buildTools\apksigner.bat" sign --v1-signing-enabled true --v2-signing-enabled true --v3-signing-enabled true --ks $ks --ks-pass "pass:agov2026" --out $outApk $alignedApk
if ($LASTEXITCODE -ne 0) { throw "apksigner sign failed" }

Remove-Item -Force $deflatedApk, $alignedApk -ErrorAction SilentlyContinue
Set-Content -Path $verFile -Value "v$newVer" -Encoding UTF8 -NoNewline

Write-Output "=== BUILT APK v$newVer (code=$newCode) ==="
Get-Item $outApk | Select-Object FullName, @{N='SizeMB';E={[math]::Round($_.Length/1MB,2)}}, LastWriteTime | Format-Table -AutoSize
& "$buildTools\apksigner.bat" verify --verbose $outApk
