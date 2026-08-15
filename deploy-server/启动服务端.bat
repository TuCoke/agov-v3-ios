@echo off
REM 强制切到 GBK(936) —— 必须在任何中文输出之前。
REM 本文件是 GBK 编码保存的,而 Windows 11 只要开了
REM "Beta:使用 Unicode UTF-8 提供全球语言支持",cmd 的默认代码页就是 65001,
REM 于是整屏中文变乱码(踩过)。别以为"中文系统就一定是 936"。
chcp 936 >nul 2>&1
setlocal enableextensions
title AutoGov 云控服务端

REM ============================================================
REM  本地跑服务端(不用 VPS)。双击即可。
REM
REM  【改这个文件请用记事本或 VSCode 另存为 ANSI/GBK】——
REM  用按 UTF-8 处理的工具改会把中文全毁掉,而且不可逆(已经踩过一次)。
REM
REM  素材/脚本/内核包放同目录的 data\;租户、账号、卡、设备档案在 MySQL 里。
REM  关掉窗口 = 停止服务,手机会掉线。
REM ============================================================

set "ROOT=%~dp0"
if "%ROOT:~-1%"=="\" set "ROOT=%ROOT:~0,-1%"
set "EXE=%ROOT%\autogov-server.exe"
set "PORT=9091"

REM 运行时数据目录(素材图、脚本、内核包)。独立于程序目录:
REM 更新版本只覆盖 exe 和 web\,data\ 一个字节都不动。
set "AUTOGO_DATA_DIR=%ROOT%\data"

REM ---- 数据库(MySQL)----
REM 优先读安装包自带的 db.env(打包时写进去的),这样解压即用、不用改本文件。
REM tokens=1,* 而不是 1,2:连接串里的密码可能含 '=',只切第一个等号。
if exist "%ROOT%\db.env" (
  for /f "usebackq eol=# tokens=1,* delims==" %%a in ("%ROOT%\db.env") do (
    if /i "%%a"=="AUTOGO_MYSQL_DSN" set "AUTOGO_MYSQL_DSN=%%b"
  )
)

REM 包里没带的话,【把下面这行的 REM 去掉并填上自己的连接串】。
REM set "AUTOGO_MYSQL_DSN=用户:密码@tcp(127.0.0.1:3306)/autogov"

if not defined AUTOGO_MYSQL_DSN (
  cls
  echo ================================================================
  echo    还没配置数据库
  echo ================================================================
  echo.
  echo    用记事本打开本文件,找到 AUTOGO_MYSQL_DSN 那一行,
  echo    去掉行首的 REM 并填上你的 MySQL 连接串,例如:
  echo.
  echo        set "AUTOGO_MYSQL_DSN=root:密码@tcp(1.2.3.4:3306)/autogov"
  echo.
  echo    库还没建过的话,先在本目录跑一次(不需要库先存在):
  echo.
  echo        dbinit.exe -dsn "root:密码@tcp(1.2.3.4:3306)/" -db autogov
  echo.
  echo ================================================================
  echo.
  pause
  exit /b 1
)

cls
echo ================================================================
echo                   AutoGov 云控服务端 ^(本地^)
echo ================================================================
echo.

if not exist "%EXE%" (
  echo    [失败] 找不到 autogov-server.exe
  echo           请确认解压完整,并且这个 bat 和 exe 在同一个文件夹。
  goto :fail
)
if not exist "%ROOT%\web\index.html" (
  echo    [失败] 找不到 web\index.html ^(控制台页面^)
  echo           请重新下载完整的压缩包再解压。
  goto :fail
)

if not exist "%AUTOGO_DATA_DIR%" mkdir "%AUTOGO_DATA_DIR%"

REM 找本机局域网 IP,给手机连用。
REM 【不能直接取第一个 IPv4】:那往往是虚拟网卡 —— 198.18.x(Clash/TUN 代理)、
REM 172.17~20.x(Docker/WSL)、192.168.56.x(VirtualBox)。实测取到过 198.18.0.1,
REM 手机连它必然连不上。所以按真实网段优先找:先 192.168.,再 10.。
set "LANIP="
for /f "tokens=2 delims=:" %%i in ('ipconfig ^| findstr /c:"IPv4" ^| findstr /c:"192.168."') do if not defined LANIP set "LANIP=%%i"
if not defined LANIP for /f "tokens=2 delims=:" %%i in ('ipconfig ^| findstr /c:"IPv4" ^| findstr /r /c:" 10\."') do if not defined LANIP set "LANIP=%%i"
set "LANIP=%LANIP: =%"

echo    数据目录: %AUTOGO_DATA_DIR%
echo    控制台  : http://127.0.0.1:%PORT%/
if defined LANIP (
  echo    局域网  : http://%LANIP%:%PORT%/       ^(同一 WiFi 的手机/电脑可访问^)
  echo    手机连  : %LANIP%:%PORT%               ^(一键安装器里填这个^)
) else (
  echo    [注意] 没检测到局域网 IP,手机可能连不上本机。
)
echo.
echo    首次连一个空库时会打印【初始 token】和【admin 密码】,只显示这一次。
echo    关掉本窗口 = 停止服务。
echo ================================================================
echo.

REM 前台跑:日志直接打在窗口里,出问题一眼能看见。
REM 做成后台服务(nssm/sc)反而会让"为什么连不上"变成一次日志考古。
"%EXE%" -addr :%PORT% -web "%ROOT%\web"

echo.
echo ================================================================
echo    服务端已退出。
echo    端口被占用的话,先关掉另一个已经在跑的窗口再试。
echo    连不上数据库的话,检查上面的连接串、以及数据库是否放行了本机 IP。
echo ================================================================
echo.
pause
exit /b 0

:fail
echo.
pause
exit /b 1
