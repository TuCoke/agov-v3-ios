@echo off
title AutoGo - Console frontend
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\build.ps1" -Task console
exit /b %errorlevel%
