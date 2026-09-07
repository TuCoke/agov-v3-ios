@echo off
REM Pure-ASCII launcher. All Chinese UI lives in flash.ps1 (PowerShell renders
REM Chinese reliably; cmd .bat mangles it under every code page).
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0flash.ps1"
