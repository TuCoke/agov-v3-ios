# patch-config.ps1 —— 把 config.txt 的值覆盖进 firmware.bin 的 CONFIG 区,并重算镜像校验
# ---------------------------------------------------------------------------
# 原理:固件里编了一段 512 字节、开头带 magic "AAGCFG\0\1" 的常量(见 common/appcfg.h)。
# 本脚本在 firmware.bin 里搜到 magic,把它后面的 504 字节覆盖成 config.txt 里的
# "key=value" 文本(补 0)。固件开机把这段当文本读出来 -> 配置在烧录那刻就定死。
# 只用 PowerShell(Windows 自带),不需要 Python / NVS 工具。
#
# ⚠️ 改了镜像字节就必须重算校验,否则 bootloader 验不过 -> 静默软复位死循环
#    (rst:0x3 RTC_SW_SYS_RST,bootloader 日志级别 NONE 一个字不吐;2026-08-30 真板踩坑)。
#    ESP 镜像格式:24 字节头(byte1=段数,byte23=是否追加 SHA256)-> N 个段(8 字节段头+数据)
#    -> 补齐到 16 字节边界减 1 处放 1 字节 XOR 校验(0xEF 起始,异或全部段数据)
#    -> 若 hash_appended,再跟 32 字节 SHA256(覆盖前面全部含校验字节)。
# ---------------------------------------------------------------------------
param(
    [Parameter(Mandatory = $true)][string]$Bin,      # 待覆盖的 firmware.bin(工作副本)
    [Parameter(Mandatory = $true)][string]$CfgFile   # config.txt
)
$ErrorActionPreference = 'Stop'

$SIZE  = 512
$MAGIC = [byte[]](0x41, 0x41, 0x47, 0x43, 0x46, 0x47, 0x00, 0x01)  # "AAGCFG\0\1"

# 读 config.txt:只留 "key=value" 行,# 注释和空行丢掉,拼成 "k=v`n..."
$kept = Get-Content -Path $CfgFile -Encoding UTF8 | ForEach-Object {
    $l = $_.Trim()
    if ($l -eq '' -or $l.StartsWith('#')) { return }
    if ($l -notmatch '=') { return }
    $l
}
$text = ($kept -join "`n") + "`n"

$bytes = [System.IO.File]::ReadAllBytes($Bin)

# ---- 解析镜像结构(先做,顺便校验这是个合法 ESP 镜像)----
if ($bytes[0] -ne 0xE9) { throw ("{0} 不是 ESP 镜像(首字节 0x{1:X2} != 0xE9)" -f $Bin, $bytes[0]) }
$segCount = [int]$bytes[1]
$hashAppended = ($bytes[23] -eq 1)
$off = 24
$segs = @()   # 每段 (dataStart, dataLen)
for ($s = 0; $s -lt $segCount; $s++) {
    $len = [BitConverter]::ToUInt32($bytes, $off + 4)
    $segs += ,@(($off + 8), [int]$len)
    $off += 8 + $len
}
# 校验字节位置:补齐到 16 字节边界的最后一个字节
$ckPos = ($off + 16) - ($off % 16) - 1
if ($ckPos -ge $bytes.Length) { throw "镜像结构异常:校验字节位置 $ckPos 超出文件长度 $($bytes.Length)" }
$expectLen = $ckPos + 1 + $(if ($hashAppended) { 32 } else { 0 })
if ($bytes.Length -ne $expectLen) { throw "镜像长度 $($bytes.Length) 与结构推算 $expectLen 不符,不敢改" }

# ---- 在镜像里搜 magic ----
$pos = -1
$max = $bytes.Length - $MAGIC.Length
for ($i = 0; $i -le $max; $i++) {
    $ok = $true
    for ($j = 0; $j -lt $MAGIC.Length; $j++) {
        if ($bytes[$i + $j] -ne $MAGIC[$j]) { $ok = $false; break }
    }
    if ($ok) { $pos = $i; break }
}
if ($pos -lt 0) { throw "在 $Bin 里没找到 CONFIG magic —— 固件版本不对,或不是本套编出来的 .bin" }
# magic 必须整块落在某个段的数据里(否则不是我们的 blob)
$inSeg = $false
foreach ($sg in $segs) { if ($pos -ge $sg[0] -and ($pos + $SIZE) -le ($sg[0] + $sg[1])) { $inSeg = $true; break } }
if (-not $inSeg) { throw "CONFIG magic(offset $pos)不在任何段数据内,镜像结构不符" }

# magic 之后可写空间 = 504 字节;文本 UTF8 编码后必须放得下(留 1 字节 \0 收尾)
$payload = [System.Text.Encoding]::UTF8.GetBytes($text)
$room = $SIZE - $MAGIC.Length
if ($payload.Length -gt $room - 1) {
    throw "配置太长($($payload.Length) 字节 > 上限 $($room - 1))—— 精简 config.txt(缩短 url/token)"
}

# 覆盖:magic 后依次写 payload,余下补 0
for ($k = 0; $k -lt $room; $k++) {
    $bytes[$pos + $MAGIC.Length + $k] = if ($k -lt $payload.Length) { $payload[$k] } else { [byte]0 }
}

# ---- 重算 XOR 校验字节 ----
$ck = [byte]0xEF
foreach ($sg in $segs) {
    $start = $sg[0]; $end = $sg[0] + $sg[1]
    for ($i = $start; $i -lt $end; $i++) { $ck = $ck -bxor $bytes[$i] }
}
$bytes[$ckPos] = $ck

# ---- 重算追加的 SHA256(覆盖 0..ckPos 含校验字节)----
if ($hashAppended) {
    $sha = [System.Security.Cryptography.SHA256]::Create()
    $digest = $sha.ComputeHash($bytes, 0, $ckPos + 1)
    [Array]::Copy($digest, 0, $bytes, $ckPos + 1, 32)
}

[System.IO.File]::WriteAllBytes($Bin, $bytes)

Write-Host ("[patch] CONFIG 已写入:offset {0}(+8),{1} 字节;校验字节 0x{2:X2} @{3},SHA256 {4}" -f $pos, $payload.Length, $ck, $ckPos, $(if ($hashAppended) { '已重算' } else { '无' }))
foreach ($l in $kept) { Write-Host "        $l" }
