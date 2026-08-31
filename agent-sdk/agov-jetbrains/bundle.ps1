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
$SdkRoot = (Resolve-Path (Join-Path $Here "..")).Path      # agent-sdk/
$Res = Join-Path $Here "src\main\resources"
$Go = "C:\Program Files\Go\bin\go.exe"
$version = "0.1.0"

# 1) 编 Windows agov → resources/bin/win_x64/agov.exe
$binWin = Join-Path $Res "bin\win_x64"
New-Item -ItemType Directory -Force $binWin | Out-Null
Push-Location (Join-Path $SdkRoot "agov")
try { & $Go build -trimpath -ldflags "-s -w" -o (Join-Path $binWin "agov.exe") . ; if ($LASTEXITCODE -ne 0) { throw "go build agov failed" } }
finally { Pop-Location }
Set-Content -Path (Join-Path $Res "bin\version.txt") -Value $version -NoNewline
Write-Host "已嵌入 agov.exe + version=$version"

if ($WithHome) {
    # 2) 组装 SDK 家目录(sdk 真身 + stub 空壳 + 原生库 + utils.dex + 模型)→ resources/home/,并生成 FILES.txt
    $home = Join-Path $Res "home"
    if (Test-Path $home) { Remove-Item -Recurse -Force $home }
    New-Item -ItemType Directory -Force $home | Out-Null
    Copy-Item -Recurse (Join-Path $SdkRoot "sdk") (Join-Path $home "sdk")
    Copy-Item -Recurse (Join-Path $SdkRoot "stub") (Join-Path $home "stub")
    # 原生库(每 ABI):libagovkit/opencv/yolo/ppocr/c++ 从 testdemoSDK 样板取(或你自己的产物)
    $srcLibs = Join-Path $SdkRoot "testdemoSDK\resources\libs"
    if (Test-Path $srcLibs) { Copy-Item -Recurse $srcLibs (Join-Path $home "libs") }
    $models = Join-Path $SdkRoot "..\agent\resources\models"
    if (Test-Path $models) { Copy-Item -Recurse $models (Join-Path $home "models") }
    # FILES.txt:相对 home 的所有文件(供插件枚举释放,classpath 无法列目录)
    Push-Location $home
    try {
        Get-ChildItem -Recurse -File | ForEach-Object { $_.FullName.Substring($home.Length + 1).Replace("\", "/") } |
            Set-Content -Path (Join-Path $home "FILES.txt")
    } finally { Pop-Location }
    $sz = (Get-ChildItem -Recurse -File $home | Measure-Object Length -Sum).Sum
    Write-Host ("已嵌入 SDK 家目录 ({0:N1} MB)" -f ($sz / 1MB))
}
Write-Host "完成。现在可 gradle buildPlugin(JAVA_HOME=C:\Users\Public\jdk17)。"
