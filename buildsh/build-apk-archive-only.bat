@echo off
title AutoGo - Build APK only
setlocal
set ver=0.1.2
set /p ver=Version [0.1.2]: 
if "%ver%"=="" set ver=0.1.2
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\publish.ps1" -Task apk-build-only -Version %ver%
exit /b %errorlevel%