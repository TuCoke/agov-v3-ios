param(
    [string]$ToolchainRoot='D:/Program Files/OpenIDEA',
    [string]$Archive,
    [string]$ProjectDir,
    [switch]$ProjectResources,
    [string]$BundleId='dev.gomaton.ideproject',
    [string]$AppName='AutoAgent Script',
    [switch]$AutoRun,
    [string]$IconDirectory,
    [switch]$SuperviseScript,
    [switch]$DeviceProbe,
    [switch]$FrontBoard,
    [string]$AppGroup,
    [ValidateSet('host','client')][string]$DisplayRole='host'
)
$ErrorActionPreference='Stop'
$repo=(Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$go=(Get-Command go -ErrorAction Stop).Source
$suffix=if ($env:OS -eq 'Windows_NT') {'.exe'} else {''}
$cli=Join-Path $repo ('out/agov'+$suffix)
$null=New-Item -ItemType Directory -Force -Path (Split-Path $cli)
& $go -C (Join-Path $repo 'tools/agov') build -o $cli .
if ($LASTEXITCODE) {exit $LASTEXITCODE}
$env:AGOV_V3_ROOT=$repo
$env:AGOV_IOS_TOOLCHAIN_ROOT=$ToolchainRoot
if ($ProjectDir) {
    $icon=if($IconDirectory){Join-Path $IconDirectory 'AppIcon60x60@3x.png'}else{''}
    $options=@{Target='ipa';AppName=$AppName;AppPackage=$BundleId;AutoRun=$AutoRun.IsPresent;Icon=$icon;Obfuscate=$false}|ConvertTo-Json -Compress
    Push-Location -LiteralPath $ProjectDir
    try {& $cli ios package $options} finally {Pop-Location}
} else {
    $options=@{Probe=$DeviceProbe.IsPresent;FrontBoard=$FrontBoard.IsPresent;Archive=$Archive;AppGroup=$AppGroup;Role=$DisplayRole;Supervise=$SuperviseScript.IsPresent;ProjectResources=$ProjectResources.IsPresent}|ConvertTo-Json -Compress
    & $cli ios host $options
}
exit $LASTEXITCODE
