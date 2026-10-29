@echo off
title AutoGo - Android agent x86_64
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\build.ps1" -Task agent-x86
exit /b %errorlevel%
