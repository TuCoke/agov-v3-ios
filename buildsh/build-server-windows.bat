@echo off
title AutoGo - Server (Windows)
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\build.ps1" -Task server-windows
exit /b %errorlevel%
