@echo off
rem ==========================================================
rem  Gomaton offline build - one-time activation from a PC
rem
rem  ASCII ONLY, CRLF, no BOM. Chinese text lives in the .ps1
rem  on purpose: a .bat with Chinese breaks under GBK/chcp and
rem  has burned us twice. Do not "improve" this by adding
rem  Chinese here.
rem
rem  Plug the phone in with a USB cable and double click this.
rem  Usage:
rem    pc-activate.bat                  -> the only device
rem    pc-activate.bat <serial>         -> pick a device
rem    pc-activate.bat <serial> -NoInstall
rem ==========================================================
setlocal

set "DEV=%~1"
set "REST=%*"
if not "%DEV%"=="" (
  echo %DEV% | findstr /b /c:"-" >nul
  if errorlevel 1 (
    for /f "tokens=1,*" %%a in ("%*") do set "REST=%%b"
  ) else (
    set "DEV="
  )
)

echo.
echo Gomaton - one-time activation from this PC.
echo Keep the USB cable connected until it says done.
echo.

if "%DEV%"=="" (
  powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0pc-activate.ps1" %REST%
) else (
  powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0pc-activate.ps1" -Device "%DEV%" %REST%
)
set "RC=%ERRORLEVEL%"

echo.
if not "%RC%"=="0" (
  echo [FAILED] exit code %RC% - read the messages above
) else (
  echo [OK] done
)
echo.
pause
exit /b %RC%
