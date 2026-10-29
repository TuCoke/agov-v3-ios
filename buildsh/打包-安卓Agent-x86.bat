@echo off
title AutoGo 打包 - 打包-安卓Agent-x86
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\build.ps1" -Task agent-x86
exit /b %errorlevel%
