@echo off
title AutoGo 打包 - 打包-本地内核
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\build.ps1" -Task local-kernel
exit /b %errorlevel%
