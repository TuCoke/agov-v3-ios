@echo off
title AutoGo - ADB direct mode
setlocal
echo.
echo   1. Setup tunnel for all connected devices (one shot)
echo   2. Watch mode: re-create tunnel when lost (Ctrl+C to exit)
echo.
set /p choice=Enter 1 or 2: 
if "%choice%"=="2" (
  powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\adb-direct.ps1" -Watch
) else (
  powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\adb-direct.ps1"
)
exit /b %errorlevel%