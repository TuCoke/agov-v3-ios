param(
    [Parameter(Mandatory)] [string] $Ndk,
    [Parameter(Mandatory)] [string] $Output,
    [switch] $StaticCpp,
    [ValidateSet('arm64-v8a','x86_64','x86')] [string[]] $Abi = @('arm64-v8a')
)
$ErrorActionPreference = 'Stop'
$imgui = Join-Path $PSScriptRoot 'dearimgui'
$renderer = Join-Path $imgui 'backends'
$targets = @{ 'arm64-v8a'='aarch64'; 'x86_64'='x86_64'; 'x86'='i686' }
$bin = Join-Path $Ndk 'toolchains/llvm/prebuilt/windows-x86_64/bin'
$sources = @('imgui.cpp','imgui_draw.cpp','imgui_widgets.cpp','imgui_tables.cpp','imgui_demo.cpp') |
    ForEach-Object { Join-Path $imgui $_ }
$runtimeFlags = @()
if ($StaticCpp) { $runtimeFlags += '-static-libstdc++' }
foreach ($target in $Abi) {
    $cc = Join-Path $bin ($targets[$target] + '-linux-android24-clang++.cmd')
    $dest = Join-Path $Output $target
    New-Item -ItemType Directory -Force $dest | Out-Null
    & $cc @runtimeFlags -shared -fPIC -O2 -std=c++17 -DIMGUI_IMPL_OPENGL_ES3 -DIMGUI_USE_WCHAR32 -DAGOV_SCRIPT_IMGUI "-I$PSScriptRoot/../../sdk/imgui" "-I$imgui" "-I$renderer" @sources `
        "$PSScriptRoot/cimgui.cpp" "$PSScriptRoot/render.cpp" "$renderer/imgui_impl_opengl3.cpp" -lEGL -lGLESv3 -landroid -llog `
        '-Wl,--no-undefined' '-Wl,-z,max-page-size=16384' '-Wl,-z,common-page-size=16384' `
        '-Wl,-soname,libagov_script_imgui.so' -o (Join-Path $dest 'libagov_script_imgui.so')
    if ($LASTEXITCODE -ne 0) { throw "ImGui build failed for $target" }
}
