@echo off
setlocal
REM One-click packaging launcher. The (Chinese) menu lives in pack-menu.ps1
REM (UTF-8 BOM). This .bat stays pure ASCII on purpose -- see memory bat-must-be-ascii.
REM Passes any extra args straight through, e.g.  一键打包.bat -Server 1.2.3.4:9091 -Android
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0pack-menu.ps1" %*
echo.
pause
