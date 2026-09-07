---
name: bat-must-be-ascii
description: run.bat 里有中文注释会在 GBK 代码页 cmd 被拆成乱码当命令执行;.bat 必须纯 ASCII+CRLF+无BOM
metadata: 
  node_type: memory
  type: feedback
  originSessionId: fff5de95-a81e-46a1-a6fc-067347a06735
  modified: 2026-09-03T11:46:31.819Z
---

**现象**:双击 run.bat 报 `'编译' is not recognized`、`'次常见安装路径' is not recognized`、`'CV' ...`,且 `ROOT=` 变空 → `%ADB%` 空 → 误报 "no device"。

**根因**:.bat 里的**中文注释**在中文 Windows 默认 GBK(cp936)代码页的 cmd 下,UTF-8 字节被误解码拆成乱码,当命令执行,还会把相邻的 `set ROOT` 行带崩。

**How to apply**:项目里所有 .bat **只用纯 ASCII**(注释全英文),存成 **CRLF + 无 BOM**。改完用 PowerShell 校验非 ASCII 字节数=0:
`$b=[IO.File]::ReadAllBytes($p); ($b|?{$_-gt127}).Count`,再 `[IO.File]::WriteAllText($p,$t,[Text.Encoding]::ASCII)`。ROOT 取值用最稳的 `set "ROOT=%~dp0"` 去尾斜杠,别依赖 pushd 链。

**Why**:直接服务"换电脑也能一键跑"的目标 [[compat-first-requirement]]。另注:**别从 MSYS bash 里调 run.bat**——MSYS 的 `find`/`timeout`(Unix 版)会顶掉 Windows 的,导致 root 检测失败、走错分支;要在纯 Windows(双击/PowerShell)跑。相关:.sh 必须 LF、[[adb-must-use-nox]]。run.bat 双击时会加载不入库的 llm.env 起 LLM 适配器,见 [[llm-vision-integration]]。

**⚠️ 作废(2026-09-03):原「GBK 存 + 开头 chcp 936 就能在 .bat 里写中文」这条建议不可靠,已实测连炸两次,别再用。**
失败现象和纯 UTF-8 时一模一样:注释里的英文碎片被当命令执行(`'oProfile'` 来自 `-NoProfile`、
`'[ios-test]'`、`'ice'`…)。根因:**`chcp` 换页和非 ASCII 内容放在同一个 .bat 里本身就不稳** ——
cmd 是边执行边按当前代码页读文件的,换页后读取偏移会错乱,把命令行撕断。

**铁律(现在唯一正确的做法):**
1. **.bat 一律纯 ASCII + 无 BOM + CRLF —— 三项缺一不可**,所有提示写英文;
2. **中文全部放 .ps1**(存 **UTF-8 带 BOM**,Windows PowerShell 5.1 才不会按 ANSI 误读),
   .bat 只做一层薄壳:`powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0x.ps1" ...`;
3. **.ps1 里不要设 `[Console]::OutputEncoding`** —— 控制台在 936 时强推 UTF-8 字节反而乱码,
   让 PowerShell 按控制台默认编码输出即可(936/65001 下中文都正常)。

**改完必须三项一起验**(少验一项就会漏,今天就是只验了 ASCII/BOM、漏了 CRLF 又炸一次):
```powershell
$b=[IO.File]::ReadAllBytes($p)
@($b|?{$_-gt0x7F}).Count            # 非ASCII 必须 0
($b.Length-ge3 -and $b[0]-eq0xEF)   # BOM 必须 False
@($b|?{$_-eq13}).Count -eq @($b|?{$_-eq10}).Count -and @($b|?{$_-eq13}).Count-gt0  # CRLF 必须 True
```
修法:`$t=[IO.File]::ReadAllText($p) -replace "\r\n","\n" -replace "\n","\r\n"; [IO.File]::WriteAllText($p,$t,[Text.Encoding]::ASCII)`。
(Write/Edit 工具产出 **LF**,所以每次用它们碰过 .bat 都要重新转 CRLF。)见 [[phone-installer]]。

**又一个坑(2026-08-16)——用 Write/Edit 工具创建的 .bat 默认是 LF 换行,cmd 会崩。**
症状:双击报一串 `'xxx' is not recognized as an internal or external command`,而那些 xxx 全是**注释行里的英文碎片**(如 `'ble-click'` 来自 `REM Double-click`)—— 因为 LF-only 时 cmd 连 `REM` 行都当命令执行。
根因:Write/Edit 按 `\n` 写文件,产出 **LF-only**;.bat 必须 **CRLF**。
修法:创建 .bat 后【必须】用 PowerShell 重写成 CRLF:`$t=($lines -join "`r`n")+"`r`n"; [IO.File]::WriteAllText($p,$t,[Text.Encoding]::ASCII)`;校验 `([IO.File]::ReadAllBytes($p) -contains 13)` 应为 True。**别用 Write 工具直接落 .bat 就完事**。

**配套的 PowerShell 坑(2026-09-03)——`$ErrorActionPreference='Stop'` + 外部程序 stderr = 脚本被掐。**
现象:`go-ios list` 只是往 stderr 写了行正常 WARN("隧道没起"),PowerShell 就抛 NativeCommandError 终止整个脚本。
根因:Stop 模式下**原生命令写 stderr 会被当成终止性错误**(不是 exit code 的事)。
修法:写 bat+ps1 这类工具脚本时 **`$ErrorActionPreference='Continue'`**,靠自己的显式检查把关;
所有外部调用套一个 helper:`function RunOut($exe,$argv){ try{ (& $exe @argv 2>&1 | %{"$_"} | Out-String) }catch{ "$_" } }`。
另:外部程序的 WARN 会混进 stdout 解析,**解析 JSON 要挑那一行**(`Where-Object { $_ -match '"deviceList"' }`),别整段 ConvertFrom-Json。

**又一个坑(2026-07-20)**:`if ... ( echo (no Go/NDK/OpenCV) ... )` —— **echo 文本里的圆括号会被 cmd 当成 if 块的括号提前闭合**,报 `xxx was unexpected at this time`,整脚本 exit 255。修:块内 echo **绝不放裸 `(` `)`**,要么删掉、要么 `^(` `^)` 转义。另外 run.bat 已改成**默认用预编译 agent.bin 秒起**(不每次 cgo 重编,慢又脆);要重编设 `REBUILD=1`。捕获输出跑 .bat 时 `timeout /t` 会报 "Input redirection is not supported"(无害)、`pause` 会一直等——都是非交互假象,双击正常。
