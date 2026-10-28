@echo off
REM One-click flash of the Gomaton Agent Magisk module (thin ASCII shell -> PowerShell).
REM All Chinese prompts live in flash-magisk.ps1 (bat must stay pure ASCII).
setlocal
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0flash-magisk.ps1" %*
echo.
pause
