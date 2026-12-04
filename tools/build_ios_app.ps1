param(
    [string]$ToolchainRoot = 'D:/Program Files/OpenIDEA',
    [string]$Archive,
    [string]$ProjectDir,
    [switch]$ProjectResources,
    [ValidatePattern('^[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+$')][string]$BundleId = "dev.gomaton.ideproject",
    [string]$AppName = "AutoAgent Script",
    [switch]$SuperviseScript,
    [switch]$DeviceProbe,
    [ValidatePattern('^group\.[a-zA-Z0-9.-]+$')][string]$AppGroup,
    [ValidateSet('host','client')][string]$DisplayRole='host'
)
$ErrorActionPreference = 'Stop'
. "$PSScriptRoot/ios_toolchain.ps1"
$src = "$PSScriptRoot/../ios/runtime/app"
$out = "$PSScriptRoot/../out/ios"
if ($DisplayRole -eq 'client' -and !$AppGroup) { throw 'Client packaging requires -AppGroup' }
if ($SuperviseScript -and $DisplayRole -eq 'client') { throw 'The local process supervisor requires the host role' }
$packageRoot = if ($SuperviseScript -and !$AppGroup) { "$out/supervised" } elseif ($AppGroup) { "$out/group-$DisplayRole" } else { $out }
if ($DeviceProbe) { $packageRoot = "$out/device-probe" }
if ($ProjectDir) {
    if ($Archive -or $DeviceProbe -or $AppGroup -or $SuperviseScript) { throw 'Project builds require a standalone application' }
    $ProjectDir = (Resolve-Path -LiteralPath $ProjectDir).Path
    $packageRoot = Join-Path $ProjectDir 'build/ios'
}
$app = "$packageRoot/Payload/AGScript.app"
New-Item -ItemType Directory -Force $app | Out-Null
if (!$Archive) {
    $Archive = [IO.Path]::GetFullPath("$packageRoot/app.a")
    $saved = @{}
    try {
        foreach ($name in 'GOOS','GOARCH','CGO_ENABLED','CC','CXX','PATH') { $saved[$name] = [Environment]::GetEnvironmentVariable($name) }
        $env:GOOS='ios'
        $env:GOARCH='arm64'
        $env:CGO_ENABLED='1'
        $env:CC = '"' + $clang + '" -target '+$triple+' -isysroot "'+$sdk+'" "-F'+$sdk+'/System/Library/SubFrameworks" "-F'+$sdk+'/System/Library/Frameworks/Accelerate.framework/Frameworks" -fblocks -Wno-deprecated-declarations'
        $env:CXX = $env:CC.Replace($clang,$clangxx)
        $testFlags = @()
        if ($DeviceProbe -or $sdkName -eq 'iphonesimulator') {
            $testFlags = @('-tags=sdkprobe','-cover','-covermode=atomic','-coverpkg=gomaton.dev/sdk/...')
        }
        $moduleDir = "$PSScriptRoot/../ios/examples"
        $package = "./ios-app"
        if ($ProjectDir) {
            $moduleDir = $ProjectDir
            $package = "."
        }
        $env:PATH = (Split-Path $ar) + [IO.Path]::PathSeparator + $env:PATH
        go -C $moduleDir build @testFlags -ldflags ("-extar="+[IO.Path]::GetFileName($ar)) -buildmode=c-archive -o $Archive $package
        if ($LASTEXITCODE) { throw 'Go App archive compilation failed' }
    } finally {
        foreach ($name in $saved.Keys) { [Environment]::SetEnvironmentVariable($name,$saved[$name]) }
    }
}
if (!(Test-Path -LiteralPath $Archive -PathType Leaf)) { throw "Missing script archive $Archive" }
$objects = foreach ($unit in 'main','display_host','session','uikit_bridge','frame_pipe','control_pipe','group_host','group_client','worker') {
    $object = "$packageRoot/script-app-$unit.o"
    $fixtureFlag = @()
    if ($DeviceProbe -or $sdkName -eq 'iphonesimulator') { $fixtureFlag = @('-DAGOV_SIM_FIXTURES') }
    if ($ProjectResources) { $fixtureFlag += "-DAGOV_PROJECT_RESOURCES" }
    if ($DeviceProbe) { $fixtureFlag += "-DAGOV_DEVICE_PROBE" }
    & $clang @fixtureFlag -target $triple -isysroot $sdk "-F$sdk/System/Library/SubFrameworks" "-I$src/../../sdk/internal/vdisplayhost" -fblocks -fobjc-arc -c "$src/$unit.m" -o $object
    if ($LASTEXITCODE) { throw "UIKit compilation failed for $unit" }
    $object
}
if ($DeviceProbe -or $sdkName -eq 'iphonesimulator') {
    $probe = "$out/simulator-console.o"
    & $clang -target $triple -isysroot $sdk "-F$sdk/System/Library/SubFrameworks" "-I$src/../../sdk/internal/vdisplayhost" -fobjc-arc -fblocks -c "$PSScriptRoot/../ios/ci/simulator/console.m" -o $probe
    if ($LASTEXITCODE) { throw 'Simulator console compilation failed' }
    $objects += $probe
}
$imguiLibs = @()
if (($ProjectDir -and (Test-Path "$out/imgui/libagov_imgui.a")) -or $DeviceProbe -or $sdkName -eq 'iphonesimulator') {
    $imguiLibs = "$out/imgui/libagov_imgui.a", '-framework','Metal','-framework','MetalKit','-framework','AVFoundation'
}
$visionDir = "$out/vision"
$visionLibs = @('libagov_ppocr.a','libagov_yolo.a','libncnn.a','libagov_opencv.a') | ForEach-Object { "$visionDir/$_" } | Where-Object { Test-Path -LiteralPath $_ }
if ($IsMacOS) {
    $linker = $clangxx
    $linkFlags = @('-target', $triple, '-isysroot', $sdk, '-Wl,-export_dynamic')
} else {
    $linkFlags = @('-export_dynamic','-arch','arm64','-platform_version',$platform,'13.0',$sdkVersion,'-syslibroot',$sdk)
}
& $linker @linkFlags -o "$app/AGScript" @objects $Archive @visionLibs @imguiLibs -lc++ -framework JavaScriptCore -framework ImageIO -lSystem -lobjc -framework Foundation -framework UIKit -framework CoreFoundation -framework CoreGraphics -framework QuartzCore -framework IOKit -framework Security -framework VideoToolbox -framework CoreVideo -framework CoreMedia -framework Accelerate -framework IOSurface -framework NetworkExtension
if ($LASTEXITCODE) { throw 'UIKit launcher link failed' }
Copy-Item -LiteralPath "$src/Info.plist" -Destination "$app/Info.plist"
@'
import pathlib
import os
import hashlib
import plistlib
import struct
import sys
import zipfile

