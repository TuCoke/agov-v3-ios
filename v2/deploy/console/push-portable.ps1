# 便携包推送：把 zip 传到站点 /exeApk/，更新 downloads.json 的 size/updatedAt，再验公网。
#
# 【为什么单独一个脚本】打包（build-portable.ps1）和发布是两件事：
# 本地打包不需要网络和密钥；发布会碰服务器。分开之后，只打包的人不会被密钥卡住。
#
# 两种传输方式，自动选：
#   1. 默认：系统自带 scp/ssh（Windows 10+ 都有）。密钥有口令时会在控制台提示输入一次。
#   2. 自动：设置了 AGOV_PUSH_PYTHON + AGOV_SSH_PASSPHRASE 时走 python paramiko，
#      适合无人值守/双击 bat 不想手输口令的场景。这两个变量只在当前会话里，不写进仓库。
#
# 用法：
#   powershell -ExecutionPolicy Bypass -File push-portable.ps1
#   powershell -ExecutionPolicy Bypass -File push-portable.ps1 -Zip "E:\...\xxx.zip"
#   powershell -ExecutionPolicy Bypass -File push-portable.ps1 -DownloadId win-console -DryRun

param(
  [string]$Zip = "",
  [string]$DownloadId = "win-console",
  [string]$SshHost = "49.235.187.13",
  [string]$SshUser = "root",
  [string]$SshKey = "",
  [string]$SiteRoot = "/opt/1panel/www/sites/frpc.api-y.cn/index",
  [string]$PublicBase = "https://frpc.api-y.cn",
  [switch]$DryRun
)

$ErrorActionPreference = "Stop"
$v2 = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)

if (-not $SshKey) { $SshKey = Join-Path $env:USERPROFILE ".ssh\agov_vm" }
if (-not (Test-Path $SshKey)) { throw "找不到 SSH 密钥: $SshKey（用 -SshKey 指定）" }

