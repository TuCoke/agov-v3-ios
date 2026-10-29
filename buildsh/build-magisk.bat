@echo off
title AutoGo - Magisk module
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\build.ps1" -Task magisk
exit /b %errorlevel%
