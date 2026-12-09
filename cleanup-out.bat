@echo off
setlocal
chcp 65001 >nul
where pwsh.exe >nul 2>nul
if errorlevel 1 (
  powershell.exe -NoProfile -File "%~dp0tools\cleanup-out.ps1" %*
) else (
  pwsh.exe -NoProfile -File "%~dp0tools\cleanup-out.ps1" %*
)
set "cleanup_exit=%errorlevel%"
if "%~1"=="" pause
exit /b %cleanup_exit%
