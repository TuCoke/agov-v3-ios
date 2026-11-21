# 校验 AutoAgent IDE 的工具链是否完整
# 用法：powershell -ExecutionPolicy Bypass -File verify-toolchain.ps1 -Root "E:\Program Files\AutoAgentIDE"
param(
    [Parameter(Mandatory = $true)][string]$Root,
    [switch]$Json
)

$ErrorActionPreference = 'Stop'
$manifestPath = Join-Path $Root 'toolchains.json'
if (-not (Test-Path $manifestPath)) { throw "找不到 $manifestPath" }

$m = Get-Content $manifestPath -Raw -Encoding UTF8 | ConvertFrom-Json
$paths = $m.paths
$required = $m.required
$optional = $m.optional

$rows = @()
foreach ($key in $paths.PSObject.Properties.Name) {
    $rel = $paths.$key
    $full = Join-Path $Root $rel
    $isOptional = $optional -contains $key
    $exists = Test-Path $full
    $sizeMB = 0
    if ($exists -and (Test-Path $full -PathType Leaf)) {
        $sizeMB = [math]::Round((Get-Item $full).Length / 1MB, 1)
    }
    elseif ($exists) {
        $sizeMB = [math]::Round(((Get-ChildItem $full -Recurse -File -ErrorAction SilentlyContinue | Measure-Object Length -Sum).Sum / 1MB), 1)
    }
    $state = if ($exists) { 'OK' } elseif ($isOptional) { '可选缺失' } else { '缺失' }
    $rows += [pscustomobject]@{
        Key      = $key
        Path     = $rel
        State    = $state
        SizeMB   = $sizeMB
        Required = -not $isOptional
    }
}

if ($Json) {
    $rows | ConvertTo-Json -Depth 4
    return
}

"{0}  ({1})" -f $m.product, $Root
"Go {0} / NDK {1} / Java {2} / ABI {3}" -f $m.versions.go, $m.versions.ndk, $m.versions.java, ($m.abis -join ',')
''
"{0,-14} {1,-8} {2,9}  {3}" -f 'KEY', 'STATE', 'SIZE MB', 'PATH'
foreach ($r in $rows) {
    "{0,-14} {1,-8} {2,9:N1}  {3}" -f $r.Key, $r.State, $r.SizeMB, $r.Path
}

$missing = $rows | Where-Object { $_.Required -and $_.State -eq '缺失' }
$optionalMissing = $rows | Where-Object { -not $_.Required -and $_.State -eq '可选缺失' }
''
if ($missing.Count -eq 0) {
    'RESULT: PASS —— 必需项齐全'
} else {
    'RESULT: FAIL —— 缺少必需项: ' + (($missing | ForEach-Object { $_.Key }) -join ', ')
}
if ($optionalMissing.Count -gt 0) {
    'NOTE: 可选缺失: ' + (($optionalMissing | ForEach-Object { $_.Key }) -join ', ')
}
exit ([int]($missing.Count -gt 0))
