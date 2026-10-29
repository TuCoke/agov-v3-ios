@echo off
title AutoGo - Install agent to phone
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\build.ps1" -Task install-agent
exit /b %errorlevel%
