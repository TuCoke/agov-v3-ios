# 便携包 / 安装包 推送：把 zip 和 setup.exe 传到站点 /exeApk/，更新 downloads.json，再验公网。
#
# 【为什么一次推两个】
# 下载中心的 Windows 一栏有两条：便携版（zip）和安装版（exe）。
# 只推一个的话，另一条会停在旧版本 —— 用户看到的就是"新旧混着"，所以默认一起推。
#
# 两种传输方式，自动选：
#   1. 默认：系统自带 scp/ssh（Windows 10+ 都有）。密钥有口令时会在控制台提示一次。
#   2. 设置 AGOV_PUSH_PYTHON + AGOV_SSH_PASSPHRASE 时走 python paramiko（无人值守）。
#
# 用法：
#   powershell -ExecutionPolicy Bypass -File push-portable.ps1
#   powershell -ExecutionPolicy Bypass -File push-portable.ps1 -Only zip
#   powershell -ExecutionPolicy Bypass -File push-portable.ps1 -Only exe -DryRun

param(
  [ValidateSet("all", "zip", "exe")][string]$Only = "all",
  [string]$SshHost = "49.235.187.13",
  [string]$SshUser = "root",
  [string]$SshKey = "",
  [string]$SiteRoot = "/opt/1panel/www/sites/frpc.api-y.cn/index",
  [string]$PublicBase = "https://frpc.api-y.cn",
  [switch]$DryRun
)

$ErrorActionPreference = "Stop"
$v2 = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
$dist = Join-Path $v2 "dist"

if (-not $SshKey) { $SshKey = Join-Path $env:USERPROFILE ".ssh\agov_vm" }
if (-not (Test-Path $SshKey)) { throw "找不到 SSH 密钥: $SshKey（用 -SshKey 指定）" }

# 产物 → downloads.json 里的条目 id。两条必须同时是最新，所以默认一起推。
$zip = Get-ChildItem $dist -File -Filter "AutoAgent云控台-便携版-*-win-x64.zip" -ErrorAction SilentlyContinue |
  Sort-Object LastWriteTime -Descending | Select-Object -First 1 -ExpandProperty FullName
$exe = Get-ChildItem $dist -File -Filter "AutoAgent云控台-安装版-*-win-x64.exe" -ErrorAction SilentlyContinue |
  Sort-Object LastWriteTime -Descending | Select-Object -First 1 -ExpandProperty FullName

$artifacts = @()
if (($Only -eq "all" -or $Only -eq "zip") -and $zip) { $artifacts += [pscustomobject]@{ Kind = "zip"; Path = $zip; Id = "win-console" } }
if (($Only -eq "all" -or $Only -eq "exe") -and $exe) { $artifacts += [pscustomobject]@{ Kind = "exe"; Path = $exe; Id = "win-installer" } }
if ($artifacts.Count -eq 0) {
  throw "没有可推送的产物（先跑 build-portable.bat / build-installer.bat）"
}
if ($Only -eq "all" -and (-not $zip -or -not $exe)) {
  Write-Host "! 只找到一部分产物，缺的那条不会更新：" -ForegroundColor Yellow
  if (-not $zip) { Write-Host "    便携版 zip 缺失（build-portable.bat）" -ForegroundColor Yellow }
  if (-not $exe) { Write-Host "    安装版 exe 缺失（build-installer.bat）" -ForegroundColor Yellow }
}

$remoteDir = "$SiteRoot/exeApk"
$web = "$SiteRoot/web"

Write-Host ""
foreach ($a in $artifacts) {
  $name = Split-Path $a.Path -Leaf
  $mb = "{0:N1} MB" -f ((Get-Item $a.Path).Length / 1MB)
  Write-Host ("[推送] {0}  ({1})  ->  downloads.json:{2}" -f $name, $mb, $a.Id) -ForegroundColor Cyan
}
Write-Host "       服务器: ${SshHost}:$remoteDir/" -ForegroundColor DarkGray
if ($DryRun) { Write-Host "       (-DryRun：只看路径，不传文件)" -ForegroundColor Yellow; return }

# ---------- 服务器端更新 downloads.json ----------
# 在服务器上改：只动两个字段，不必把文件拉回本地。
$pairs = @()
foreach ($a in $artifacts) {
  $pairs += ("{0}|{1}|{2}" -f $a.Id, (Split-Path $a.Path -Leaf), ("{0:N1} MB" -f ((Get-Item $a.Path).Length / 1MB)))
}
$updatePy = @"
import io, json, time
p = '$web/downloads.json'
d = json.load(io.open(p, encoding='utf-8'))
ts = time.strftime('%Y-%m-%dT%H:%M:%S+08:00')
for pair in '''$($pairs -join ";")'''.split(';'):
    if not pair.strip():
        continue
    did, fname, size = pair.split('|')
    hit = False
    for it in d.get('items', []):
        if it.get('id') == did:
            it['url'] = '/exeApk/' + fname
            it['size'] = size
            it['state'] = 'ready'
            it['ver'] = 'v0.1.5'
            it['updatedAt'] = ts
            hit = True
    print(('updated ' if hit else 'no-such-id ') + did)
