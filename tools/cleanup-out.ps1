[CmdletBinding(SupportsShouldProcess=$true)]
param([switch]$Delete, [switch]$ListAll)
$ErrorActionPreference = 'Stop'
$repo = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..'))
$root = Join-Path $repo 'out'
$manifest = Get-Content -LiteralPath (Join-Path $PSScriptRoot 'cleanup/out-20261209.json') -Raw -Encoding UTF8 | ConvertFrom-Json
if ($manifest.Schema -ne 1) { throw 'Unsupported cleanup manifest' }

function Resolve-ApprovedPath([string]$Relative) {
    if ([IO.Path]::IsPathRooted($Relative) -or $Relative.Contains(':') -or (($Relative -split '[\\/]') -contains '..')) { throw "Invalid manifest path: $Relative" }
    $full = [IO.Path]::GetFullPath((Join-Path $root $Relative))
    if (!$full.StartsWith($root + [IO.Path]::DirectorySeparatorChar, [StringComparison]::OrdinalIgnoreCase)) { throw 'Target escapes out directory' }
    $cursor = $full
    while ($cursor.Length -ge $repo.Length) {
        if (Test-Path -LiteralPath $cursor) {
            $item = Get-Item -LiteralPath $cursor -Force
            if ($item.Attributes -band [IO.FileAttributes]::ReparsePoint) { throw "Reparse point rejected: $cursor" }
        }
        if ($cursor -eq $repo) { break }
        $cursor = Split-Path -Parent $cursor
    }
    return $full
}

# Validate every surviving item before deleting anything. A modified snapshot is
# skipped as a whole; new files in an approved directory are never swept up.
$ready = @(); $skipped = @(); $missing = 0
foreach ($entry in $manifest.Entries) {
    $path = Resolve-ApprovedPath $entry.Relative
    if (!(Test-Path -LiteralPath $path)) { $missing++; continue }
    $item = Get-Item -LiteralPath $path -Force
    $isDirectory = $entry.Kind -eq 'Directory'
    if ($item.PSIsContainer -ne $isDirectory) { $skipped += $entry.Relative; continue }
    $files = if ($isDirectory) { @(Get-ChildItem -LiteralPath $path -Recurse -File -Force) } else { @($item) }
    $bad = $files.Count -ne @($entry.Files).Count
    if ($isDirectory) {
        foreach ($child in Get-ChildItem -LiteralPath $path -Recurse -Force) {
            if ($child.Attributes -band [IO.FileAttributes]::ReparsePoint) { throw "Reparse point rejected: $($child.FullName)" }
        }
    }
    foreach ($record in $entry.Files) {
        $file = Resolve-ApprovedPath $record.Relative
        if ($isDirectory -and !$file.StartsWith($path + [IO.Path]::DirectorySeparatorChar, [StringComparison]::OrdinalIgnoreCase)) { throw 'Manifest file outside its approved directory' }
        if (!$isDirectory -and $file -ne $path) { throw 'Manifest file mismatch' }
        if (!(Test-Path -LiteralPath $file -PathType Leaf)) { $bad=$true; continue }
        $info = Get-Item -LiteralPath $file -Force
        if ($info.Length -ne $record.Bytes -or (Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash -ne $record.SHA256) { $bad=$true }
    }
    if ($bad) { $skipped += $entry.Relative; continue }
    $ready += [pscustomobject]@{Path=$path; Relative=$entry.Relative; Bytes=[long]$entry.Bytes; Directory=$isDirectory; Files=@($entry.Files)}
}
$mb = [math]::Round(($ready | Measure-Object Bytes -Sum).Sum / 1MB, 1)
Write-Host "Approved unchanged items: $($ready.Count), $mb MB. Missing: $missing. Changed/skipped: $($skipped.Count)."
$displayItems = if ($ListAll -or $Delete) { $ready } else { $ready | Sort-Object Bytes -Descending | Select-Object -First 15 }
foreach ($displayItem in $displayItems) { Write-Host ('{0:N2} MB  {1}' -f ($displayItem.Bytes/1MB), $displayItem.Relative) }
foreach ($name in $skipped) { Write-Warning "Changed since review, left untouched: $name" }
if (!$Delete) { Write-Host 'PREVIEW ONLY. To delete the verified items: cleanup-out.bat -Delete'; exit 0 }
foreach ($entry in $ready) {
    $path = Resolve-ApprovedPath $entry.Relative
    if ($PSCmdlet.ShouldProcess($path, 'Delete reviewed generated artifact')) {
        foreach ($record in $entry.Files) {
            $file = Resolve-ApprovedPath $record.Relative
            if (!(Test-Path -LiteralPath $file -PathType Leaf)) { continue }
            $info = Get-Item -LiteralPath $file -Force
            if ($info.Length -ne $record.Bytes -or (Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash -ne $record.SHA256) {
                Write-Warning "Changed during cleanup, left untouched: $file"
                continue
            }
            Remove-Item -LiteralPath $file -Force -ErrorAction Stop
        }
        if ($entry.Directory) {
            # Remove only empty containers. Never recursively delete a directory
            # that could have gained an unreviewed file during the preview.
            $containers = @(Get-ChildItem -LiteralPath $path -Recurse -Directory -Force | Sort-Object {$_.FullName.Length} -Descending)
            $containers += Get-Item -LiteralPath $path -Force
            foreach ($container in $containers) {
                $relative = $container.FullName.Substring($root.Length+1)
                $emptyPath = Resolve-ApprovedPath $relative
                if (@(Get-ChildItem -LiteralPath $emptyPath -Force).Count -eq 0) { Remove-Item -LiteralPath $emptyPath -Force -ErrorAction Stop }
            }
        }
    }
}
Write-Host 'Cleanup finished. Reference source, evidence, hosttools and IPA backups were not selected.'
