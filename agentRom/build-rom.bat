@echo off
title Build agov ROM
echo ============================================================
echo  Build agov ROM : system_agov.img + boot_agov.img
echo  (runs inside WSL distro "agov")
echo ============================================================
echo.
wsl -d agov -u root -- bash -lc "sed -i 's/\r$//' /mnt/e/Code/autogov1/agentRom/build-all.sh; bash /mnt/e/Code/autogov1/agentRom/build-all.sh"
echo.
echo ============================================================
echo  Done. Look for "ALL DONE" above.
echo  Output imgs are in the _agov_build folder on F:.
echo ============================================================
pause
