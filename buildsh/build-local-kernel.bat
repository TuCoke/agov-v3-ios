@echo off
title AutoGo - Local kernel
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\build.ps1" -Task local-kernel
exit /b %errorlevel%