d['updatedAt'] = ts
io.open(p, 'w', encoding='utf-8').write(json.dumps(d, ensure_ascii=False, indent=2) + '\n')
"@

$pyExe = $env:AGOV_PUSH_PYTHON
$pass = $env:AGOV_SSH_PASSPHRASE
$useParamiko = ($pyExe -and $pass -and (Test-Path $pyExe))

if ($useParamiko) {
  Write-Host "       传输方式: python paramiko" -ForegroundColor DarkGray
  $helper = @"
import sys, warnings
warnings.filterwarnings('ignore')
import paramiko

host, user, key_path, passphrase, update_py = sys.argv[1:6]
files = sys.argv[6:]
k = paramiko.Ed25519Key.from_private_key_file(key_path, password=passphrase)
c = paramiko.SSHClient(); c.set_missing_host_key_policy(paramiko.AutoAddPolicy())
c.connect(host, 22, user, pkey=k, timeout=30)
sf = c.open_sftp()
for local, remote in zip(files[0::2], files[1::2]):
    sf.put(local, remote)
    print('uploaded', remote)
# 远端写更新脚本必须走 sftp（直接 open() 写的是本机 /tmp，远端会报 can't open file）
with sf.open('/tmp/update-downloads.py', 'w') as f:
    f.write(update_py)
sf.close()
_, o, e = c.exec_command('python3 /tmp/update-downloads.py && rm -f /tmp/update-downloads.py', timeout=90)
print((o.read().decode(errors='replace') + e.read().decode(errors='replace')).strip())
c.close()
"@
  $helperPath = Join-Path $env:TEMP ("push-portable-" + [guid]::NewGuid().ToString("N") + ".py")
  Set-Content -Path $helperPath -Value $helper -Encoding UTF8
  $args2 = @($helperPath, $SshHost, $SshUser, $SshKey, $pass, $updatePy)
  foreach ($a in $artifacts) { $args2 += $a.Path; $args2 += ($remoteDir + "/" + (Split-Path $a.Path -Leaf)) }
  & $pyExe @args2
  Remove-Item $helperPath -Force -ErrorAction SilentlyContinue
  if ($LASTEXITCODE -ne 0) { throw "paramiko 推送失败（退出码 $LASTEXITCODE）" }
} else {
  Write-Host "       传输方式: scp/ssh（密钥有口令时会提示输入一次）" -ForegroundColor DarkGray
  foreach ($a in $artifacts) {
    & scp -i $SshKey -o StrictHostKeyChecking=accept-new "$($a.Path)" "${SshUser}@${SshHost}:$remoteDir/"
    if ($LASTEXITCODE -ne 0) { throw "scp 失败: $(Split-Path $a.Path -Leaf)" }
  }
  $tmpPy = Join-Path $env:TEMP ("update-downloads-" + [guid]::NewGuid().ToString("N") + ".py")
  Set-Content -Path $tmpPy -Value $updatePy -Encoding UTF8
  & scp -i $SshKey -o StrictHostKeyChecking=accept-new $tmpPy "${SshUser}@${SshHost}:/tmp/update-downloads.py"
  if ($LASTEXITCODE -ne 0) { throw "上传 metadata 脚本失败" }
  & ssh -i $SshKey "${SshUser}@${SshHost}" "python3 /tmp/update-downloads.py && rm -f /tmp/update-downloads.py && chmod 644 $remoteDir/*"
  Remove-Item $tmpPy -Force -ErrorAction SilentlyContinue
  if ($LASTEXITCODE -ne 0) { throw "远程更新 downloads.json 失败" }
}

# ---------- 公网验证 ----------
Write-Host ""
Write-Host "[验证]" -ForegroundColor Cyan
foreach ($a in $artifacts) {
  $name = Split-Path $a.Path -Leaf
  $sizeBytes = (Get-Item $a.Path).Length
  $encoded = [uri]::EscapeDataString($name)
  $head = & curl.exe -sSI --max-time 40 "$PublicBase/exeApk/$encoded"
  $code = ($head | Select-String -Pattern 'HTTP/\S+\s+(\d+)').Matches.Groups[1].Value
  $len = ($head | Select-String -Pattern 'Content-Length:\s*(\d+)').Matches.Groups[1].Value
  Write-Host ("  {0,-52} HTTP {1}  {2,7:N1} MB" -f $name, $code, ([int64]$len / 1MB)) -ForegroundColor DarkGray
  if ($len -and [int64]$len -ne $sizeBytes) { throw "公网大小不一致：$name 服务器 $len / 本地 $sizeBytes" }
}

$json = & curl.exe -sS --max-time 15 "$PublicBase/downloads.json" | ConvertFrom-Json
foreach ($a in $artifacts) {
  $entry = $json.items | Where-Object { $_.id -eq $a.Id }
  if ($entry) {
    Write-Host ("  downloads.json: {0}  ver={1}  size={2}  updatedAt={3}" -f $entry.id, $entry.ver, $entry.size, $entry.updatedAt) -ForegroundColor DarkGray
  }
}

Write-Host ""
Write-Host "推送完成（$($artifacts.Count) 个包）" -ForegroundColor Green
