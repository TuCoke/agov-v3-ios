@echo off
cd /d "%~dp0"
set "AGOV_CLI=%~dp0agov.exe"
if not exist "%AGOV_CLI%" set "AGOV_CLI=%~dp0..\out\agov.exe"
if not exist "%AGOV_CLI%" (
  echo agov.exe not found. Use the current Go CLI acceptance kit.
  pause
  exit /b 1
)
"%AGOV_CLI%" ios connect
if errorlevel 1 goto end
"%AGOV_CLI%" ios status
"%AGOV_CLI%" ios logs
:end
pause
