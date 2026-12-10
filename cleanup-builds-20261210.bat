@echo off
setlocal
chcp 65001 >nul
where pwsh.exe >nul 2>nul
if errorlevel 1 (
  powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0tools\cleanup-builds-20261210.ps1" %*
) else (
  pwsh.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0tools\cleanup-builds-20261210.ps1" %*
)
set "cleanup_result=%errorlevel%"
if "%~1"=="" pause
exit /b %cleanup_result%
