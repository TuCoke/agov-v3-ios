param(
    [switch]$Initialize,
    [switch]$SyncResources,
    [string]$ToolchainRoot = $env:AGOV_IOS_TOOLCHAIN_ROOT,
    [string]$BundleId = "dev.gomaton.ideproject",
    [string]$AppName = "AutoAgent Script",
    [string]$BindAddress
)
$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath $PSScriptRoot
function Check-Exit($action) { if ($LASTEXITCODE -ne 0) { throw "$action failed ($LASTEXITCODE)" } }
if (!(Get-Command python -ErrorAction SilentlyContinue)) { throw 'Install Python 3 and add python.exe to PATH.' }
if ($SyncResources) {
    & python "$PSScriptRoot/project-resources.py" serve $BindAddress
    Check-Exit 'Resource sync'
    return
}
if (!(Get-Command go -ErrorAction SilentlyContinue)) { throw 'Install Go 1.25 or newer and add go.exe to PATH.' }
$platformDir = $env:AGOV_V3_ROOT
if (!$platformDir) {
    $platformDir = Join-Path $PSScriptRoot '.agov/platform'
    if (!(Test-Path "$platformDir/tools/build_ios_app.ps1")) {
        $checkout = [IO.Path]::GetFullPath("$PSScriptRoot/../..")
        if (!(Test-Path "$checkout/sdk/go.mod")) { throw 'Use the complete Windows starter kit, or set AGOV_V3_ROOT to your v3 checkout.' }
        $parent = Split-Path $checkout
        if ((Test-Path "$parent/tools/build_ios_app.ps1") -and ((Split-Path $checkout -Leaf) -eq 'ios')) {
            $platformDir = $parent
        } else {
            New-Item -ItemType Directory -Force "$platformDir/tools" | Out-Null
            if (!(Test-Path "$platformDir/ios")) { New-Item -ItemType Junction -Path "$platformDir/ios" -Target $checkout | Out-Null }
        }
    }
    if ((Test-Path "$platformDir/ios" -PathType Container) -and ((Get-Item -LiteralPath "$platformDir/ios").Attributes -band [IO.FileAttributes]::ReparsePoint)) {
        foreach ($name in 'ios_toolchain','build_ios_app','build_ios_vision','build_ios_imgui','package_ios_vision') {
            Copy-Item -LiteralPath "$platformDir/ios/tools/$name.ps1" -Destination "$platformDir/tools/$name.ps1"
        }
    }
}
$platformDir = (Resolve-Path -LiteralPath $platformDir).Path
if (!$ToolchainRoot) {
    $ToolchainRoot = @("$PSScriptRoot/toolchains","$env:ProgramFiles/OpenIDEA",'D:/Program Files/OpenIDEA') |
        Where-Object { Test-Path "$_/ios/sdk/iPhoneOS.sdk" } | Select-Object -First 1
}
if (!$ToolchainRoot) { throw 'Install the Windows iPhoneOS SDK / LLVM toolchain, then pass -ToolchainRoot or set AGOV_IOS_TOOLCHAIN_ROOT.' }
. "$platformDir/tools/ios_toolchain.ps1"
foreach ($item in $sdk,$clang,$clangxx,$ar,$linker) {if (!(Test-Path -LiteralPath $item)) {throw "Missing toolchain component: $item"}}
if (!(Test-Path go.work)) { & go work init .; Check-Exit 'Go workspace' }
& go work edit "-replace=gomaton.dev/sdk=$platformDir/ios/sdk"; Check-Exit 'Configure SDK'
$ccValue = '"'+$clang+'" -target '+$triple+' -isysroot "'+$sdk+'" "-F'+$sdk+'/System/Library/SubFrameworks" "-F'+$sdk+'/System/Library/Frameworks/Accelerate.framework/Frameworks" -fblocks -Wno-deprecated-declarations'
$env:AGOV_EDITOR_CC=$ccValue
$env:AGOV_EDITOR_CXX=$ccValue.Replace($clang,$clangxx)
& python "$PSScriptRoot/project-resources.py" settings
Check-Exit 'Configure IDE'
if ($Initialize) { return }
$oldOS,$oldArch,$oldCGO = $env:GOOS,$env:GOARCH,$env:CGO_ENABLED
try {
    $env:GOOS='ios'; $env:GOARCH='arm64'; $env:CGO_ENABLED='1'
    $packages = @(& go list -deps .)
    Check-Exit 'Resolve project imports'
} finally {
    $env:GOOS=$oldOS; $env:GOARCH=$oldArch; $env:CGO_ENABLED=$oldCGO
}
if ('gomaton.dev/sdk/imgui' -in $packages -and !(Test-Path "$platformDir/out/ios/imgui/libagov_imgui.a")) {
    & "$platformDir/tools/build_ios_imgui.ps1" -ToolchainRoot $ToolchainRoot
}
foreach ($lib in 'opencv','ncnn') {
    $nn = ('gomaton.dev/sdk/ppocr' -in $packages) -or ('gomaton.dev/sdk/yolo' -in $packages)
    if ($lib -eq 'ncnn' -and !$nn) { continue }
    if ($lib -eq 'opencv' -and !$nn -and 'gomaton.dev/sdk/opencv' -notin $packages) { continue }
    $needed = if ($lib -eq 'opencv') { @('libagov_opencv.a') } else { @('libncnn.a','libagov_ppocr.a','libagov_yolo.a') }
    if ($needed | Where-Object { !(Test-Path "$platformDir/out/ios/vision/$_") }) {
        foreach ($tool in 'git','cmake','ninja') {if (!(Get-Command $tool -ErrorAction SilentlyContinue)){throw "Install $tool to build native libraries from source."}}
        & "$platformDir/tools/build_ios_vision.ps1" -ToolchainRoot $ToolchainRoot -Library $lib
    }
}
& python "$PSScriptRoot/project-resources.py" pack
Check-Exit 'Package resources'
& "$platformDir/tools/build_ios_app.ps1" -ToolchainRoot $ToolchainRoot -ProjectDir $PSScriptRoot -ProjectResources -BundleId $BundleId -AppName $AppName
Write-Output "IPA: $PSScriptRoot/build/ios/AGScript-unsigned.ipa"
