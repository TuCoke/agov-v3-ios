@echo off
REM Local server launcher (SQLite). Runs run-local.ps1 in this folder.
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0run-local.ps1"
if errorlevel 1 pause
