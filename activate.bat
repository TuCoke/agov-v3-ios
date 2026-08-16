@echo off
REM ===== No-root one-time activation (Shizuku-style) =====
REM Push agent + libs + model, then start DETACHED (survives adb disconnect / USB unplug),
REM as SHELL uid (no root). Agent connects to the server over LAN, so you can unplug.
REM Runs until reboot; after a reboot just run this again.
REM Usage: activate.bat [serverIP]   (serverIP auto-detected if omitted)
setlocal enableextensions
set "ROOT=%~dp0"
if "%ROOT:~-1%"=="\" set "ROOT=%ROOT:~0,-1%"
set "ADB=%ROOT%\tools\adb\adb.exe"
set "PORT=9091"

if not exist "%ADB%" ( echo [X] bundled adb not found: "%ADB%" & pause & exit /b 1 )

REM --- server IP: arg1, else auto-detect first LAN IPv4 ---
set "SRVIP=%~1"
if "%SRVIP%"=="" for /f "tokens=2 delims=:" %%i in ('ipconfig ^| findstr /c:"IPv4"') do if not defined SRVIP set "SRVIP=%%i"
set "SRVIP=%SRVIP: =%"
if "%SRVIP%"=="" ( echo [X] cannot detect LAN IP, pass it manually:  activate.bat 192.168.1.50 & pause & exit /b 1 )
set "WSURL=ws://%SRVIP%:%PORT%/agent"

echo ============================================
echo    No-root activate  ->  %WSURL%
echo ============================================

"%ADB%" start-server >nul 2>&1
"%ADB%" wait-for-device
set "SERIAL="
for /f "usebackq delims=" %%s in (`"%ADB%" get-serialno 2^>nul`) do set "SERIAL=%%s"
if "%SERIAL%"=="" ( echo [X] no device & "%ADB%" devices & pause & exit /b 1 )

REM --- pick binary + libs by device ABI ---
set "ABI="
for /f "usebackq delims=" %%a in (`"%ADB%" -s %SERIAL% shell getprop ro.product.cpu.abi`) do set "ABI=%%a"
set "ABI=%ABI: =%"
set "ABI=%ABI:	=%"
set "BIN=" & set "LIBS="
if "%ABI%"=="arm64-v8a" ( set "BIN=%ROOT%\agent\agent.bin"     & set "LIBS=%ROOT%\agent\resources\libs\arm64-v8a" )
if "%ABI%"=="x86"       ( set "BIN=%ROOT%\agent\agent-386.bin" & set "LIBS=%ROOT%\agent\resources\libs\x86" )
if not defined BIN ( echo [X] no prebuilt agent for ABI: %ABI% & pause & exit /b 1 )
if not exist "%BIN%" ( echo [X] missing %BIN% & pause & exit /b 1 )
echo    device %SERIAL%  ABI=%ABI%

set "T=/data/local/tmp"
echo [1/3] pushing agent + libs + model...
"%ADB%" -s %SERIAL% push "%BIN%" %T%/agent.bin
"%ADB%" -s %SERIAL% push "%LIBS%\libyolo.so" %T%/libyolo.so
"%ADB%" -s %SERIAL% push "%LIBS%\libopencv_java4.so" %T%/libopencv_java4.so
"%ADB%" -s %SERIAL% push "%LIBS%\libc++_shared.so" %T%/libc++_shared.so
"%ADB%" -s %SERIAL% push "%ROOT%\agent\resources\models\yolo\yolov8n.param" %T%/yolov8n.param
"%ADB%" -s %SERIAL% push "%ROOT%\agent\resources\models\yolo\yolov8n.bin" %T%/yolov8n.bin
REM OCR: libppocr.so + PP-OCRv5 models (device uses ocr_ prefix). x86 libppocr may not exist yet -> push fails silently.
"%ADB%" -s %SERIAL% push "%LIBS%\libppocr.so" %T%/libppocr.so
"%ADB%" -s %SERIAL% push "%ROOT%\agent\resources\models\ocr\det.param" %T%/ocr_det.param
"%ADB%" -s %SERIAL% push "%ROOT%\agent\resources\models\ocr\det.bin" %T%/ocr_det.bin
"%ADB%" -s %SERIAL% push "%ROOT%\agent\resources\models\ocr\rec.param" %T%/ocr_rec.param
"%ADB%" -s %SERIAL% push "%ROOT%\agent\resources\models\ocr\rec.bin" %T%/ocr_rec.bin
"%ADB%" -s %SERIAL% shell "chmod 755 %T%/agent.bin"
REM ADBKeyBoard: automation IME for reliable Chinese input (triggers suggestions where setText fails).
REM MUST pm install ON THE DEVICE, not `adb install` -- MIUI/HyperOS blocks adb-initiated installs
REM (INSTALL_FAILED_USER_RESTRICTED). On-device `pm install -i com.android.shell` bypasses it. Verified A14.
REM Install + ENABLE only, do NOT `ime set` it default -- it has no visible keyboard, so making it
REM default would stop a human typing on this phone. The agent switches to it on demand and switches
REM back (see motion/ime.go). Best-effort: absent/failed install just falls the agent back to the bridge.
set "ADBKB=%ROOT%\third_party\adbkeyboard\ADBKeyboard.apk"
if exist "%ADBKB%" (
  "%ADB%" -s %SERIAL% push "%ADBKB%" %T%/ADBKeyboard.apk >nul 2>&1
  "%ADB%" -s %SERIAL% shell "pm install -r -i com.android.shell %T%/ADBKeyboard.apk" >nul 2>&1
  "%ADB%" -s %SERIAL% shell "ime enable com.android.adbkeyboard/.AdbIME" >nul 2>&1
  echo    ADBKeyBoard installed + enabled (switched on demand, not default)
)

