@echo off
REM ============================================================
REM  Build server + web into server\pKRDbh\
REM  ASCII ONLY: cmd parses .bat with the console code page;
REM  non-ASCII bytes can be split into garbage and executed.
REM  All Chinese output lives in build-package.ps1.
REM
REM  Pass-through args:
REM    -SkipWeb   go build only (skip npm build)
REM    -NoEnv     do not bundle llm.env (it holds the API key)
REM ============================================================
setlocal
cd /d "%~dp0"

powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0build-package.ps1" %*
set RC=%ERRORLEVEL%
if not "%RC%"=="0" (
  echo.
  echo   Build failed with code %RC%.
)
echo.
pause
exit /b %RC%
