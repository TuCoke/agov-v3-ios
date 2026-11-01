# 打包 Gomaton agent 的 KernelSU/Magisk 通用模块(自包含,从仓库取料)。
#
# token 默认【留空】—— 打一个通用包,每台手机装好后在模块 WebUI 里填自己的 token,
# 不用为每台重打包。server 默认走 VPS,可用 -Server 改。
#
# 用法:
#   powershell -File pack-module.ps1                       # 通用包(token 空,连 VPS)
#   powershell -File pack-module.ps1 -Server ws://192.168.1.5:9091/agent   # 改连本机/局域网
#   powershell -File pack-module.ps1 -Token abc123         # 想直接把 token 焊进包也行
param(
  [string]$Server = 'wss://frpc.api-y.cn/agent',
  [string]$Token  = '',
  [string]$Out    = "$PSScriptRoot\dist\gomaton-agent.zip"
)
$ErrorActionPreference = 'Stop'
$repo  = Split-Path $PSScriptRoot -Parent          # E:\Code\autogov1
# 【唯一来源 = v2】内核取自 v2\dist(构建产物),.so/模型取自 v2\device\android\resources。
# 原来读的是 v1 的 ..\agent —— 于是模块里打的是 v1 老内核,和 v2 热更新/APK 又是两份,
# 装完怎么都不一致。v1 目录只作历史参考,不再被任何人读取。
$v2    = Join-Path $repo 'v2'
$kern  = Join-Path $v2 'dist'
$res   = Join-Path $v2 'device\android\resources'
if (-not (Test-Path "$kern\agent-arm64.bin")) {
  throw "缺 $kern\agent-arm64.bin —— 先跑 buildsh\lib\build.ps1 -Task agent-arm64"
}

# --- 组 payload(agent.bin + 4 个 arm64 .so + models 改成 agent 硬编码的最终名) ---
$pl = Join-Path $env:TEMP ('gomaton-payload-' + [guid]::NewGuid().ToString('N').Substring(0,8))
New-Item -ItemType Directory -Force (Join-Path $pl 'models') | Out-Null
Copy-Item "$kern\agent-arm64.bin" "$pl\agent.bin" -Force
Copy-Item "$res\libs\arm64-v8a\*.so" $pl -Force
Copy-Item "$res\models\yolo\yolov8n.bin"   "$pl\models\yolov8n.bin"   -Force
Copy-Item "$res\models\yolo\yolov8n.param" "$pl\models\yolov8n.param" -Force
Copy-Item "$res\models\ocr\det.bin"        "$pl\models\ocr_det.bin"   -Force
Copy-Item "$res\models\ocr\det.param"      "$pl\models\ocr_det.param" -Force
Copy-Item "$res\models\ocr\rec.bin"        "$pl\models\ocr_rec.bin"   -Force
Copy-Item "$res\models\ocr\rec.param"      "$pl\models\ocr_rec.param" -Force
# framework 桥:注入/剪贴板/输入法的 Java 侧实现。service.sh 会把它补到 <dir>/utils.dex,
# 缺了它 v2 内核的点击/输入会退化成 shell 兜底(甚至不可用),而且不会报错。
if (Test-Path "$res\utils.dex") { Copy-Item "$res\utils.dex" "$pl\utils.dex" -Force } else { Write-Host "  [警告] 缺 $res\utils.dex" }
# 版本号随包带:开机脚本据此判断"要不要覆盖已装内核" —— 没有它就只能每次开机盲覆盖,
# 热更新过得去的版本重启一次就被打回旧版(最典型的"更新活不过重启")。
# 版本号来源:取最新那份 kernel-<版本>-arm64.bin.manifest.json(agent-arm64.bin 就是它的副本)。
# 没有版本号,开机脚本就只能盲覆盖已装内核 —— 热更新会被重启打回旧版。
$man = Get-ChildItem (Join-Path $kern 'kernel-*-arm64.bin.manifest.json') -ErrorAction SilentlyContinue |
       Sort-Object LastWriteTime -Descending | Select-Object -First 1
if ($man) {
  $v = (Get-Content $man.FullName -Raw | ConvertFrom-Json).version
  if ($v) {
    Set-Content -Path "$pl\version.txt" -Value $v -NoNewline -Encoding ascii
    Write-Host "  内核版本 = $v"
  }
} else {
  Write-Host "  [警告] 找不到 arm64 内核 manifest,模块将没有版本号(开机时无法判断要不要覆盖)"
}

# --- 调 build-magisk.ps1 打 zip(含 module.prop/service.sh/webroot/META-INF,已处理 LF+正斜杠)---
New-Item -ItemType Directory -Force (Split-Path $Out) | Out-Null
& "$PSScriptRoot\build-magisk.ps1" -Payload $pl -Server $Server -Token $Token -Out $Out
Remove-Item $pl -Recurse -Force -ErrorAction SilentlyContinue

Write-Host ""
Write-Host "==================================================================="
Write-Host " 打包完成 => $Out"
Write-Host " 给别的手机用:"
Write-Host "  1) 把这个 zip 拷到手机(或用同目录 install-to-phone 脚本走 adb)"
Write-Host "  2) 在 ReSukiSU/KernelSU 管理器里「安装模块」选它 → 重启"
Write-Host "  3) 开机后在管理器打开 Gomaton 模块的 WebUI,填这台手机的 token,保存即连"
Write-Host "==================================================================="
