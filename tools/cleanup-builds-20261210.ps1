[CmdletBinding(SupportsShouldProcess=$true)]
param([switch]$Delete, [switch]$ListAll)
$ErrorActionPreference = 'Stop'
$repo = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..'))
$manifestPath = Join-Path $repo 'tools/cleanup/builds-20261210.json'
$expectedManifestHash = '036741031245A10DFBCB52E421AD9BC6DC987C15DE6C3CC0B65A52A2B1858897'
if (!(Test-Path -LiteralPath $manifestPath -PathType Leaf)) { throw "Missing review snapshot: $manifestPath" }
if ((Get-FileHash -LiteralPath $manifestPath -Algorithm SHA256).Hash -ne $expectedManifestHash) { throw 'Review snapshot changed. No files were deleted.' }
$manifest = Get-Content -LiteralPath $manifestPath -Raw -Encoding UTF8 | ConvertFrom-Json
if ($manifest.Schema -ne 1) { throw 'Unsupported snapshot format' }
$allowedRoots = @(
    'C:\Users\hb\agov-ios-ide-live-20261207\build',
    'C:\Users\hb\Documents\Codex\agent-cgo-v3\out\ios\object-cache',
    'C:\Users\hb\AppData\Local\com.opencode.autogo\autogo\workspace\go-build',
    'C:\Users\hb\AppData\Local\com.opencode.autogo\autogo\workspace\build-cache',
    'C:\Users\hb\Downloads\AutoAgentIDE-packages\ios-fixes-20261208\project\build',
    'C:\Users\hb\Downloads\AutoAgentIDE-packages\ios-full-acceptance-20261207\project\build',
    'C:\Users\hb\Downloads\AutoAgentIDE-packages\ios-vdisplay-retest-20261208\project\build',
    'C:\Users\hb\Documents\Codex\agent-cgo-v3\out\ios\ide-mobile-check\build',
    'C:\Users\hb\Documents\Codex\agent-cgo-v3\out\ios\ide-native-smoke\build',
    'C:\Users\hb\Documents\Codex\agent-cgo-v3\out\ios\package-native-check-20261207\build',
    'C:\Users\hb\Documents\Codex\agent-cgo-v3\ios\examples\calculator-vdisplay-regression\build',
    'C:\Users\hb\Documents\Codex\agent-cgo-v3\ios\examples\device-state\build',
    'C:\Users\hb\Documents\Codex\agent-cgo-v3\ios\examples\encoder-performance\build',
    'C:\Users\hb\Documents\Codex\agent-cgo-v3\ios\examples\ide-project\build',
    'C:\Users\hb\Documents\Codex\agent-cgo-v3\ios\examples\imageops-performance\build',
    'C:\Users\hb\Documents\Codex\agent-cgo-v3\ios\examples\performance-baseline\build',
    'C:\Users\hb\Documents\Codex\agent-cgo-v3\ios\examples\pipeline-performance\build',
    'C:\Users\hb\Documents\Codex\agent-cgo-v3\ios\examples\secondary-performance\build',
    'C:\Users\hb\Documents\Codex\agent-cgo-v3\ios\examples\template-performance\build'
)

