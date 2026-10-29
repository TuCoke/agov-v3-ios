@echo off
title AutoGo 打包 - 打包-Magisk模块
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\build.ps1" -Task magisk
exit /b %errorlevel%
