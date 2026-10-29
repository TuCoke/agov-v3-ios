@echo off
title AutoGo 打包 - 打包-手机安装器
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\build.ps1" -Task phone-installer
exit /b %errorlevel%
