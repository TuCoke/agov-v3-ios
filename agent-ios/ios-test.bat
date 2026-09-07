@echo off
setlocal
REM ================== iOS 17/18 one-click test ==================
REM  This file is intentionally PURE ASCII.
REM  Do NOT put any Chinese/non-ASCII here: cmd.exe parses .bat using the
REM  active code page, and mixing chcp + non-ASCII corrupts the read offset,
REM  which splits commands into garbage (e.g. -NoProfile becomes oProfile).
REM  All Chinese messages live in ios-test.ps1 (UTF-8 with BOM).
REM
REM  Prerequisites:
REM    1) iPhone connected via USB, tapped "Trust This Computer"
REM    2) WDA ipa signed + installed (aisi/iTools), developer cert trusted
REM
REM  Leave BUNDLE / UDID empty for auto-detect; fill only if detection fails.
set "BUNDLE="
set "UDID="
REM ==============================================================

powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0ios-test.ps1" -Bundle "%BUNDLE%" -Udid "%UDID%"

if errorlevel 1 (
  echo.
  echo [ios-test] script exited with an error.
  pause
)
endlocal
