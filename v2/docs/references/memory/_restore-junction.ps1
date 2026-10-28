# 重建 Claude 记忆联接
# ----------------------------------------------------------------------------
# 作用:让 Claude Code 的记忆目录( %USERPROFILE%\.claude\projects\<项目编码>\memory )
#       指向本项目里的 docs\memory( = 这个脚本所在目录 )。
# 何时用:换电脑 / 重装系统 / 把项目拷到新机后,跑一次即可。之后 Claude 读写记忆
#         都落到项目里,跟着项目走、不会再丢。
# 用法:右键"用 PowerShell 运行",或双击同目录的 _restore-junction.bat。
# ----------------------------------------------------------------------------
$ErrorActionPreference = "Stop"

$target   = $PSScriptRoot                                   # 记忆真身 = docs\memory(本脚本所在)
$projRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path   # 项目根 = docs 的上一级
Write-Host "项目根   : $projRoot"
Write-Host "记忆真身 : $target"

# 按 Claude Code 规则把项目路径编码成 .claude 下的目录名:盘符小写,':' 和 '\' 都换成 '-'
# 例:e:\Code\autogov1  ->  e--Code-autogov1
$drive = $projRoot.Substring(0,1).ToLower()
$enc   = ($drive + $projRoot.Substring(1)) -replace '[:\\]', '-'
Write-Host "编码目录 : $enc"

$linkParent = Join-Path $env:USERPROFILE ".claude\projects\$enc"
$link       = Join-Path $linkParent "memory"
Write-Host "联接位置 : $link"
New-Item -ItemType Directory -Force -Path $linkParent | Out-Null

if (Test-Path $link) {
    $item = Get-Item $link
    if ($item.LinkType -eq "Junction") {
        if ($item.Target -eq $target) { Write-Host "`n已是正确联接,无需处理 [OK]"; return }
        Write-Host "已是联接但指向不对($($item.Target)),重建…"
        Remove-Item $link -Force
    } else {
        $bak = "${link}_bak_" + (Get-Date -Format "yyyyMMddHHmmss")
        Write-Host "该位置已有真实目录,先备份到:$bak"
        Rename-Item $link $bak
    }
}

New-Item -ItemType Junction -Path $link -Target $target | Out-Null
Write-Host "`n[OK] 联接已建立:$link  ->  $target"
