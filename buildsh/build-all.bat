@echo off
title AutoGo - All
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\build.ps1" -Task all
exit /b %errorlevel%
