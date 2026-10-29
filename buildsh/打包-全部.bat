@echo off
title AutoGo 打包 - 打包-全部
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\build.ps1" -Task all
exit /b %errorlevel%
