@echo off
REM ============================================================
REM  Deploy the built package to a remote server (scp + install).
REM  ASCII ONLY: cmd parses .bat with the console code page.
REM  All Chinese output lives in deploy-to-server.ps1.
REM
REM  NOTE: this is DEPLOY, not BUILD. Run the packaging bat first
REM        to produce server\pKRDbh\linux, then run this one.
REM ============================================================
setlocal
cd /d "%~dp0"

powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0deploy-to-server.ps1" %*
set RC=%ERRORLEVEL%
if not "%RC%"=="0" (
  echo.
  echo   Deploy failed with code %RC%.
)
echo.
pause
exit /b %RC%
