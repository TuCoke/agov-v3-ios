param([string]$ToolchainRoot = 'D:/Program Files/OpenIDEA')
$ErrorActionPreference = 'Stop'
$root = [IO.Path]::GetFullPath("$PSScriptRoot/..")
. "$PSScriptRoot/ios_toolchain.ps1"
$native = "$root/ios/imgui"
$core = "$native/dearimgui"
$binding = "$root/ios/sdk/imgui"
$out = "$root/out/ios/imgui"
[IO.Directory]::CreateDirectory($out) | Out-Null
$flags = @('-target','arm64-apple-ios13.0','-isysroot',$sdk,"-I$sdk/usr/include/c++/v1", "-F$sdk/System/Library/SubFrameworks",'-std=c++17','-O2','-DIMGUI_USE_WCHAR32',"-I$core","-I$binding/includes")
$sources = @('imgui.cpp','imgui_draw.cpp','imgui_tables.cpp','imgui_widgets.cpp','imgui_demo.cpp','imgui_impl_metal.mm') | ForEach-Object { "$core/$_" }
$sources += "$native/cimgui.cpp","$native/renderer.mm","$native/bindings/wrapper.cpp","$native/bindings/util.cpp","$native/bindings/structs_accessor.cpp"
$objects = foreach ($source in $sources) {
    $obj = Join-Path $out ([IO.Path]::GetFileName($source) + '.o')
    $extra = @()
    if ($source.EndsWith('.mm')) { $extra += '-fobjc-arc','-fblocks' }
    if ($source.StartsWith("$native/bindings/")) { $extra += '-DCIMGUI_DEFINE_ENUMS_AND_STRUCTS' }
    & $clangxx @flags @extra -c $source -o $obj
    if ($LASTEXITCODE) { throw "iOS ImGui compile failed: $source" }
    $obj
}
& $ar rcs "$out/libagov_imgui.a" @objects
if ($LASTEXITCODE) { throw "iOS ImGui archive failed" }
