# flash.ps1 —— ESP32 一键烧录(中文界面)
# 由 一键烧录.bat 拉起。中文放这里而不是 .bat:cmd 批处理对中文既乱码又会解析错行,
# PowerShell 读 UTF-8 正常、能可靠输出中文。
try { [Console]::OutputEncoding = [System.Text.Encoding]::UTF8 } catch {}
$ErrorActionPreference = 'Continue'

$here = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $here

function Pause-Exit($code) {
    Write-Host ''
    Read-Host '按回车键退出' | Out-Null
    exit $code
}

Write-Host '============================================'
Write-Host '   AutoAgent ESP32 一键烧录'
Write-Host '============================================'
Write-Host ''

if (-not (Test-Path 'config.txt')) { Write-Host '[错误] 缺 config.txt,先填好再来,见 README.txt。'; Pause-Exit 1 }
if (-not (Test-Path 'esptool.exe')) { Write-Host '[错误] 本文件夹缺 esptool.exe,打包不完整。'; Pause-Exit 1 }

Write-Host '请选择固件档(三档命令一样,区别只是"手机怎么被点"):'
Write-Host ''
Write-Host '  [1] OTG 触摸      首选,最稳'
Write-Host '       连接: USB 线插手机(有线,需手机开 OTG)'
Write-Host '       手机认成: 真·触摸屏,和手指一模一样,屏上无光标'
Write-Host '       兼容性: 最好(安卓对 USB 触摸屏支持成熟)'
Write-Host ''
Write-Host '  [2] BLE 触摸      要无线,先试它'
Write-Host '       连接: 蓝牙无线(手机蓝牙里配对一次,不插线)'
Write-Host '       手机认成: 触摸屏,真触摸,无光标'
Write-Host '       注意: 很多安卓不认"蓝牙触摸屏",可能配对成功却点不动;点不动就改用 [3]'
Write-Host ''
Write-Host '  [3] BLE 鼠标      蓝牙点不动时的兜底'
Write-Host '       连接: 蓝牙无线'
Write-Host '       手机认成: 鼠标(屏上出现一个光标,移过去再点)'
Write-Host '       注意: 几乎所有安卓都认;代价是屏上有光标、系统当"鼠标"不是"手指"'
Write-Host ''
Write-Host '  一句话: 能插线就 1;要无线先 2,不行退 3。三档随时可重烧切换。'
Write-Host ''

$sel = Read-Host '输入 1 / 2 / 3 [直接回车=1]'
if ([string]::IsNullOrWhiteSpace($sel)) { $sel = '1' }
$map = @{ '1' = 'otg_touch'; '2' = 'ble_touch'; '3' = 'ble_mouse' }
$var = $map[$sel.Trim()]
if (-not $var) { Write-Host '[错误] 无效选择,只能 1/2/3。'; Pause-Exit 1 }

$fwdir = Join-Path 'firmware' $var
$fw = Join-Path $fwdir 'firmware.bin'
if (-not (Test-Path $fw)) { Write-Host "[错误] 缺 $fw,打包不完整。"; Pause-Exit 1 }

# 复制一份待烧,别改原始 bin
$work = Join-Path $env:TEMP "aa_esp_$var.bin"
Copy-Item $fw $work -Force

Write-Host ''
Write-Host '[1/2] 正在把 config.txt 写进固件镜像...'
try {
    & (Join-Path $here 'patch-config.ps1') -Bin $work -CfgFile (Join-Path $here 'config.txt')
} catch {
    Write-Host "[错误] 写配置失败: $($_.Exception.Message)"
    Pause-Exit 1
}

Write-Host ''
Write-Host '[2/2] 正在通过 USB 烧录,确保板子已插好...'
Write-Host '      若提示找不到串口,在下面命令末尾加  -p COM5  换成你的口。'
$bl = Join-Path $fwdir 'bootloader.bin'
$pt = Join-Path $fwdir 'partitions.bin'
$b0 = Join-Path $fwdir 'boot_app0.bin'
& (Join-Path $here 'esptool.exe') --chip esp32s3 write_flash 0x0 $bl 0x8000 $pt 0xe000 $b0 0x10000 $work
if ($LASTEXITCODE -ne 0) {
    Write-Host ''
    Write-Host '[错误] 烧录失败,看上面日志。'
    Write-Host '  - OTG 档:要插【带 COM/UART 的口】,不是原生 USB;或按住 BOOT 再按 RST 进下载模式。'
    Write-Host '  - 换一根能传数据的 USB 线 / 换个 USB 口再试。'
    Pause-Exit 1
}

Write-Host ''
Write-Host '============================================'
Write-Host '  完成!拔线,然后:'
Write-Host '  - OTG 档:用 OTG 把板子原生 USB 口插到手机'
Write-Host '  - BLE 档:去手机 设置-蓝牙,配对 "AutoAgent Touch"'
Write-Host '  测活:串口或 nc 板子IP 8080,敲  tap 0.5 0.5'
Write-Host '============================================'
Pause-Exit 0
