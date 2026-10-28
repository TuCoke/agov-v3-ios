# 默认使用独立端口和 v2 数据目录，防止与旧版实例争用。
param([string]$Address = "127.0.0.1:9092")
$ErrorActionPreference = "Stop"
$v2Root = (Resolve-Path (Join-Path $PSScriptRoot "../..")).Path
$previousWorkspace = $env:GOWORK
Push-Location $v2Root
try {
  $env:GOWORK = Join-Path $v2Root "go.work"
  & go run -mod=readonly ./server/cmd/server -addr $Address -web (Join-Path $v2Root "server/web")
  if ($LASTEXITCODE -ne 0) { throw "v2 服务启动失败" }
} finally { Pop-Location; $env:GOWORK = $previousWorkspace }
