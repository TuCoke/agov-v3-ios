@echo off
title AutoGo 打包 - 打包-安卓Agent
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\build.ps1" -Task agent-arm64
exit /b %errorlevel%
