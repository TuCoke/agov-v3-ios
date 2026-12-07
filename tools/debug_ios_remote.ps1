param(
    [Parameter(Mandatory)][ValidatePattern('^[a-zA-Z0-9][a-zA-Z0-9._@-]*$')][string]$SshHost,
    [ValidatePattern('^[a-zA-Z0-9-]+$')][string]$Udid,
    [ValidatePattern('^[a-zA-Z0-9]+([.-][a-zA-Z0-9]+)*$')][string]$BundleId = 'dev.gomaton.script',
    [string]$LogFile = ("ios-debug-{0}.log" -f (Get-Date -Format 'yyyyMMdd-HHmmss-fff'))
)
$ErrorActionPreference = 'Stop'
# Homebrew may be outside PATH in a non-interactive SSH session.
$prefix = 'export PATH="/opt/homebrew/bin:/usr/local/bin:$PATH"; '
$ids = @(& ssh -T $SshHost ($prefix + 'idevice_id -l'))
if ($LASTEXITCODE -ne 0) { throw 'Cannot list USB devices. Check SSH access and libimobiledevice on the remote host.' }
$ids = @($ids | ForEach-Object { $_.Trim() } | Where-Object { $_ -match '^[0-9a-fA-F-]+$' })
if (!$Udid) {
    if ($ids.Count -ne 1) { throw "Expected one paired USB iPhone. Found $($ids.Count): $($ids -join ', '). Use -Udid when several are connected." }
    $Udid = $ids[0]
}
if ($ids -notcontains $Udid) { throw "Device $Udid was not found on $SshHost." }

Write-Host "Launching $BundleId on $Udid. Tap the Run Script button on the iPhone. Log: $LogFile"
# Merge stderr on the remote host so both app streams reach PowerShell as ordinary output.
& ssh -T $SshHost ($prefix + "exec idevicedebug -u $Udid run $BundleId 2>&1") | Tee-Object -FilePath $LogFile
if ($LASTEXITCODE -ne 0) { throw "Remote debug session failed ($LASTEXITCODE). See $LogFile." }