root = pathlib.Path(sys.argv[1])
group, role = sys.argv[2:4]
plist = root / 'Payload/AGScript.app/Info.plist'
info = plistlib.loads(plist.read_bytes())
# Version 0.1 (build 1) was the last package before automatic versioning.
if os.environ.get('AGOV_IOS_BUILD_NUMBER'):
    number = int(os.environ['AGOV_IOS_BUILD_NUMBER'])
else:
    import sqlite3
    state = pathlib.Path.home() / '.agov'
    state.mkdir(exist_ok=True)
    with sqlite3.connect(state / 'ios-builds.sqlite3', timeout=30) as db:
        db.execute('BEGIN IMMEDIATE')
        db.execute('CREATE TABLE IF NOT EXISTS sequence (id INTEGER PRIMARY KEY, number INTEGER NOT NULL)')
        db.execute('INSERT OR IGNORE INTO sequence VALUES (1,1)')
        db.execute('UPDATE sequence SET number=number+1 WHERE id=1')
        number = db.execute('SELECT number FROM sequence WHERE id=1').fetchone()[0]
if number < 2:
    raise SystemExit('Invalid iOS build number')
version = f'{number // 10}.{number % 10}'
info.update(CFBundleShortVersionString=version, CFBundleVersion=str(number))
if sys.argv[6] == 'True':
    info.update(CFBundleIdentifier=sys.argv[7], CFBundleDisplayName=sys.argv[8])
