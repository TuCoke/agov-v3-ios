@echo off
title AutoGo - Publish server to VPS
echo.
echo Build Linux server -^> archive -^> upload to /opt/autogo-server -^> restart -^> health check
echo.
set /p go=Continue? (Y/N): 
if /i not "%go%"=="Y" exit /b 0
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0lib\publish.ps1" -Task server
exit /b %errorlevel%