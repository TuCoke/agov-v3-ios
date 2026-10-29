@echo off
title AutoGo - Portable client
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\build.ps1" -Task portable
exit /b %errorlevel%