if os.environ.get('AGOV_IOS_SDK') == 'iphonesimulator':
    info['CFBundleSupportedPlatforms'] = ['iPhoneSimulator']
if group != '-':
    if role == 'client':
        info['CFBundleIdentifier'] += '.client'
    info.update(AGDisplayGroup=group, AGDisplayRole=role)
    (root / 'app-group.entitlements').write_bytes(plistlib.dumps({'com.apple.security.application-groups':[group]}))
if sys.argv[5] == 'True':
    info['AGSuperviseScript'] = True
if sys.argv[9] == 'True':
    info["NSLocalNetworkUsageDescription"] = "Sync the selected project resources from your development computer."
plist.write_bytes(plistlib.dumps(info))
import shutil
models = pathlib.Path(sys.argv[4])
members = [('AGScript',0o100755),('Info.plist',0o100644)]
if sys.argv[9] == 'True':
    shutil.copyfile(root/'project.rc', root/'Payload/AGScript.app/project.rc')
    members.append(('project.rc',0o100644))
for folder in ('ocr', 'ocr-v2'):
    files = ['det.param','det.bin','rec.param','rec.bin']
    if folder == 'ocr-v2':
        files.append('ppocr_keys_v1.txt')
    for name in files:
        src = models / folder / name
        if not src.is_file() or not src.stat().st_size:
            raise SystemExit(f'Missing OCR resource: {src}')
        member = f'models/{folder}/{name}'
        dest = root / 'Payload/AGScript.app' / member
        dest.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(src, dest)
        members.append((member,0o100644))
with zipfile.ZipFile(root / 'AGScript-unsigned.ipa.tmp', 'w') as archive:
    for name, mode in members:
        path = 'Payload/AGScript.app/' + name
        info = zipfile.ZipInfo(path)
        info.create_system = 3
        info.external_attr = mode << 16
        archive.writestr(info, (root / path).read_bytes(), zipfile.ZIP_DEFLATED)
with zipfile.ZipFile(root/'AGScript-unsigned.ipa.tmp') as archive:
    prefix = 'Payload/AGScript.app/'
    packaged = plistlib.loads(archive.read(prefix+'Info.plist'))
    if (packaged['CFBundleShortVersionString'], packaged['CFBundleVersion']) != (version,str(number)):
        raise SystemExit('IPA version mismatch')
    executable = archive.read(prefix + 'AGScript')
    if struct.unpack_from('<II', executable) != (0xfeedfacf, 0x0100000c):
        raise SystemExit('Expected an arm64 Mach-O executable')
    for member, _ in members:
        if member.startswith('models/'):
            expected = hashlib.sha256((models / member[7:]).read_bytes()).digest()
            if hashlib.sha256(archive.read(prefix + member)).digest() != expected:
                raise SystemExit(f'OCR resource checksum mismatch: {member}')
(root/'AGScript-unsigned.ipa.tmp').replace(root/'AGScript-unsigned.ipa')
print(f'Packaged {version} (build {number})')
'@ | python - (Resolve-Path $packageRoot).Path $(if ($AppGroup) { $AppGroup } else { '-' }) $DisplayRole "$PSScriptRoot/../ios/resources/models" $SuperviseScript.IsPresent.ToString() ([bool]$ProjectDir).ToString() $BundleId $AppName $ProjectResources.IsPresent.ToString()
if ($LASTEXITCODE) { throw 'IPA packaging failed' }
