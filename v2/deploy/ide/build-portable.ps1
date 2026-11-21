# 把安装目录打成便携 zip（exe + toolchains + templates + cache）
# 用法：build-portable.ps1 -Root "E:\Code\AutoAgentIDE-portable" -Out "E:\Code\dist\ide\AutoAgentIDE-portable-0.1.0.zip"
param(
    [Parameter(Mandatory = $true)][string]$Root,
    [Parameter(Mandatory = $true)][string]$Out,
    [string]$ExeName = 'autoagent-ide.exe'
)

$ErrorActionPreference = 'Stop'

$exe = Join-Path $Root $ExeName
if (-not (Test-Path $exe)) { throw "找不到主程序 $exe" }

# 1) 先校验工具链
$verify = Join-Path $PSScriptRoot 'verify-toolchain.ps1'
& $verify -Root $Root
if ($LASTEXITCODE -ne 0) { throw '工具链校验未通过，放弃打包' }

# 2) 便携标记（存在即数据写 ./data）
$marker = Join-Path $Root 'portable'
if (-not (Test-Path $marker)) { New-Item -ItemType File -Path $marker | Out-Null }
$dataDir = Join-Path $Root 'data'
if (-not (Test-Path $dataDir)) { New-Item -ItemType Directory -Path $dataDir | Out-Null }

# 3) 压缩（排除 data：用户数据不进包）
$outDir = Split-Path -Parent $Out
if (-not (Test-Path $outDir)) { New-Item -ItemType Directory -Path $outDir -Force | Out-Null }
if (Test-Path $Out) { Remove-Item $Out -Force }

$staging = Join-Path ([IO.Path]::GetTempPath()) ('aipkg-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $staging | Out-Null
try {
    # 复制除 data / 临时文件外的全部内容
    robocopy $Root $staging /E /XD $dataDir /XF '*.log' /NFL /NDL /NJH /NJS /NP | Out-Null
    if ($LASTEXITCODE -ge 8) { throw "robocopy 失败: $LASTEXITCODE" }

    Compress-Archive -Path (Join-Path $staging '*') -DestinationPath $Out -CompressionLevel Optimal
}
finally {
    Remove-Item $staging -Recurse -Force -ErrorAction SilentlyContinue
}

# 4) 校验 zip 可展开 + 输出 sha256
$check = Join-Path ([IO.Path]::GetTempPath()) ('aichk-' + [guid]::NewGuid().ToString('N'))
try {
    Expand-Archive -Path $Out -DestinationPath $check -Force
    if (-not (Test-Path (Join-Path $check $ExeName))) { throw 'zip 里缺少主程序' }
    if (-not (Test-Path (Join-Path $check 'toolchains.json'))) { throw 'zip 里缺少 toolchains.json' }
}
finally {
    Remove-Item $check -Recurse -Force -ErrorAction SilentlyContinue
}

$hash = (Get-FileHash -Path $Out -Algorithm SHA256).Hash
$sizeMB = [math]::Round((Get-Item $Out).Length / 1MB, 1)
"OK  {0}  {1} MB" -f $Out, $sizeMB
"SHA256 {0}" -f $hash
