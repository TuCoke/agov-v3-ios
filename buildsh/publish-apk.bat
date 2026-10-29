@echo off
title AutoGo - Publish APK
setlocal
set ver=0.1.2
set /p ver=Version [0.1.2]: 
if "%ver%"=="" set ver=0.1.2
echo.
echo Build Gomaton %ver% (arm64 + x86_64) -^> archive -^> upload -^> update manifest -^> verify
echo.
set /p go=Continue? (Y/N): 
if /i not "%go%"=="Y" exit /b 0
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\publish.ps1" -Task apk -Version %ver%
exit /b %errorlevel%