@echo off
title AutoGo - Publish portable client
setlocal
set ver=0.1.0
set /p ver=Version [0.1.0]: 
if "%ver%"=="" set ver=0.1.0
echo.
echo Build Windows portable client (Tauri + Rust, 10-20 min)
echo then archive -^> upload AutoAgent.zip -^> update manifest -^> verify
echo.
set /p go=Continue? (Y/N): 
if /i not "%go%"=="Y" exit /b 0
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\publish.ps1" -Task portable -Version %ver%
exit /b %errorlevel%