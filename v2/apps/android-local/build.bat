@echo off
rem ==========================================================
rem  Gomaton - one-click APK build (double click to run)
rem
rem  ASCII ONLY, CRLF, no BOM. Chinese text lives in the .ps1
rem  on purpose: a .bat with Chinese breaks under GBK/chcp and
rem  has burned us twice. Do not "improve" this by adding
rem  Chinese here.
rem
rem  Usage:
rem    build.bat                 -> ALL platforms, one apk each
rem                                 (arm64-v8a + x86_64)
rem    build.bat arm64-v8a       -> only real phones
rem    build.bat x86_64          -> only LDPlayer emulator
rem    build.bat -Merge          -> single fat apk, all abis
rem    build.bat arm64-v8a -Install   -> build then install
rem
rem  Output: app\build\outputs\apk\release\Gomaton-<ver>-<abi>.apk
rem  Names already match server\site\downloads.json - no renaming.
rem ==========================================================
setlocal

set "ARG1=%~1"
set "ABIARG="
set "PASS=%*"

rem First arg is an ABI only when it does not start with "-".
rem Otherwise it is a switch (-Merge / -Install / ...) and the
rem whole command line goes straight through, so the .ps1 uses
rem its own default (every platform).
if not "%ARG1%"=="" (
  echo %ARG1% | findstr /b /c:"-" >nul
  if errorlevel 1 (
    set "ABIARG=-Abi %ARG1%"
    for /f "tokens=1,*" %%a in ("%*") do set "PASS=%%b"
  )
)

echo.
if "%ABIARG%"=="" (
  echo Building Gomaton APK for ALL platforms - one apk per abi.
) else (
  echo Building Gomaton APK for: %ARG1%
)
echo This takes a few minutes per abi (kernel + 66MB assets + apk).
echo.

powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0build-apk.ps1" %ABIARG% %PASS%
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
