# 在线包打包菜单(中文放这里 .ps1;薄壳 一键打包.bat 纯 ASCII 调用)。见记忆 bat-must-be-ascii。
# 本地版(SQLite,连本机)不在这个菜单里 —— 用 client-portable-local\打包本地.bat,
# 或 client-portable\打本地包.bat(见那两个文件)。两者互不相干、产物也分开。
$Here = Split-Path -Parent $MyInvocation.MyCommand.Path
Write-Host "================================================================"
Write-Host "   AutoGov 客户端打包(在线版,连 frpc.api-y.cn)"
Write-Host "================================================================"
Write-Host ""
Write-Host "  手机端架构: arm64-v8a + x86_64 + x86 (armeabi-v7a 缺料,自动跳过)"
Write-Host ""
Write-Host "  选一个:"
Write-Host ""
Write-Host "    1  Windows 便携包                 (常用,约 5 分钟)"
Write-Host "    2  Windows 便携包 + 安卓版控制台  (多几分钟编 Rust)"
Write-Host "    3  Windows 便携包(只给真机)       (去掉模拟器架构,包小一多半)"
Write-Host "    4  只重新装配                      (不重编,几秒钟;改了说明书时用)"
Write-Host ""
Write-Host "  本地版(SQLite,连本机,不上公网):跑 打本地包.bat(产物到 client-portable-local\)"
Write-Host "  其他系统:macOS/Linux 在那台机器上跑 build-portable.sh。"
Write-Host ""
$opt = Read-Host "输入 1-4 后回车(直接回车 = 1)"
if (-not $opt) { $opt = '1' }
$map = @{ '1' = @(); '2' = @('-Android'); '3' = @('-NoX86'); '4' = @('-AssembleOnly') }
if (-not $map.ContainsKey($opt)) { Write-Host "  不认识的选项 `"$opt`",按 1 处理。"; $opt = '1' }
$a = $map[$opt]
# 命令行透传:一键打包.bat -Server 1.2.3.4:9091 -Android 之类,直接盖过菜单选择。
if ($args.Count -gt 0) { $a = $args }
Write-Host ""
Write-Host "---------------------------------------------------------------"
Write-Host "  开始打包: build-portable.ps1 $($a -join ' ')"
Write-Host "---------------------------------------------------------------"
Write-Host ""
& (Join-Path $Here 'build-portable.ps1') @a
$rc = $LASTEXITCODE
Write-Host ""
if ($rc -eq 0) { Write-Host "[完成] 在线包 -> client-portable\(整个文件夹压 zip 发出去,别带 build-portable 脚本)" }
else { Write-Host "[失败] 退出码 $rc —— 上面有原因。" }
