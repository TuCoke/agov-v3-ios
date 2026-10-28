# run-local.ps1 —— 本地一键起服务端(SQLite)+ 给 USB 手机做 adb reverse + 开控制台
#
# 形态:一个文件夹 = localserver.exe + 一个 autogov.db(自动建)+ agent payload。
# 服务端本地 127:9091、SQLite 存储、空 token 匿名进首个租户(单租户,本地自用)。
# 手机端 agent 连 ws://127.0.0.1:9091/agent,靠 adb reverse 打到本机服务端 ——
# 127 是设备自己的回环,永不变,ROM 刷一次就通用(见 docs/memory/rom-inject-tiffany-progress)。
#
# 用法:双击同目录的「本地服务端.bat」,或直接 pwsh -File run-local.ps1
param(
  [int]$Port = 9091,
  [string]$Exe,                       # localserver/autogov-server 可执行;默认在本脚本同目录找
  [string]$Adb,                       # adb 路径;默认找同目录 tools\adb\adb.exe,再退 PATH
  [switch]$NoConsole                  # 只起服务端,不自动开控制台
)
$ErrorActionPreference = 'Stop'
$Here = Split-Path -Parent $MyInvocation.MyCommand.Path

# --- 定位可执行 ---
if (-not $Exe) {
  foreach ($n in 'localserver.exe','autogov-server.exe') {
    $p = Join-Path $Here $n; if (Test-Path $p) { $Exe = $p; break }
  }
}
if (-not $Exe -or -not (Test-Path $Exe)) { Write-Host "[X] 找不到 localserver.exe / autogov-server.exe(和本脚本放同目录)"; exit 1 }

# --- 数据目录 + SQLite 库(file: 前缀 → store 走 SQLite 后端)---
$DataDir = Join-Path $Here 'data'
New-Item -ItemType Directory -Force $DataDir | Out-Null
$Db = Join-Path $DataDir 'autogov.db'
$env:AUTOGO_V2_MYSQL_DSN = "file:$Db"     # store.Open 按 file: 前缀选 SQLite
$env:AUTOGO_V2_DATA_DIR  = $DataDir       # flows/素材/token.key 落这
Remove-Item Env:AUTOGO_V2_STRICT -ErrorAction SilentlyContinue  # 不设 = 匿名进首个租户(本地)

# --- 起服务端(后台窗口)---
Write-Host "[*] 启动本地服务端 :$Port  (SQLite: $Db)"
$srv = Start-Process -FilePath $Exe -ArgumentList "-addr",":$Port" -WorkingDirectory $Here -PassThru
Start-Sleep -Seconds 2
if ($srv.HasExited) { Write-Host "[X] 服务端启动失败(端口被占?看窗口输出)"; exit 1 }

# --- adb reverse:让每台 USB 手机的 127.0.0.1:9091 打到本机服务端 ---
if (-not $Adb) {
  foreach ($p in (Join-Path $Here 'tools\adb\adb.exe'),(Join-Path $Here 'adb.exe')) { if (Test-Path $p) { $Adb = $p; break } }
  if (-not $Adb) { $c = Get-Command adb -ErrorAction SilentlyContinue; if ($c) { $Adb = $c.Source } }
}
if ($Adb) {
  Write-Host "[*] 给已连的 USB 手机做 adb reverse tcp:$Port"
  & $Adb start-server 2>$null | Out-Null
  (& $Adb devices) -split "`n" | Where-Object { $_ -match '\tdevice$' } | ForEach-Object {
    $sn = ($_ -split "`t")[0]
    & $Adb -s $sn reverse "tcp:$Port" "tcp:$Port" 2>$null | Out-Null
    Write-Host "    reverse: $sn"
  }
} else {
  Write-Host "[!] 没找到 adb —— 手机需自行确保能连到 127.0.0.1:$Port(USB 场景才需要 reverse)"
}

# --- 开控制台 ---
if (-not $NoConsole) {
  $ui = Join-Path $Here 'AutoAgent云控台.exe'
  if (Test-Path $ui) { Write-Host "[*] 打开桌面控制台"; Start-Process $ui }
  else { Write-Host "[*] 浏览器打开 http://127.0.0.1:$Port/"; Start-Process "http://127.0.0.1:$Port/" }
}
Write-Host "[OK] 本地服务端在跑(PID $($srv.Id))。关掉那个服务端窗口即停止。"
