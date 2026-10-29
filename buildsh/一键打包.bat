@echo off
title AutoGo 一键打包
:menu
cls
echo.
echo   ========== AutoGo 一键打包 ==========
echo.
echo    1. 服务端 Windows        (本地跑)
echo    2. 服务端 Linux          (发 VPS)
echo    3. 安卓 Agent arm64      (真机)
echo    4. 安卓 Agent x86_64     (模拟器)
echo    5. 控制台前端
echo    6. 本地内核(单机版)
echo    7. Magisk / KernelSU 模块
echo    8. 便携客户端
echo    9. 手机一键安装器
echo    A. 全部 (1+2+5+3+6)
echo    I. 安装 Agent 到插着的手机
echo    0. 退出
echo.
set /p choice=请输入编号后回车: 
if "%choice%"=="1" (call "%~dp0打包-服务端-Windows.bat" & goto menu)
if "%choice%"=="2" (call "%~dp0打包-服务端-Linux.bat" & goto menu)
if "%choice%"=="3" (call "%~dp0打包-安卓Agent.bat" & goto menu)
if "%choice%"=="4" (call "%~dp0打包-安卓Agent-x86.bat" & goto menu)
if "%choice%"=="5" (call "%~dp0打包-控制台.bat" & goto menu)
if "%choice%"=="6" (call "%~dp0打包-本地内核.bat" & goto menu)
if "%choice%"=="7" (call "%~dp0打包-Magisk模块.bat" & goto menu)
if "%choice%"=="8" (call "%~dp0打包-便携客户端.bat" & goto menu)
if "%choice%"=="9" (call "%~dp0打包-手机安装器.bat" & goto menu)
if /i "%choice%"=="A" (call "%~dp0打包-全部.bat" & goto menu)
if /i "%choice%"=="I" (call "%~dp0安装Agent到手机.bat" & goto menu)
if "%choice%"=="0" exit /b 0
goto menu