# 打便携 zip：先把 junction 实体化（robocopy 跟随），再用 7z 压缩，最后解压校验。
# 用法：package-zip.ps1 [-IdeRoot ...] [-Out ...] [-IncludeIos]
param(
    [string]$IdeRoot = 'E:\Code\AutoAgentIDE-portable',
    [string]$Out = 'E:\Code\dist\ide\AutoAgentIDE-portable-0.1.0.zip',
    [switch]$IncludeIos,
    # 只要解压好的目录、不要 zip：指定 -NoZip 并用 -OutDir 给出目录
    [switch]$NoZip,
    [string]$OutDir = ''
)

$ErrorActionPreference = 'Stop'
$env:PSModulePath = "C:\Windows\System32\WindowsPowerShell\v1.0\Modules;$env:PSModulePath"

$sevenZip = 'D:\Program Files\7-Zip\7z.exe'
if (-not (Test-Path $sevenZip)) { $sevenZip = 'C:\Program Files\7-Zip\7z.exe' }
if (-not (Test-Path $sevenZip)) { throw '找不到 7z.exe' }

$staging = Join-Path $env:TEMP ('aipkg-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $staging | Out-Null
try {
    # 1) 根文件
    foreach ($f in @('AutoAgentIDE.exe', 'toolchains.json', 'portable', 'README.md', 'QUICKSTART.md', 'start-autoagent.cmd')) {
        $src = Join-Path $IdeRoot $f
        if (Test-Path $src) { Copy-Item $src $staging -Force }
    }

    # 2) 目录（robocopy 跟随 junction，把真实内容拷进来）
    $dirs = @('toolchains\go', 'toolchains\java', 'toolchains\android\ndk',
        'toolchains\android\platform-tools', 'toolchains\android\apktool',
        'toolchains\android\signing', 'toolchains\bin', 'templates', 'cache\goproxy', 'cache\gomod', 'plugins-dev')
    # agov.exe 里内嵌了真身 SDK；安装目录只放 exe，不放 real/ 源码
    $agovDir = Join-Path $IdeRoot 'toolchains\agov'
    if (Test-Path (Join-Path $agovDir 'agov.exe')) {
        $dstAgov = Join-Path $staging 'toolchains\agov'
        New-Item -ItemType Directory -Force -Path $dstAgov | Out-Null
        Copy-Item (Join-Path $agovDir 'agov.exe') $dstAgov -Force
    }
    if ($IncludeIos) { $dirs += 'toolchains\ios' }

    foreach ($d in $dirs) {
        $src = Join-Path $IdeRoot $d
        if (-not (Test-Path $src)) { continue }
        $dst = Join-Path $staging $d
        New-Item -ItemType Directory -Force -Path $dst | Out-Null
        robocopy $src $dst /E /NFL /NDL /NJH /NJS /NP | Out-Null
        if ($LASTEXITCODE -ge 8) { throw "robocopy 失败 $d ($LASTEXITCODE)" }
    }

    # 3) data 目录留空（首次运行自动建）
    New-Item -ItemType Directory -Force -Path (Join-Path $staging 'data') | Out-Null

    $sizeMB = [math]::Round(((Get-ChildItem $staging -Recurse -File | Measure-Object Length -Sum).Sum / 1MB), 1)
    "staging: $staging  ($sizeMB MB)"

    # 4a) 只要目录：把 staging 挪到目标目录后结束
    if ($NoZip) {
        if (-not $OutDir) { $OutDir = 'E:\Code\dist\ide\AutoAgentIDE-portable-0.1.1' }
        $parent = Split-Path -Parent $OutDir
        if (-not (Test-Path $parent)) { New-Item -ItemType Directory -Force -Path $parent | Out-Null }
        if (Test-Path $OutDir) { Remove-Item $OutDir -Recurse -Force }
        Move-Item -LiteralPath $staging -Destination $OutDir
        "folder: $OutDir  ($sizeMB MB)"
        foreach ($f in @('AutoAgentIDE.exe', 'toolchains.json', 'start-autoagent.cmd', 'toolchains\go\bin\go.exe', 'toolchains\agov\agov.exe')) {
            if (-not (Test-Path (Join-Path $OutDir $f))) { throw "目录里缺 $f" }
        }
        "OK  $OutDir（已解压，无 zip）"
        return
    }

    # 4) 压缩
    $outDir = Split-Path -Parent $Out
    if (-not (Test-Path $outDir)) { New-Item -ItemType Directory -Force -Path $outDir | Out-Null }
    if (Test-Path $Out) { Remove-Item $Out -Force }
    Push-Location $staging
    try {
        & $sevenZip a -tzip -mx=3 -mmt=8 $Out '.\*' | Select-Object -Last 3 | ForEach-Object { "  " + $_ }
    }
    finally { Pop-Location }
    if ($LASTEXITCODE -ne 0) { throw "7z 压缩失败 ($LASTEXITCODE)" }
}
finally {
    Remove-Item $staging -Recurse -Force -ErrorAction SilentlyContinue
}

# 5) 校验：解压后关键文件在
$chk = Join-Path $env:TEMP ('aichk-' + [guid]::NewGuid().ToString('N'))
try {
    & $sevenZip x $Out "-o$chk" -y | Out-Null
    foreach ($f in @('AutoAgentIDE.exe', 'toolchains.json', 'start-autoagent.cmd', 'toolchains\go\bin\go.exe', 'toolchains\agov\agov.exe')) {
        if (-not (Test-Path (Join-Path $chk $f))) { throw "zip 里缺 $f" }
    }
}
finally {
    Remove-Item $chk -Recurse -Force -ErrorAction SilentlyContinue
}

$zipSize = [math]::Round((Get-Item $Out).Length / 1MB, 1)
$hash = (Get-FileHash $Out -Algorithm SHA256).Hash
"OK  $Out  ($zipSize MB)"
"SHA256 $hash"
