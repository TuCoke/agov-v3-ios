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
$agent = Join-Path $repo 'agent'
if (-not (Test-Path "$agent\agent.bin")) {
  throw "缺 $agent\agent.bin —— 先在仓库根跑 `aa build` 编出 arm64 的 agent.bin"
}

# --- 从仓库组 payload(agent.bin + 4 个 arm64 .so + models 改成 agent 硬编码的最终名) ---
$pl = Join-Path $env:TEMP ('gomaton-payload-' + [guid]::NewGuid().ToString('N').Substring(0,8))
New-Item -ItemType Directory -Force (Join-Path $pl 'models') | Out-Null
Copy-Item "$agent\agent.bin" $pl -Force
Copy-Item "$agent\resources\libs\arm64-v8a\*.so" $pl -Force
Copy-Item "$agent\resources\models\yolo\yolov8n.bin"   "$pl\models\yolov8n.bin"   -Force
Copy-Item "$agent\resources\models\yolo\yolov8n.param" "$pl\models\yolov8n.param" -Force
Copy-Item "$agent\resources\models\ocr\det.bin"        "$pl\models\ocr_det.bin"   -Force
Copy-Item "$agent\resources\models\ocr\det.param"      "$pl\models\ocr_det.param" -Force
Copy-Item "$agent\resources\models\ocr\rec.bin"        "$pl\models\ocr_rec.bin"   -Force
Copy-Item "$agent\resources\models\ocr\rec.param"      "$pl\models\ocr_rec.param" -Force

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
