# 把 agov(以及可选的整套 SDK 家目录)打进插件 resources,供插件启动时释放。
# 打包插件前先跑这个。产物是 gitignored 的二进制,不入库、构建时嵌入。
#
#   powershell -File bundle.ps1                 # 只嵌 Windows agov
#   powershell -File bundle.ps1 -WithHome       # additionally 嵌整套 SDK 家目录(~45MB,含 opencv/模型)
#
# mac/linux 的 agov 需在对应系统上 `go build -o agov` 后放到 resources/bin/{mac_arm64,mac_x64,linux_x64}/。
param([switch]$WithHome)
$ErrorActionPreference = "Stop"
$Here = Split-Path -Parent $MyInvocation.MyCommand.Path
$SdkRoot = (Resolve-Path (Join-Path $Here "../..")).Path      # v2/apps/sdk
$Source = (Resolve-Path (Join-Path $SdkRoot "../../sdk")).Path
$Res = Join-Path $Here "src\main\resources"
$Go = (Get-Command go -ErrorAction Stop).Source
$env:GOWORK = "off"
# 每次打包用时间戳做释放版本戳:变了 AgovBootstrap 才会重抽 agov/home(否则装了新插件也不更新)。
$version = Get-Date -Format "yyyyMMdd-HHmmss"

# 1) 编 Windows agov → resources/bin/win_x64/agov.exe
$binWin = Join-Path $Res "bin\win_x64"
New-Item -ItemType Directory -Force $binWin | Out-Null
Push-Location (Join-Path $SdkRoot "cli")
try { & $Go build -trimpath -ldflags "-s -w -checklinkname=0" -o (Join-Path $binWin "agov.exe") . ; if ($LASTEXITCODE -ne 0) { throw "go build agov failed" } }
finally { Pop-Location }
Set-Content -Path (Join-Path $Res "bin\version.txt") -Value $version -NoNewline
Write-Host "已嵌入 agov.exe + version=$version"

if ($WithHome) {
    Push-Location (Join-Path $SdkRoot "generators/stubgen")
    try {
        & $Go run . -src (Join-Path $Source "script") -dst (Join-Path $Source "stub") -check
        if ($LASTEXITCODE -ne 0) { throw "SDK stub is stale" }
    } finally { Pop-Location }

    # 2) 组装 SDK 家目录 = sdk 真身 + stub 空壳(作 AGOV_HOME:换身编译的 replace 目标 + init 释放源)。
    #    只装这两个(小,含 sdk/internal/bridge/utils.dex);原生库/模型属【项目资源】,由 agov init 落进新项目或用户自备。
    $homeOut = Join-Path $Res "home"
    if (Test-Path $homeOut) { Remove-Item -Recurse -Force $homeOut }
    New-Item -ItemType Directory -Force $homeOut | Out-Null
    Copy-Item -Recurse (Join-Path $Source "script") (Join-Path $homeOut "sdk")
    Copy-Item -Recurse (Join-Path $Source "stub") (Join-Path $homeOut "stub")
    # 原生库 + 模型 → home:让 agov build/deploy 在项目没带时自动回退取用(init 的空项目也能直接跑)。
    # 只带有完整 libagovkit 的 ABI(默认 arm64-v8a);模型 = OCR/YOLO。
    $srcLibs = Join-Path $SdkRoot "examples\resources\libs"
    if (Test-Path $srcLibs) {
        New-Item -ItemType Directory -Force (Join-Path $homeOut "libs") | Out-Null
        Get-ChildItem $srcLibs -Directory | Where-Object { Test-Path (Join-Path $_.FullName "libagovkit.so") } | ForEach-Object {
            Copy-Item -Recurse $_.FullName (Join-Path $homeOut "libs\$($_.Name)")
        }
    }
    $models = Join-Path $SdkRoot "..\..\agent\resources\models"
    if (Test-Path $models) { Copy-Item -Recurse $models (Join-Path $homeOut "models") }
    # demo:每个能力的用法示例,供 agov init -demo 拷进新项目(只带 demo/ 文件夹,不带分发器 main.go)。
    $demo = Join-Path $SdkRoot "examples\demo"
    if (Test-Path $demo) { Copy-Item -Recurse $demo (Join-Path $homeOut "demo") }
    # FILES.txt:相对 home 的所有文件(供插件枚举释放,classpath 无法列目录)
    Push-Location $homeOut
    try {
        Get-ChildItem -Recurse -File | ForEach-Object { $_.FullName.Substring($homeOut.Length + 1).Replace("\", "/") } |
            Set-Content -Path (Join-Path $homeOut "FILES.txt")
    } finally { Pop-Location }
    $sz = (Get-ChildItem -Recurse -File $homeOut | Measure-Object Length -Sum).Sum
    Write-Host ("已嵌入 SDK 家目录 sdk+stub ({0:N2} MB)" -f ($sz / 1MB))
}
Write-Host "完成。现在可 gradle buildPlugin(JAVA_HOME=C:\Users\Public\jdk17)。"
