@echo off
title AutoGo 打包 - 打包-控制台
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\build.ps1" -Task console
exit /b %errorlevel%
