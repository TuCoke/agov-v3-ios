@echo off
setlocal
cd /d "%~dp0"
echo Packaging portable client via build-portable.ps1 ...
echo   (default server: frpc.api-y.cn; pass -Server host:port to override)
echo.
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0build-portable.ps1" %*
set "RC=%ERRORLEVEL%"
echo.
if "%RC%"=="0" (echo [OK] package done in this folder) else (echo [FAIL] exit %RC%)
echo.
pause
