# build-flasher.ps1 —— 我们(开发机)跑:编三档固件 + 收集 bin,组成可发的 flasher/ 文件夹
# ---------------------------------------------------------------------------
# 前置:本机装了 PlatformIO(pio 命令可用),平台/框架已下过(两个工程之前能编)。
# 产物:flasher/firmware/{otg_touch,ble_touch,ble_mouse}/{bootloader,partitions,boot_app0,firmware}.bin
#       + flasher/esptool.exe(从 platformio 包里找一个独立 exe 拷过来)
# 用户拿到的 flasher/ 文件夹就能填 config.txt + 双击烧录,不需要任何编译环境。
# ---------------------------------------------------------------------------
$ErrorActionPreference = 'Stop'
$root    = $PSScriptRoot
$flasher = Join-Path $root 'flasher'
$fwOut   = Join-Path $flasher 'firmware'

# pio 可执行:优先 PATH 里的 pio,退回用户目录 penv
$pio = (Get-Command pio -ErrorAction SilentlyContinue).Source
if (-not $pio) { $pio = Join-Path $env:USERPROFILE '.platformio\penv\Scripts\pio.exe' }
if (-not (Test-Path $pio)) { throw "找不到 pio,先装 PlatformIO 或把 pio 加进 PATH" }

# framework 包里的 boot_app0.bin(OTA data 初值,烧到 0xe000)
$bootApp0 = Get-ChildItem "$env:USERPROFILE\.platformio\packages\framework-arduinoespressif32\tools\partitions\boot_app0.bin" -ErrorAction SilentlyContinue | Select-Object -First 1
if (-not $bootApp0) { throw "找不到 boot_app0.bin(framework 包路径变了?)" }

function Build-Variant($proj, $envName, $outName) {
    Write-Host "== 编译 $proj / $envName ==" -ForegroundColor Cyan
    & $pio run -d (Join-Path $root $proj) -e $envName
    if ($LASTEXITCODE -ne 0) { throw "$proj/$envName 编译失败" }

    $bd  = Join-Path $root "$proj\.pio\build\$envName"
    $dst = Join-Path $fwOut $outName
    New-Item -ItemType Directory -Force -Path $dst | Out-Null
    foreach ($f in 'firmware.bin', 'bootloader.bin', 'partitions.bin') {
        Copy-Item (Join-Path $bd $f) (Join-Path $dst $f) -Force
    }
    Copy-Item $bootApp0.FullName (Join-Path $dst 'boot_app0.bin') -Force
    Write-Host "   -> $dst" -ForegroundColor Green
}

Build-Variant 'otg' 'esp32-s3-otg' 'otg_touch'
Build-Variant 'ble' 'ble-touch'    'ble_touch'
Build-Variant 'ble' 'ble-mouse'    'ble_mouse'

# esptool.exe(用户端只靠它烧):必须是【现代 esptool v4+】,不是 PlatformIO 里那个
# 老 tool-esptool 的 v0.4.13(CLI 完全不同)。已在则跳过,缺则下官方独立版。
$espDst = Join-Path $flasher 'esptool.exe'
$espVer = 'v4.8.1'
function Test-ModernEsptool($p) {
    if (-not (Test-Path $p)) { return $false }
    try { $v = & $p version 2>&1 | Out-String; return ($v -match 'v?4\.') } catch { return $false }
}
if (Test-ModernEsptool $espDst) {
    Write-Host "flasher/esptool.exe 已是现代版,跳过" -ForegroundColor Green
} else {
    Write-Host "下载官方独立 esptool $espVer ..." -ForegroundColor Cyan
    $tmp = Join-Path $env:TEMP "esptool_$espVer.zip"
    $ex = Join-Path $env:TEMP "esptool_$espVer"
    $url = "https://github.com/espressif/esptool/releases/download/$espVer/esptool-$espVer-win64.zip"
    try {
        Invoke-WebRequest -Uri $url -OutFile $tmp -UseBasicParsing -TimeoutSec 120
        if (Test-Path $ex) { Remove-Item $ex -Recurse -Force }
        Expand-Archive -Path $tmp -DestinationPath $ex -Force
        $found = Get-ChildItem $ex -Recurse -Filter 'esptool.exe' | Select-Object -First 1
        Copy-Item $found.FullName $espDst -Force
        Write-Host "esptool.exe 已放入 flasher/" -ForegroundColor Green
    } catch {
        Write-Warning "下载 esptool 失败($($_.Exception.Message))。手动去 $url 下载,解压把 esptool.exe 放进 flasher/"
    }
}

Write-Host ""
Write-Host "完成。可发的文件夹:$flasher" -ForegroundColor Cyan