function Assert-NoReparse([string]$Path) {
    $cursor = [IO.Path]::GetFullPath($Path)
    while ($cursor) {
        if ([IO.File]::Exists($cursor) -or [IO.Directory]::Exists($cursor)) {
            $attributes = [IO.File]::GetAttributes($cursor)
            if ($attributes -band [IO.FileAttributes]::ReparsePoint) { throw "Reparse point rejected: $cursor" }
        }
        $parent = [IO.Directory]::GetParent($cursor)
        if (!$parent -or $parent.FullName -eq $cursor) { break }
        $cursor = $parent.FullName
    }
}
function Resolve-Root([string]$Path) {
    $full = [IO.Path]::GetFullPath($Path).TrimEnd('\')
    if ($allowedRoots -notcontains $full) { throw "Path is not on the fixed allowlist: $full" }
    Assert-NoReparse $full
    return $full
}
function Resolve-Child([string]$Root, [string]$Relative) {
    if ([string]::IsNullOrEmpty($Relative) -or [IO.Path]::IsPathRooted($Relative) -or $Relative.Contains(':') -or (($Relative -split '[\\/]') -contains '..')) { throw "Invalid relative path: $Relative" }
    $full = [IO.Path]::GetFullPath((Join-Path $Root $Relative))
    if (!$full.StartsWith($Root + '\', [StringComparison]::OrdinalIgnoreCase)) { throw 'Child path escapes approved root' }
    Assert-NoReparse $full
    return $full
}
function Test-SnapshotFile([string]$Path, $Record) {
    if (![IO.File]::Exists($Path)) { return $false }
    $file = [IO.FileInfo]::new($Path)
    return $file.Length -eq $Record.Bytes -and (Get-FileHash -LiteralPath $Path -Algorithm SHA256).Hash -eq $Record.SHA256
}

$active = @(Get-Process -Name AutoAgentIDE,agov,agov-v4,go,clang,clang++,ld64.lld -ErrorAction SilentlyContinue)
if ($Delete -and $active.Count) {
    Write-Host 'Close IDE and compiler processes before deleting build/cache files:'
    $active | Select-Object ProcessName,Id | Format-Table -AutoSize
    exit 2
}
$ready = @(); $missing = @(); $changed = @()
# Complete the read-only review before removing any file.
foreach ($entry in $manifest.Entries) {
    $root = Resolve-Root $entry.Path
    if (!(Test-Path -LiteralPath $root)) { $missing += $root; continue }
    if (!(Test-Path -LiteralPath $root -PathType Container)) { $changed += $root; continue }
    Write-Host "Checking: $root"
    $items = @(Get-ChildItem -LiteralPath $root -Recurse -Force)
    if (@($items | Where-Object { $_.Attributes -band [IO.FileAttributes]::ReparsePoint }).Count) { throw "Reparse child rejected: $root" }
    $currentFiles = @($items | Where-Object { !$_.PSIsContainer })
    $currentDirs = @($items | Where-Object { $_.PSIsContainer } | ForEach-Object { $_.FullName.Substring($root.Length+1) })
    $bad = $currentFiles.Count -ne @($entry.Files).Count -or $currentDirs.Count -ne @($entry.Directories).Count
    foreach ($dir in $currentDirs) { if (@($entry.Directories) -notcontains $dir) { $bad=$true } }
    $checked = 0
    foreach ($record in $entry.Files) {
        $path = Resolve-Child $root $record.Relative
        if (!(Test-SnapshotFile $path $record)) { $bad=$true; break }
        $checked++
        if ($checked % 500 -eq 0) { Write-Host ('  Hash checked {0}/{1} files' -f $checked,@($entry.Files).Count) }
    }
    if ($bad) { $changed += $root; continue }
    $ready += $entry
}
$total = ($ready | Measure-Object Bytes -Sum).Sum
Write-Host ('Verified: {0} directories, {1:N2} MiB. Missing: {2}. Changed/skipped: {3}.' -f $ready.Count,($total/1MB),$missing.Count,$changed.Count)
foreach ($entry in $ready) { Write-Host ('{0:N2} MiB  {1}' -f ($entry.Bytes/1MB),$entry.Path) }
foreach ($path in $changed) { Write-Warning "Changed since snapshot; untouched: $path" }
if ($ListAll) { foreach ($path in $missing) { Write-Host "Already absent: $path" } }
if (!$Delete) {
    Write-Host 'PREVIEW ONLY. No files deleted.'
    Write-Host ('To delete verified items: "{0}" -Delete' -f (Join-Path $repo 'cleanup-builds-20261210.bat'))
    if ($active.Count) { Write-Host 'IDE/compiler processes are running; close them before using -Delete.' }
    exit 0
}

$deletedBytes = 0L
foreach ($entry in $ready) {
    $root = Resolve-Root $entry.Path
    if (!$PSCmdlet.ShouldProcess($root,'Delete unchanged reviewed build/cache files')) { continue }
    foreach ($record in $entry.Files) {
        $path = Resolve-Child $root $record.Relative
        if (!(Test-SnapshotFile $path $record)) { Write-Warning "Changed during cleanup; untouched: $path"; continue }
        # One shell end-to-end; no recursive directory deletion or path strings sent to cmd.exe.
        Remove-Item -LiteralPath $path -Force
        $deletedBytes += [long]$record.Bytes
    }
    foreach ($relative in @($entry.Directories | Sort-Object { $_.Length } -Descending)) {
        $path = Resolve-Child $root $relative
        if ((Test-Path -LiteralPath $path -PathType Container) -and @(Get-ChildItem -LiteralPath $path -Force).Count -eq 0) { Remove-Item -LiteralPath $path -Force }
    }
    Assert-NoReparse $root
    if ((Test-Path -LiteralPath $root -PathType Container) -and @(Get-ChildItem -LiteralPath $root -Force).Count -eq 0) { Remove-Item -LiteralPath $root -Force }
}
Write-Host ('Cleanup finished. Removed {0:N2} MiB. Changed or new files were not deleted.' -f ($deletedBytes/1MB))
