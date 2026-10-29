@echo off
title AutoGo - Server (Linux)
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\build.ps1" -Task server-linux
exit /b %errorlevel%
