@echo off
title AutoGo - Phone installer
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\build.ps1" -Task phone-installer
exit /b %errorlevel%
