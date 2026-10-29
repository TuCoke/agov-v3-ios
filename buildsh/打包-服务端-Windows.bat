@echo off
title AutoGo 打包 - 打包-服务端-Windows
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\build.ps1" -Task server-windows
exit /b %errorlevel%
