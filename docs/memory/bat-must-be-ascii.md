---
name: bat-must-be-ascii
description: run.bat 里有中文注释会在 GBK 代码页 cmd 被拆成乱码当命令执行;.bat 必须纯 ASCII+CRLF+无BOM
metadata: 
  node_type: memory
  type: feedback
  originSessionId: fff5de95-a81e-46a1-a6fc-067347a06735
  modified: 2026-08-12T10:24:50.933Z
---

**现象**:双击 run.bat 报 `'编译' is not recognized`、`'次常见安装路径' is not recognized`、`'CV' ...`,且 `ROOT=` 变空 → `%ADB%` 空 → 误报 "no device"。

**根因**:.bat 里的**中文注释**在中文 Windows 默认 GBK(cp936)代码页的 cmd 下,UTF-8 字节被误解码拆成乱码,当命令执行,还会把相邻的 `set ROOT` 行带崩。

**How to apply**:项目里所有 .bat **只用纯 ASCII**(注释全英文),存成 **CRLF + 无 BOM**。改完用 PowerShell 校验非 ASCII 字节数=0:
`$b=[IO.File]::ReadAllBytes($p); ($b|?{$_-gt127}).Count`,再 `[IO.File]::WriteAllText($p,$t,[Text.Encoding]::ASCII)`。ROOT 取值用最稳的 `set "ROOT=%~dp0"` 去尾斜杠,别依赖 pushd 链。

**Why**:直接服务"换电脑也能一键跑"的目标 [[compat-first-requirement]]。另注:**别从 MSYS bash 里调 run.bat**——MSYS 的 `find`/`timeout`(Unix 版)会顶掉 Windows 的,导致 root 检测失败、走错分支;要在纯 Windows(双击/PowerShell)跑。相关:.sh 必须 LF、[[adb-must-use-nox]]。run.bat 双击时会加载不入库的 llm.env 起 LLM 适配器,见 [[llm-vision-integration]]。

**结论更新(2026-08-12):面向用户的 .bat 可以用中文,条件是「GBK 存 + 开头 chcp 936」。**
纯 ASCII 那条只适用于自己人用的脚本 —— 给小白的安装器必须中文,英文提示等于没提示。
做法:文件存 **GBK(936) + CRLF + 无 BOM**,并且 **`chcp 936 >nul` 必须放在任何中文输出之前**
(紧跟 `@echo off`)。少了 chcp 那行:Win11 只要开了「Beta:使用 Unicode UTF-8 提供全球语言支持」,
cmd 默认代码页就是 65001,GBK 字节整屏变乱码 —— 实测踩到,**别假设"中文系统就一定是 936"**。
打包脚本里要把「有没有 chcp 936」做成硬校验,否则谁改文件时弄丢了,要等发到用户手上才发现。
注意用 Edit 类工具改 GBK 文件会毁掉编码(它按 UTF-8 读写),改动要走 PowerShell
`[IO.File]::ReadAllText($p,[Text.Encoding]::GetEncoding('GBK'))`。见 [[phone-installer]]。

**又一个坑(2026-08-16)——用 Write/Edit 工具创建的 .bat 默认是 LF 换行,cmd 会崩。**
症状:双击报一串 `'xxx' is not recognized as an internal or external command`,而那些 xxx 全是**注释行里的英文碎片**(如 `'ble-click'` 来自 `REM Double-click`)—— 因为 LF-only 时 cmd 连 `REM` 行都当命令执行。
根因:Write/Edit 按 `\n` 写文件,产出 **LF-only**;.bat 必须 **CRLF**。
修法:创建 .bat 后【必须】用 PowerShell 重写成 CRLF:`$t=($lines -join "`r`n")+"`r`n"; [IO.File]::WriteAllText($p,$t,[Text.Encoding]::ASCII)`;校验 `([IO.File]::ReadAllBytes($p) -contains 13)` 应为 True。**别用 Write 工具直接落 .bat 就完事**。

**又一个坑(2026-07-20)**:`if ... ( echo (no Go/NDK/OpenCV) ... )` —— **echo 文本里的圆括号会被 cmd 当成 if 块的括号提前闭合**,报 `xxx was unexpected at this time`,整脚本 exit 255。修:块内 echo **绝不放裸 `(` `)`**,要么删掉、要么 `^(` `^)` 转义。另外 run.bat 已改成**默认用预编译 agent.bin 秒起**(不每次 cgo 重编,慢又脆);要重编设 `REBUILD=1`。捕获输出跑 .bat 时 `timeout /t` 会报 "Input redirection is not supported"(无害)、`pause` 会一直等——都是非交互假象,双击正常。
