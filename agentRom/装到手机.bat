@echo off
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0install-to-phone.ps1" %*
pause