@echo off
cd /d "%~dp0"
py -3 -x ios-debug-pmd3.html
if errorlevel 1 pause
