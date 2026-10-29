@echo off
title AutoGo 打包 - 打包-便携客户端
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\build.ps1" -Task portable
exit /b %errorlevel%
