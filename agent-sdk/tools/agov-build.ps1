# agov build/deploy/run 的脚本版(自包含 SDK;agov CLI 落地前的过渡)。
# sdk 已自包含(不引用 agent):换身只有一条 replace gomaton.dev/sdk => <sdk真身>。
# 用户盘上只出现 sdk 自己的代码(含 internal/impl 胶水),【云控 agent 永不暴露】。
# 原生:链接 libagovkit.so(找色/找图/注入)+ libopencv_java4/libyolo/libppocr(算法/推理)+ utils.dex(桥,二进制)。
#
# 用法:powershell -File agov-build.ps1 -Project e:\Code\autogov1\agent-sdk\testdemoSDK [-Abi arm64-v8a] [-Deploy] [-Run] [-Serial xxx]
param(
    [Parameter(Mandatory = $true)][string]$Project,
    [string]$Abi = "arm64-v8a",
    [switch]$Deploy,
    [switch]$Run,
    [string]$Serial = ""
)
$ErrorActionPreference = "Stop"
$Here = Split-Path -Parent $MyInvocation.MyCommand.Path
$SdkRoot = (Resolve-Path (Join-Path $Here "..")).Path        # agent-sdk/
$Repo = (Resolve-Path (Join-Path $Here "..\..")).Path        # 仓库根
$Real = Join-Path $SdkRoot "sdk"                             # SDK 真身(自包含)
$Go = "C:\Program Files\Go\bin\go.exe"
$NDK = "C:\Users\Public\android-ndk-r27c"
$TC = "$NDK\toolchains\llvm\prebuilt\windows-x86_64\bin"
$Adb = Join-Path $Repo "tools\adb\adb.exe"
if (-not (Test-Path $Adb)) { $Adb = "adb" }
$adbArgs = @(); if ($Serial) { $adbArgs = @("-s", $Serial) }

$Project = (Resolve-Path $Project).Path
$name = Split-Path -Leaf $Project
switch ($Abi) {
    "arm64-v8a" { $goarch = "arm64"; $triple = "aarch64-linux-android21" }
    "x86_64"    { $goarch = "amd64"; $triple = "x86_64-linux-android21" }
    "x86"       { $goarch = "386";   $triple = "i686-linux-android21" }
    default     { throw "unknown abi $Abi" }
}
$projLibs = Join-Path $Project "resources\libs\$Abi"
if (-not (Test-Path (Join-Path $projLibs "libagovkit.so"))) {
    throw "缺 $projLibs\libagovkit.so,先跑 sdk\native\build-kit.ps1 -Abi $Abi"
}

# ---- 1) 临时目录换身(只一条 replace 指向自包含 sdk)----
$tmp = Join-Path $env:TEMP "agov-build\$name"
if (Test-Path $tmp) { Remove-Item -Recurse -Force $tmp }
New-Item -ItemType Directory -Force $tmp | Out-Null
robocopy $Project $tmp /E /XD build resources sdk .git .idea /NFL /NDL /NJH /NJS /NP | Out-Null
if ($LASTEXITCODE -ge 8) { throw "robocopy failed" }
$realSl = $Real.Replace("\", "/")
$gomod = Join-Path $tmp "go.mod"
$txt = Get-Content $gomod -Raw
$txt = ($txt -split "`r?`n" | Where-Object { $_ -notmatch 'replace\s+autogov\.dev/sdk\s*=>' }) -join "`n"
$txt += "`nreplace gomaton.dev/sdk => $realSl`n"
Set-Content -Path $gomod -Value $txt -NoNewline

# ---- 2) NDK 编译(链 libagovkit + opencv/yolo/ppocr)----
$libSl = $projLibs.Replace("\", "/")
$outDir = Join-Path $Project "build\$Abi"
New-Item -ItemType Directory -Force $outDir | Out-Null
$bin = Join-Path $outDir $name
$env:CGO_ENABLED = "1"; $env:GOOS = "android"; $env:GOARCH = $goarch
$env:CC = "$TC\$triple-clang.cmd"; $env:CXX = "$TC\$triple-clang++.cmd"
$env:CGO_CFLAGS = ""
$env:CGO_LDFLAGS = "-L$libSl -lagovkit -lopencv_java4 -lyolo -lppocr -llog"
Write-Host "== build $name [$Abi]  (自包含 sdk: $realSl)"
Push-Location $tmp
try {
    & $Go build -trimpath -ldflags "-s -w -checklinkname=0" -o $bin .
    if ($LASTEXITCODE -ne 0) { throw "go build failed" }
} finally { Pop-Location }
Write-Host ("   -> {0} ({1:N2} MB)" -f $bin, ((Get-Item $bin).Length / 1MB))

if (-not ($Deploy -or $Run)) { exit 0 }

# ---- 3) 部署 ----
$dev = "/data/local/tmp/$name"
& $Adb @adbArgs shell "mkdir -p $dev/libs $dev/resources" | Out-Null
Write-Host "== deploy libs from $projLibs"
Get-ChildItem $projLibs -Filter *.so | ForEach-Object {
    & $Adb @adbArgs push $_.FullName "$dev/libs/$($_.Name)" | Out-Null
}
$res = Join-Path $Project "resources"
if (Test-Path $res) {
    # 除 libs / models 外的资源(META-INF / ui 等);models 单独走打底+覆盖
    Get-ChildItem $res | Where-Object { $_.Name -ne "libs" -and $_.Name -ne "models" } | ForEach-Object {
        & $Adb @adbArgs push $_.FullName "$dev/resources/" | Out-Null
    }
}
# 模型:先推内嵌默认打底(OCR + yolov8n),再推项目自带覆盖(用户自定义模型)
$modelsBase = Join-Path $Repo "agent\resources\models"
if (Test-Path $modelsBase) {
    & $Adb @adbArgs push $modelsBase "$dev/resources/" | Out-Null
}
$projModels = Join-Path $res "models"
if (Test-Path $projModels) {
    & $Adb @adbArgs push $projModels "$dev/resources/" | Out-Null
}
& $Adb @adbArgs shell "pkill -f $dev/$name >/dev/null 2>&1; true" | Out-Null
& $Adb @adbArgs push $bin "$dev/$name" | Out-Null
& $Adb @adbArgs shell "chmod 755 $dev/$name" | Out-Null
Write-Host "   -> $dev/"

if (-not $Run) { exit 0 }

# ---- 4) 运行 ----
Write-Host "== run $dev/$name"
& $Adb @adbArgs shell "cd $dev && LD_LIBRARY_PATH=$dev/libs AGOV_RES=$dev/resources ./$name; echo EXIT=`$?"
