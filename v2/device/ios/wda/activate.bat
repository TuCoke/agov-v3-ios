@echo off
setlocal
echo.
echo  ==========================================================
echo   NOTE: for iOS 17/18, run  ..\ios-test.bat  instead.
echo   It auto-installs go-ios, starts the RemoteXPC tunnel and
echo   uses the activator (with the detach fork).
echo   THIS script is the older exec-based path (older iOS only).
echo  ==========================================================
echo.
REM ================== WDA activation (older path) ==================
REM  This file is intentionally PURE ASCII.
REM  Do NOT put Chinese/non-ASCII here: cmd.exe parses .bat with the active
REM  code page; mixing chcp + non-ASCII corrupts the read offset and splits
REM  commands into garbage. All Chinese lives in activate.ps1 (UTF-8 BOM).
REM
REM  NOTE: for iOS 17/18 use ..\ios-test.bat instead -- it handles the
REM  RemoteXPC tunnel and uses the activator (with the detach fork).
REM  This script drives the older exec-based launcher (go-ios/tidevice CLI).
REM
REM  Edit these, then double-click:
REM    BUNDLE = WDA runner bundleId you signed/installed (required for go-ios)
REM    UDID   = only needed when several devices are attached
REM    IPA    = path to an ALREADY-SIGNED ipa to install first (optional)
REM    TOOL   = auto | go-ios | tidevice
set "BUNDLE=com.you.WebDriverAgentRunner"
set "UDID="
set "IPA="
set "TOOL=auto"
set "PORT=8100"
REM =================================================================

powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0activate.ps1" -Bundle "%BUNDLE%" -Udid "%UDID%" -Ipa "%IPA%" -Tool "%TOOL%" -Port %PORT%

echo.
echo [activate] done. Press any key to close.
pause >nul
endlocal
