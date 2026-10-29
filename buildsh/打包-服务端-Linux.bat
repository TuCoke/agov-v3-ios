@echo off
title AutoGo 打包 - 打包-服务端-Linux
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\build.ps1" -Task server-linux
exit /b %errorlevel%
