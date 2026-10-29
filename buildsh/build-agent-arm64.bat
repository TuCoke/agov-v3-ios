@echo off
title AutoGo - Android agent arm64
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\build.ps1" -Task agent-arm64
exit /b %errorlevel%
