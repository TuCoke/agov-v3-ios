@echo off
title Flash agov ROM
setlocal
set "FB=C:\Users\Public\android-sdk\platform-tools\fastboot.exe"
set "RB=F:\BaiduNetdiskDownload\MIUI V11.0.3.0.ODBCNXM\_agov_build"

if not exist "%FB%" ( echo [X] fastboot not found: %FB% & pause & exit /b 1 )
if not exist "%RB%\system_agov.img" ( echo [X] system_agov.img not found. Run build-rom.bat first. & pause & exit /b 1 )
if not exist "%RB%\boot_agov.img" ( echo [X] boot_agov.img not found. Run build-rom.bat first. & pause & exit /b 1 )

echo ============================================================
echo  Flash agov ROM to phone (bootloader must be UNLOCKED)
echo ============================================================
echo.
echo  1) Power off phone. Hold Volume-Down + Power to enter FASTBOOT.
echo  2) Connect USB. This window flashes automatically.
echo.
echo  Waiting for fastboot device...
:wait
"%FB%" devices | find "fastboot" >nul
if errorlevel 1 (
  timeout /t 2 /nobreak >nul
  goto wait
)
echo  Device detected. Flashing...
echo.
echo [1/2] flash system ...
"%FB%" flash system "%RB%\system_agov.img"
echo [2/2] flash boot ...
"%FB%" flash boot "%RB%\boot_agov.img"
echo Rebooting...
"%FB%" reboot
echo.
echo ============================================================
echo  Done. If it said "not allowed in locked state" -> unlock bootloader first.
echo  After boot, agent log is at /data/local/tmp/agent.log on the phone.
echo ============================================================
pause
