@echo off
title AutoGo 打包 - 安装Agent到手机
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\build.ps1" -Task install-agent
exit /b %errorlevel%
