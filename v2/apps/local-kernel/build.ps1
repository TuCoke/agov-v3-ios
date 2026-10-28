param([string]$Abi="arm64-v8a")
$ErrorActionPreference="Stop"
$v2Root=(Resolve-Path (Join-Path $PSScriptRoot "../..")).Path
& (Join-Path $v2Root "deploy/build/build.ps1") -Target local-kernel -Abi $Abi
if ($LASTEXITCODE -ne 0) { throw "单机内核构建失败" }
$names=@{"arm64-v8a"="arm64";"x86_64"="amd64";"x86"="386";"armeabi-v7a"="arm"}
Copy-Item -LiteralPath (Join-Path $v2Root ("dist/kernel-"+$names[$Abi]+".bin")) -Destination $PSScriptRoot -Force
