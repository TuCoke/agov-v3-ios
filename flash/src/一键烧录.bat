@echo off
REM ============================================================
REM  AutoAgent flash launcher.
REM  ASCII-ONLY ON PURPOSE: cmd.exe parses .bat bytes using the
REM  console code page (GBK on zh-CN). Any non-ASCII byte here can
REM  be split into garbage and executed as a command. All Chinese
REM  UI text lives in flash.ps1, which PowerShell reads as UTF-8.
REM  Do not add Chinese characters to this file.
REM ============================================================
setlocal
cd /d "%~dp0"

where powershell >nul 2>&1
if errorlevel 1 (
  echo.
  echo   PowerShell not found. This tool needs Windows 7 or newer.
  echo.
  pause
  exit /b 1
)

REM %* passes through optional args, e.g. running this file with:
REM   -Server 1.2.3.4:9091 -Name shop -Yes
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0flash.ps1" %*
set RC=%ERRORLEVEL%
if not "%RC%"=="0" (
  echo.
  echo   Script exited with code %RC%.
  pause
)
exit /b %RC%
