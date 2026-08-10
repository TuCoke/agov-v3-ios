<#
.SYNOPSIS
  从 APK 提取 deeplink(URL Scheme)清单 —— 权威来源是 AndroidManifest,不是网上搜的资料。

.DESCRIPTION
  网上流传的 scheme 列表往往过时或混版本(小红书就同时存在 xhsdiscover / xhsdiscovery 两种写法)。
  这个脚本直接读 APK 里注册的 intent-filter,得到的是【这个版本真实支持的】入口。

  深链的价值:绕开 UI 导航。闲鱼脚本用 fleamarket://simple_post/ 直达发布页,
  省掉五六步点击 = 少五六个失败点。同理小红书 search/result?keyword= 一步顶三步。

  注意:manifest 只给到 scheme + host + path 前缀。很多 App 在代码里做二次路由
  (manifest 只注册 scheme,具体路径在代码里 switch),那部分要反编译才看得到。

.PARAMETER Package
  设备上已安装的包名,自动 pull 出 APK。如 com.xingin.xhs

.PARAMETER Apk
  直接指定本地 APK 路径(与 -Package 二选一)

.PARAMETER Serial
  adb 设备序列号(多设备时需要)

.EXAMPLE
  .\extract-scheme.ps1 -Package com.xingin.xhs
  .\extract-scheme.ps1 -Apk D:\xhs.apk
#>
param(
  [string]$Package,
  [string]$Apk,
  [string]$Serial,
  [string]$Adb = "E:\leidian\LDPlayer9\adb.exe",
  [switch]$Raw          # 同时输出原始 manifest,便于人工核对
)

$ErrorActionPreference = "Stop"

# ---- 找 aapt(SDK build-tools;取版本号最大的那个)----
$sdk = if ($env:ANDROID_HOME) { $env:ANDROID_HOME } else { "C:\Users\Public\android-sdk" }
$aapt = Get-ChildItem "$sdk\build-tools" -Directory -ErrorAction SilentlyContinue |
        Sort-Object Name -Descending |
        ForEach-Object { Join-Path $_.FullName "aapt.exe" } |
        Where-Object { Test-Path $_ } | Select-Object -First 1
if (-not $aapt) { throw "找不到 aapt。请装 Android SDK build-tools,或设 ANDROID_HOME。" }

# ---- 拿到 APK ----
$tmp = $null
if ($Package) {
  $sArg = if ($Serial) { @("-s", $Serial) } else { @() }
  # 一个包可能有多个 split APK,base 才带 manifest 的主体
  $paths = & $Adb @sArg shell "pm path $Package" 2>&1 | ForEach-Object { ($_ -replace '^package:', '').Trim() } | Where-Object { $_ }
  if (-not $paths) { throw "设备上找不到包 $Package(装了吗?adb 连着吗?)" }
  $base = $paths | Where-Object { $_ -match 'base\.apk$' } | Select-Object -First 1
  if (-not $base) { $base = $paths[0] }
  $tmp = Join-Path $env:TEMP "$Package.apk"
  Write-Host ">>> 从设备拉取: $base" -ForegroundColor Cyan
  & $Adb @sArg pull $base $tmp | Out-Null
  $Apk = $tmp
}
if (-not $Apk -or -not (Test-Path $Apk)) { throw "需要 -Package 或 -Apk" }

Write-Host (">>> 解析: {0} ({1:N1} MB)" -f $Apk, ((Get-Item $Apk).Length/1MB)) -ForegroundColor Cyan

# ---- dump manifest ----
$xml = & $aapt dump xmltree $Apk AndroidManifest.xml 2>&1
if ($LASTEXITCODE -ne 0) { throw "aapt 解析失败:$xml" }

# ---- 状态机解析:靠缩进判断层级,收集每个 intent-filter 里的 data 项 ----
# aapt 输出形如:
#   E: activity (line=..)
#     A: android:name(0x..)="com.x.Y"
#     E: intent-filter (line=..)
#       E: data (line=..)
#         A: android:scheme(0x..)="xhsdiscover"
$results = @()
$curActivity = ""
$inFilter = $false
$filterDepth = -1
$browsable = $false
$viewAction = $false
$datas = @()

function Flush() {
  if ($inFilter -and $datas.Count -gt 0 -and $viewAction) {
    foreach ($d in $datas) {
      if (-not $d.scheme) { continue }   # 没 scheme 的是 http/mime 过滤,不是 deeplink
      $results += [pscustomobject]@{
        Scheme    = $d.scheme
        Host      = $d.host
        Path      = $d.path
        Activity  = $curActivity
        Browsable = $browsable
      }
    }
  }
  $script:inFilter = $false; $script:datas = @(); $script:browsable = $false; $script:viewAction = $false
}

foreach ($line in $xml) {
  $indent = ($line -replace '^(\s*).*$', '$1').Length

  if ($line -match '^\s*E: activity(-alias)? ') { Flush; $curActivity = ""; continue }
  if ($line -match '^\s*A: android:name\S*="([^"]+)"' -and -not $inFilter -and -not $curActivity) {
    $curActivity = $Matches[1]; continue
  }
  if ($line -match '^\s*E: intent-filter') { Flush; $inFilter = $true; $filterDepth = $indent; continue }
  if ($inFilter -and $indent -le $filterDepth -and $line -match '^\s*E: ') { Flush }

  if ($inFilter) {
    if ($line -match 'android:name\S*="android\.intent\.action\.VIEW"')      { $viewAction = $true }
    if ($line -match 'android:name\S*="android\.intent\.category\.BROWSABLE"') { $browsable = $true }
    if ($line -match '^\s*E: data')  { $datas += [pscustomobject]@{ scheme=""; host=""; path="" } }
    if ($datas.Count -gt 0) {
      $d = $datas[-1]
      if ($line -match 'android:scheme\S*="([^"]+)"') { $d.scheme = $Matches[1] }
      if ($line -match 'android:host\S*="([^"]+)"')   { $d.host   = $Matches[1] }
      if ($line -match 'android:path(Prefix|Pattern)?\S*="([^"]+)"') { $d.path = $Matches[2] }
    }
  }
}
Flush

# ---- 输出 ----
if ($results.Count -eq 0) {
  Write-Host "没解析到 deeplink。可能这个 App 的路由全在代码里(manifest 只注册 scheme),需要反编译看。" -ForegroundColor Yellow
} else {
  Write-Host "`n=== 可用 deeplink($($results.Count) 条)===" -ForegroundColor Green
  $results | Sort-Object Scheme, Host, Path -Unique | ForEach-Object {
    $url = "$($_.Scheme)://$($_.Host)$($_.Path)"
    "{0,-52} {1}" -f $url, $_.Activity
  }
  Write-Host "`n=== scheme 汇总 ===" -ForegroundColor Green
  $results | Group-Object Scheme | Sort-Object Count -Descending | ForEach-Object {
    "  {0,-20} {1} 条" -f $_.Name, $_.Count
  }
  Write-Host "`n提示:实际能否跳转要真机验证 ——" -ForegroundColor DarkGray
  Write-Host "  adb shell am start -a android.intent.action.VIEW -d `"scheme://host/path`"" -ForegroundColor DarkGray
}

if ($Raw) {
  $out = Join-Path (Split-Path $Apk) "manifest-dump.txt"
  $xml | Out-File $out -Encoding UTF8
  Write-Host "`n原始 manifest 已存: $out" -ForegroundColor Cyan
}

if ($tmp -and (Test-Path $tmp)) { Remove-Item $tmp -Force -ErrorAction SilentlyContinue }