echo [2/3] stopping old + starting DETACHED under watchdog (shell uid, survives unplug)...
"%ADB%" -s %SERIAL% shell "pkill -f agent.bin" >nul 2>&1
REM Watchdog respawn loop: restarts agent 2s after the OS (LMK) kills it (heavy app + OCR spikes can kill a
REM low-priority non-root agent). The tiny sh survives where the agent gets killed. `& exit` returns adb now;
REM nohup + reparent-to-init keeps it running after USB unplug. Durable fix = root APK foreground service.
REM Watchdog checks the pause gate each round (file written by the APK's "stop kernel"
REM checkbox). Without it the checkbox is useless here: this loop is setsid'd, unrelated to
REM the APK, and cannot read its SharedPreferences -- it restarts the agent 2s after the
REM APK kills it. continue (not break) so unticking the box resumes watching.
set "PAUSEF=/sdcard/Android/data/com.autoagent/files/agent.paused"
REM Remote wake: while the gate is down the agent is gone and the server cannot reach this phone
REM at all -- this sh loop is the only thing left, so it polls. See aa.bat for why the URL has no
REM & (parse-time background operator) and why the test is written [ x$R = xrun ].
REM agent.paused.local = stopped by hand on the phone (APK checkbox); the server must not override.
set "APIB=http://%SRVIP%:%PORT%"
"%ADB%" -s %SERIAL% shell "rm -f %PAUSEF% %PAUSEF%.local" >nul 2>&1
REM Lift the gate first -- re-activating a previously stopped device would otherwise look
REM like "installed but never online" (the agent checks the gate at startup and exits).
"%ADB%" -s %SERIAL% shell "nohup sh -c ': >%T%/agent.log; cd %T%; G(){ curl -s -m 8 $1 || wget -q -O - $1; }; WB=%APIB%/api/agent/wake/$(getprop ro.serialno); while true; do if [ -f %PAUSEF% ]; then U=$WB; if [ -f %PAUSEF%.local ]; then U=$WB/local; fi; R=$(G $U); [ x$R = xrun ] && rm -f %PAUSEF% %PAUSEF%.local && continue; sleep 60; continue; fi; LD_LIBRARY_PATH=%T% ./agent.bin -server %WSURL% >>%T%/agent.log 2>&1; rc=$?; if [ $rc = 3 ]; then echo watchdog: another agent holds the lock, recheck in 5min >>%T%/agent.log; sleep 300; continue; fi; echo watchdog: agent exited rc=$rc, restart in 2s >>%T%/agent.log; sleep 2; done' </dev/null >/dev/null 2>&1 & exit"

echo [3/3] done.
echo    Agent is running detached; you can unplug USB now.
echo    Server must listen on %SRVIP%:%PORT% (allow it through the firewall).
echo    After a phone REBOOT: run this activate.bat again (no-root can't boot-autostart).
echo ============================================
pause
