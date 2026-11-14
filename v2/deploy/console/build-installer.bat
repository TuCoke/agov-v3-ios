@echo off
REM ============================================================
REM  Build the Windows INSTALLER (setup .exe) from the portable folder.
REM
REM  Requires: Inno Setup 6 installed locally (this machine: F:\...).
REM  Why not tauri's NSIS/MSI: both download toolchains from GitHub,
REM  which is unreachable here (bundle fails with "timeout: global").
REM
REM  Usage:
REM    build-installer.bat
REM    build-installer.bat -SkipBuild      reuse the existing portable folder
REM
REM  NOTE: keep this file ASCII-only.
REM ============================================================
setlocal enabledelayedexpansion
chcp 65001 >nul

set "HERE=%~dp0"
set "V2=%~dp0..\.."
set "VER=0.1.5"
set "ISCC=F:\Program Files (x86)\Inno Setup 6\ISCC.exe"
if not exist "%ISCC%" set "ISCC=C:\Program Files (x86)\Inno Setup 6\ISCC.exe"
if not exist "%ISCC%" set "ISCC=C:\Program Files\Inno Setup 6\ISCC.exe"
if not exist "%ISCC%" (
  echo [FAILED] Inno Setup 6 not found. Install it, or edit ISCC path in this file.
  pause
  exit /b 1
)

set "SKIPBUILD="
for %%A in (%*) do (
  if /I "%%A"=="-SkipBuild" (set "SKIPBUILD=1")
)

if not defined SKIPBUILD (
  echo.
  echo [1/3] building portable folder ...
  call "%HERE%build-portable.bat" -SkipApk
  if errorlevel 1 (
    echo [FAILED] portable build failed - aborting.
    pause
    exit /b 1
  )
) else (
  echo.
  echo [1/3] skipped portable build ^(-SkipBuild^)
)

set "SRC=%V2%\dist\AutoAgent云控台-便携版-%VER%-win-x64"
if not exist "%SRC%\AutoAgent云控台.exe" (
  echo [FAILED] portable folder not found: %SRC%
  pause
  exit /b 1
)

echo.
echo [2/3] compiling installer with Inno Setup ...
"%ISCC%" /Qp /DAppVer=%VER% /DSrcDir="%SRC%" /DOutDir="%V2%\dist" "%HERE%installer.iss"
if errorlevel 1 (
  echo [FAILED] ISCC failed.
  pause
  exit /b 1
)

echo.
echo [3/3] done. Installer:
dir /b "%V2%\dist\AutoAgent云控台-安装版-%VER%-win-x64.exe"
echo.
echo Publish it together with the portable zip:
echo   push-portable.ps1  (uploads both, updates downloads.json)
pause
endlocal
