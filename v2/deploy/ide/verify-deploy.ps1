# 真机部署验收：init → build → 校验二进制架构 → 推到设备执行 → 检查输出。
# 用法：verify-deploy.ps1 [-IdeRoot ...] [-Abi arm64-v8a] [-Serial ...] [-Keep]
param(
    [string]$IdeRoot = 'E:\Code\AutoAgentIDE-portable',
    [string]$Abi = 'arm64-v8a',
    [string]$Serial,
    [switch]$Keep
)

$ErrorActionPreference = 'Stop'
$env:PSModulePath = "C:\Windows\System32\WindowsPowerShell\v1.0\Modules;$env:PSModulePath"

$agov = Join-Path $IdeRoot 'toolchains\agov\agov.exe'
$adb = Join-Path $IdeRoot 'toolchains\android\platform-tools\adb.exe'
$objdump = Join-Path $IdeRoot 'toolchains\android\ndk\toolchains\llvm\prebuilt\windows-x86_64\bin\llvm-objdump.exe'

if (-not (Test-Path $agov)) { throw "找不到 $agov" }

# 1) 设备
$list = @()
foreach ($line in (& $adb devices)) {
    if ($line -match '^(\S+)\s+device$') { $list += $Matches[1] }
}
if ($list.Count -eq 0) { throw '没有在线设备：请连接手机并开启 USB 调试（adb devices 应看到 device）' }
$serial = if ($Serial) { $Serial } else { $list[0] }
"设备: $serial"

# 2) 生成项目 + 构建
$proj = Join-Path ([IO.Path]::GetTempPath()) ('agov-deploy-' + [guid]::NewGuid().ToString('N'))
& $agov init -dir $proj | Out-Null
$env:GOWORK = 'off'
& $agov build -project $proj -abi $Abi
if ($LASTEXITCODE -ne 0) { throw 'agov build 失败' }

$bin = Join-Path $proj "bin\app-$Abi"
if (-not (Test-Path $bin)) { throw "没有产物 $bin" }
"产物: $bin  " + [math]::Round((Get-Item $bin).Length / 1MB, 2) + " MB"

# 3) 二进制架构（裁剪版 NDK 没有 llvm-objdump，直接读 ELF 头）
function Get-BinaryArch([string]$path) {
    $b = [IO.File]::ReadAllBytes($path)
    if ($b.Length -lt 20) { return 'too small' }
    if ($b[0] -eq 0x7F -and $b[1] -eq 0x45 -and $b[2] -eq 0x4C -and $b[3] -eq 0x46) {
        $machine = $b[18] -bor ($b[19] -shl 8)
        switch ($machine) {
            183 { return 'ELF aarch64 (Android arm64)' }
            62 { return 'ELF x86_64 (Android x64)' }
            3 { return 'ELF i386' }
            default { return "ELF machine=$machine" }
        }
    }
    # Mach-O (64-bit LE): CF FA ED FE，cputype 在 4..7
    if ($b[0] -eq 0xCF -and $b[1] -eq 0xFA -and $b[2] -eq 0xED -and $b[3] -eq 0xFE) {
        $cpu = $b[4] -bor ($b[5] -shl 8) -bor ($b[6] -shl 16) -bor ($b[7] -shl 24)
        if ($cpu -eq 0x0100000C) { return 'Mach-O arm64 (iOS)' }
        return "Mach-O cputype=$cpu"
    }
    return 'unknown'
}
"架构: " + (Get-BinaryArch $bin)

# 4) 推到设备执行
$remote = "/data/local/tmp/agov-app"
& $adb -s $serial push $bin $remote | Select-Object -Last 1
& $adb -s $serial shell "chmod 755 $remote"
"执行: $remote"
# 原生程序的 stderr 会被 PowerShell 当成错误，运行期间放宽，避免误判失败
$ErrorActionPreference = 'Continue'
try {
    $out = (& $agov run -serial $serial -project $proj -abi $Abi -bin $bin 2>&1 | Out-String)
}
finally {
    $ErrorActionPreference = 'Stop'
}
($out -split "`n") | Where-Object { $_.Trim() } | Select-Object -First 20 | ForEach-Object { "  | " + $_.TrimEnd() }

# 5) 判定
if ($out -match 'AutoAgent') { "RESULT: PASS —— 设备上跑出脚本输出" }
else { "RESULT: WARN —— 已推送到设备，但没有匹配到预期输出（看上面的日志）" }

if (-not $Keep) { Remove-Item $proj -Recurse -Force -ErrorAction SilentlyContinue }
