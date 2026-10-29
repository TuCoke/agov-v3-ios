# 仅安装 v2 自己的制品；默认不启动内核，不覆盖旧版设备目录。
param(
  [Parameter(Mandatory=$true)][string]$Device,
  [ValidateSet("arm64-v8a","x86_64","x86","armeabi-v7a")][string]$Abi="arm64-v8a",
  [string]$Adb="adb",
  [string]$RemoteDirectory="/data/local/tmp/autogov2",
  [string]$Server="",
  [switch]$Start
)
$ErrorActionPreference="Stop"
$v2Root=(Resolve-Path (Join-Path $PSScriptRoot "../..")).Path
if ($RemoteDirectory -notmatch '^/data/local/tmp/[A-Za-z0-9_-]+$') {throw "设备目录必须是 /data/local/tmp 下的独立目录"}
$suffix=@{"arm64-v8a"="arm64";"x86_64"="amd64";"x86"="386";"armeabi-v7a"="arm"}[$Abi]
$binary=Join-Path $v2Root "dist/agent-$suffix.bin"
$native=Join-Path $v2Root "device/android/resources/libs/$Abi"
$files=@($binary)
foreach($name in @("libopencv_java4.so","libyolo.so","libppocr.so","libc++_shared.so")){$files+=Join-Path $native $name}
foreach($file in $files){if(-not(Test-Path -LiteralPath $file -PathType Leaf)){throw "缺少 v2 制品: $file"}}
$models=@{
  "yolo/yolov8n.param"="yolov8n.param";"yolo/yolov8n.bin"="yolov8n.bin"
  "ocr/det.param"="ocr_det.param";"ocr/det.bin"="ocr_det.bin"
  "ocr/rec.param"="ocr_rec.param";"ocr/rec.bin"="ocr_rec.bin"
}
foreach($source in $models.Keys){if(-not(Test-Path -LiteralPath (Join-Path $v2Root "device/android/resources/models/$source") -PathType Leaf)){throw "缺少模型: $source"}}
if($Start -and ($Server -notmatch '^wss?://' -or [string]::IsNullOrEmpty($env:AUTOGO_V2_AGENT_TOKEN))){throw "启动需要服务端 URL 和 AUTOGO_V2_AGENT_TOKEN"}
function Invoke-Adb([string[]]$Arguments){& $Adb -s $Device @Arguments;if($LASTEXITCODE -ne 0){throw "ADB 操作失败，已停止后续步骤"}}
Invoke-Adb @("shell","mkdir","-p",$RemoteDirectory)
Invoke-Adb @("shell","chmod","700",$RemoteDirectory)
Invoke-Adb @("push",$binary,"$RemoteDirectory/agent.bin")
foreach($file in $files | Select-Object -Skip 1){Invoke-Adb @("push",$file,"$RemoteDirectory/$(Split-Path -Leaf $file)")}
foreach($source in $models.Keys){Invoke-Adb @("push",(Join-Path $v2Root "device/android/resources/models/$source"),"$RemoteDirectory/$($models[$source])")}
Invoke-Adb @("shell","chmod","700","$RemoteDirectory/agent.bin")
Invoke-Adb @("push",(Join-Path $PSScriptRoot "watchdog.sh"),"$RemoteDirectory/watchdog.sh")
Invoke-Adb @("shell","chmod","700","$RemoteDirectory/watchdog.sh")
if($Start){
  # 设备端 shell 参数逐项引用，不允许 URL 或口令成为额外 shell 命令。
  function Quote-Remote([string]$Value){
    $single=[string][char]39
    $replacement=$single+[char]34+$single+[char]34+$single
    return $single+$Value.Replace($single,$replacement)+$single
  }
  $remote=Quote-Remote $RemoteDirectory
  $url=Quote-Remote $Server
  $token=Quote-Remote $env:AUTOGO_V2_AGENT_TOKEN
  Invoke-Adb @("shell","command -v flock >/dev/null 2>&1")
  Invoke-Adb @("shell","cd $remote && nohup sh ./watchdog.sh $remote -server $url -token $token >watchdog.log 2>&1 </dev/null &")
}
Write-Host "v2 安装完成：$RemoteDirectory；旧版目录保留。"
