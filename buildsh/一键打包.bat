@echo off
title AutoGo build / publish
:menu
cls
echo.
echo   ========== AutoGo build / publish ==========
echo.
echo   [ build ]
echo    1. Server (Windows)
echo    2. Server (Linux)
echo    3. Android agent arm64     (real phone)
echo    4. Android agent x86_64    (emulator)
echo    5. Console web frontend
echo    6. Local kernel (standalone)
echo    7. Magisk / KernelSU module
echo    8. Portable client (build only)
echo    9. Phone one-click installer
echo    A. All (1+2+5+3+6)
echo.
echo   [ publish ]
echo    P. Publish APK to download center
echo    T. Publish portable client (Windows)
echo    S. Publish server to VPS
echo    R. Build APK only (archive, no upload)
echo    I. Install agent to connected phone
echo.
echo    0. Exit
echo.
set /p choice=Enter number: 
if "%choice%"=="1" (call "%~dp0build-server-windows.bat" & goto menu)
if "%choice%"=="2" (call "%~dp0build-server-linux.bat" & goto menu)
if "%choice%"=="3" (call "%~dp0build-agent-arm64.bat" & goto menu)
if "%choice%"=="4" (call "%~dp0build-agent-x86.bat" & goto menu)
if "%choice%"=="5" (call "%~dp0build-console.bat" & goto menu)
if "%choice%"=="6" (call "%~dp0build-local-kernel.bat" & goto menu)
if "%choice%"=="7" (call "%~dp0build-magisk.bat" & goto menu)
if "%choice%"=="8" (call "%~dp0build-portable.bat" & goto menu)
if "%choice%"=="9" (call "%~dp0build-phone-installer.bat" & goto menu)
if /i "%choice%"=="A" (call "%~dp0build-all.bat" & goto menu)
if /i "%choice%"=="P" (call "%~dp0publish-apk.bat" & goto menu)
if /i "%choice%"=="T" (call "%~dp0publish-portable.bat" & goto menu)
if /i "%choice%"=="S" (call "%~dp0publish-server.bat" & goto menu)
if /i "%choice%"=="R" (call "%~dp0build-apk-archive-only.bat" & goto menu)
if /i "%choice%"=="I" (call "%~dp0install-agent.bat" & goto menu)
if "%choice%"=="0" exit /b 0
goto menu
