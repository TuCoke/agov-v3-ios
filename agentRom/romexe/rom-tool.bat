@echo off
title ROM Backup and Flash Tool
cd /d "%~dp0"
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0rom-tool.ps1"
echo.
echo Done. Press any key to close.
pause >nul