if (-not $Zip) {
  $Zip = Get-ChildItem (Join-Path $v2 "dist") -File -Filter "AutoAgent云控台-便携版-*-win-x64.zip" `
    -ErrorAction SilentlyContinue | Sort-Object LastWriteTime -Descending |
    Select-Object -First 1 -ExpandProperty FullName
}
if (-not $Zip -or -not (Test-Path $Zip)) { throw "找不到便携包 zip（先跑 build-portable.ps1）" }

$name = Split-Path $Zip -Leaf
$sizeBytes = (Get-Item $Zip).Length
$sizeMB = "{0:N1} MB" -f ($sizeBytes / 1MB)
$remoteZip = "$SiteRoot/exeApk/$name"
$web = "$SiteRoot/web"

Write-Host ""
Write-Host "[推送] $name  ($sizeMB)" -ForegroundColor Cyan
Write-Host "       -> ${SshHost}:$remoteZip" -ForegroundColor DarkGray
if ($DryRun) {
  Write-Host "       (-DryRun：只看路径，不传文件)" -ForegroundColor Yellow
  return
}

# downloads.json 的更新在服务器上做：只改一个字段，不必把文件拉回本地。
$updatePy = @"
import io, json, time
p = '$web/downloads.json'
d = json.load(io.open(p, encoding='utf-8'))
ts = time.strftime('%Y-%m-%dT%H:%M:%S+08:00')
for it in d.get('items', []):
    if it.get('id') == '$DownloadId':
        it['size'] = '$sizeMB'
        it['updatedAt'] = ts
d['updatedAt'] = ts
io.open(p, 'w', encoding='utf-8').write(json.dumps(d, ensure_ascii=False, indent=2) + '\n')
print('downloads.json updated')
"@

$pyExe = $env:AGOV_PUSH_PYTHON
$pass = $env:AGOV_SSH_PASSPHRASE
$useParamiko = ($pyExe -and $pass -and (Test-Path $pyExe))

if ($useParamiko) {
  # ---------- 方式 2：paramiko（无人值守） ----------
  Write-Host "       传输方式: python paramiko" -ForegroundColor DarkGray
  $helper = @"
import os, sys, warnings
warnings.filterwarnings('ignore')
import paramiko

host, user, key_path, passphrase, local_zip, remote_zip, update_py, web_dir = sys.argv[1:9]
k = paramiko.Ed25519Key.from_private_key_file(key_path, password=passphrase)
c = paramiko.SSHClient(); c.set_missing_host_key_policy(paramiko.AutoAddPolicy())
c.connect(host, 22, user, pkey=k, timeout=30)
sf = c.open_sftp(); sf.put(local_zip, remote_zip)
# 【必须用 sftp 写远端文件】直接 open('/tmp/...') 写的是本机 /tmp，
# 远端执行时自然报 "can't open file"。这个坑实测踩过一次。
with sf.open('/tmp/update-downloads.py', 'w') as f:
    f.write(update_py)
sf.close()
print('uploaded', remote_zip)

_, o, e = c.exec_command('python3 /tmp/update-downloads.py && rm -f /tmp/update-downloads.py', timeout=60)
print((o.read().decode(errors='replace') + e.read().decode(errors='replace')).strip())
c.close()
"@
  $helperPath = Join-Path $env:TEMP ("push-portable-" + [guid]::NewGuid().ToString("N") + ".py")
  Set-Content -Path $helperPath -Value $helper -Encoding UTF8
  & $pyExe $helperPath $SshHost $SshUser $SshKey $pass $Zip $remoteZip $updatePy $web
  Remove-Item $helperPath -Force -ErrorAction SilentlyContinue
  if ($LASTEXITCODE -ne 0) { throw "paramiko 推送失败（退出码 $LASTEXITCODE）" }
} else {
  # ---------- 方式 1：scp / ssh ----------
  Write-Host "       传输方式: scp/ssh（密钥有口令时会提示输入一次）" -ForegroundColor DarkGray
  & scp -i $SshKey -o StrictHostKeyChecking=accept-new "$Zip" "${SshUser}@${SshHost}:$remoteZip"
  if ($LASTEXITCODE -ne 0) { throw "scp 失败（退出码 $LASTEXITCODE）" }

  $tmpPy = Join-Path $env:TEMP ("update-downloads-" + [guid]::NewGuid().ToString("N") + ".py")
  Set-Content -Path $tmpPy -Value $updatePy -Encoding UTF8
  & scp -i $SshKey -o StrictHostKeyChecking=accept-new $tmpPy "${SshUser}@${SshHost}:/tmp/update-downloads.py"
  if ($LASTEXITCODE -ne 0) { throw "上传 metadata 脚本失败" }
  & ssh -i $SshKey "${SshUser}@${SshHost}" "python3 /tmp/update-downloads.py && rm -f /tmp/update-downloads.py && chmod 644 '$remoteZip'"
  Remove-Item $tmpPy -Force -ErrorAction SilentlyContinue
  if ($LASTEXITCODE -ne 0) { throw "远程更新 downloads.json 失败" }
}

# ---------- 公网验证 ----------
Write-Host ""
Write-Host "[验证]" -ForegroundColor Cyan
$encoded = [uri]::EscapeDataString($name)
$head = & curl.exe -sSI --max-time 30 "$PublicBase/exeApk/$encoded"
$code = ($head | Select-String -Pattern 'HTTP/\S+\s+(\d+)').Matches.Groups[1].Value
$len = ($head | Select-String -Pattern 'Content-Length:\s*(\d+)').Matches.Groups[1].Value
Write-Host ("  zip -> HTTP " + $code + "  Content-Length " + $len) -ForegroundColor DarkGray
if ($len -and [int64]$len -ne $sizeBytes) { throw "公网大小不一致：服务器 $len / 本地 $sizeBytes" }

$json = & curl.exe -sS --max-time 15 "$PublicBase/downloads.json" | ConvertFrom-Json
$entry = $json.items | Where-Object { $_.id -eq $DownloadId }
if ($entry) {
  Write-Host ("  downloads.json: id=" + $entry.id + "  size=" + $entry.size + "  updatedAt=" + $entry.updatedAt) -ForegroundColor DarkGray
}

Write-Host ""
Write-Host "推送完成：$name（$sizeMB）" -ForegroundColor Green
