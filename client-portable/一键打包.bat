@echo off
chcp 936 >nul
setlocal enableextensions
cd /d "%~dp0"

REM chcp 936 是必须的:本文件按 GBK 存,而 Win11 开了"UTF-8 全球语言支持"后
REM cmd 的默认代码页是 65001 —— 不切的话下面的中文是整屏乱码(实测踩过)。

echo ================================================================
echo    AutoGov 客户端打包
echo ================================================================
echo.
echo   默认服务器: frpc.api-y.cn
echo   手机端架构: arm64-v8a + x86_64 + x86(armeabi-v7a 缺料,自动跳过)
echo.
echo   选一个:
echo.
echo     1  Windows 便携包                （常用，约 5 分钟）
echo     2  Windows 便携包 + 安卓版控制台  （多几分钟编 Rust）
echo     3  Windows 便携包（只给真机）     （去掉模拟器架构，包小一多半）
echo     4  只重新装配                     （不重编，几秒钟；改了说明书时用）
echo.
echo     其他系统的包不在这台机器上打：
echo       macOS / Linux 要在【那台机器】上跑 build-portable.sh。
echo       Tauri 的界面用的是系统自带的 webview（mac 是 WKWebView、
echo       linux 是 webkit2gtk），从 Windows 交叉编译不出来。
echo.
set "OPT="
set /p "OPT=输入 1-4 后回车（直接回车 = 1）: "
if not defined OPT set "OPT=1"

set "ARGS="
if "%OPT%"=="1" set "ARGS="
if "%OPT%"=="2" set "ARGS=-Android"
if "%OPT%"=="3" set "ARGS=-NoX86"
if "%OPT%"=="4" set "ARGS=-AssembleOnly"
if not defined ARGS if not "%OPT%"=="1" (
  echo.
  echo   不认识的选项 "%OPT%"，按 1 处理。
  set "ARGS="
)

REM 命令行参数优先：aa 式用法 一键打包.bat -Server 1.2.3.4:9091 -Android
REM 传了参数就完全用参数，不走上面的菜单结果（省得两处叠加出奇怪组合）。
if not "%~1"=="" set "ARGS=%*"

echo.
echo ---------------------------------------------------------------
echo   开始打包: powershell build-portable.ps1 %ARGS%
echo ---------------------------------------------------------------
echo.
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0build-portable.ps1" %ARGS%
set "RC=%ERRORLEVEL%"
echo.
if "%RC%"=="0" (
  echo [完成] 产物就在这个文件夹里。
  echo        发给别人：整个文件夹压成 zip，但别带上本 bat 和两个 build-portable 脚本。
) else (
  echo [失败] 退出码 %RC% —— 上面有具体原因。
)
echo.
pause