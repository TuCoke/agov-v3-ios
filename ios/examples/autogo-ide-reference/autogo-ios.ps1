param(
    [Parameter(Mandatory=$true)]
    [ValidateSet('init','connect','deploy','run','source','stop','build','ipa')]
    [string]$Action,
    [string]$Device = $env:AUTOGO_IOS_DEVICE,
    [string]$Cli = $env:AUTOGO_CLI,
    [string]$SdkRoot = $env:AGOV_V3_ROOT
)
$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath $PSScriptRoot
if (Test-Path -LiteralPath 'autogo.local.json') {
    $localConfig = Get-Content -Raw -LiteralPath 'autogo.local.json' | ConvertFrom-Json
    if (!$Cli) { $Cli = $localConfig.cli }
    if (!$env:AUTOGO_RESOURCE_ROOT) { $env:AUTOGO_RESOURCE_ROOT = $localConfig.resourceRoot }
}
if (!$Cli) {
    $command = Get-Command autogo.exe -ErrorAction SilentlyContinue
    if ($command) { $Cli = $command.Source }
    else {
        $Cli = @("$env:ProgramFiles/OpenIDEA/autogo/bin/autogo.exe",'D:/Program Files/OpenIDEA/autogo/bin/autogo.exe') |
            Where-Object { Test-Path -LiteralPath $_ } | Select-Object -First 1
    }
}
if (!$Cli -or !(Test-Path -LiteralPath $Cli)) { throw 'Set AUTOGO_CLI to the installed autogo.exe.' }
switch ($Action) {
    init {
        if ((Test-Path go.mod) -or (Test-Path main.go)) { throw 'Project already exists. Use run or build.' }
        if (!$SdkRoot -and (Test-Path "$PSScriptRoot/../../sdk/go.mod")) {
            $SdkRoot = [IO.Path]::GetFullPath("$PSScriptRoot/../../..")
        }
        if ($SdkRoot -and !(Test-Path "$SdkRoot/ios/sdk/go.mod")) { throw 'Invalid AGOV_V3_ROOT: missing ios/sdk/go.mod.' }
        & $Cli init -t ios
        if ($LASTEXITCODE) { exit $LASTEXITCODE }
        if ($SdkRoot) {
            $sdk = (Resolve-Path "$SdkRoot/ios/sdk").Path
            & go mod edit '-require=gomaton.dev/sdk@v0.0.0' "-replace=gomaton.dev/sdk=$sdk"
            if ($LASTEXITCODE) { exit $LASTEXITCODE }
            $mainPath = Join-Path $PSScriptRoot 'main.go'
            $main = [IO.File]::ReadAllText($mainPath)
            [IO.File]::WriteAllText($mainPath, $main.Replace('github.com/Dasongzi1366/AutoGo/utils','gomaton.dev/sdk/utils'))
        }
    }
    build { & $Cli build -t ios }
    ipa   { & $Cli build -t ipa }
    default {
        if (!$Device -and (Test-Path device.local.txt)) {
            $Device = (Get-Content -Raw -LiteralPath device.local.txt).Trim()
        }
        if (!$Device) { throw 'Set AUTOGO_IOS_DEVICE or put the address shown by the iPhone in device.local.txt.' }
        switch ($Action) {
            connect { & $Cli connect $Device }
            source  { & $Cli run -d -s $Device }
            default { & $Cli $Action -s $Device }
        }
    }
}
exit $LASTEXITCODE

