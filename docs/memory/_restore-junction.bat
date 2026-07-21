@echo off
REM 双击运行:重建 Claude 记忆目录联接(换电脑/重装后用一次)
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0_restore-junction.ps1"
echo.
pause
