@echo off
setlocal enableextensions
REM ============================================================
REM  aa.bat - single entry for AutoAgent: build + activate.
REM  ASCII only. Replaces build-all + activate-adb (one script).
REM
REM  Modes:
REM    aa build [noapk]                          rebuild agents (+APK)
REM    aa run  [serial] [server] [token] [dev]   deploy + start (no manual tap)
REM    aa all  [serial] [server] [token] [dev]   build then run
REM
REM  run auto-picks path by device:
REM    rooted  -> install APK + am start-foreground-service (app manages agent)
REM    no-root -> adb push agent+libs+model + nohup (direct, no app needed)
REM
REM  server default = ws://127.0.0.1:9091/agent (also sets adb reverse).
REM  public example: aa run 63dfa249 wss://your-domain/agent YOUR_TOKEN redmi
REM  leidian/nox: set AA_ADB=E:\leidian\LDPlayer9\adb.exe first.
REM ============================================================
set "ROOT=%~dp0"
if "%ROOT:~-1%"=="\" set "ROOT=%ROOT:~0,-1%"
set "MODE=%~1"

if /i "%MODE%"=="build" ( call :build "%~2" & exit /b %ERRORLEVEL% )
if /i "%MODE%"=="run"   ( call :activate "%~2" "%~3" "%~4" "%~5" & exit /b %ERRORLEVEL% )
if /i "%MODE%"=="all" (
  call :build ""
  if errorlevel 1 exit /b 1
  call :activate "%~2" "%~3" "%~4" "%~5"
  exit /b %ERRORLEVEL%
)
echo Usage:
echo   aa build [noapk]                          rebuild agents (+APK)
echo   aa run  [serial] [server] [token] [dev]   deploy + start (no manual tap)
echo   aa all  [serial] [server] [token] [dev]   build then run
exit /b 1

REM ---------------------------------------------------------- build
:build
set "GO=C:\Program Files\Go\bin\go.exe"
if not exist "%GO%" for /f "delims=" %%g in ('where go 2^>nul') do set "GO=%%g"
if not exist "%GO%" ( echo [X] Go not found & exit /b 1 )
set "NDK=C:\Users\Public\android-ndk-r27c"
set "OCVW=C:\Users\Public\OpenCV-android-sdk\sdk\native"
set "TC=%NDK%\toolchains\llvm\prebuilt\windows-x86_64\bin"
set "OCV=%OCVW:\=/%"
set "YROOT=%ROOT:\=/%/agent/resources/libs"
if not exist "%TC%\aarch64-linux-android21-clang.cmd" ( echo [X] NDK not found & exit /b 1 )

echo === [1/3] build agents (all ABIs) ===
REM One line per architecture. An ABI whose material is missing (NDK clang / OpenCV /
REM libyolo / libppocr) is SKIPPED, not fatal -- armeabi-v7a has no ncnn/OpenCV prebuilt
REM yet, and we still want the other three. Only arm64 is required (real phones).
REM Keep this list in sync with: payload.rs ABI_TABLE, client-portable\build-portable.ps1
REM $AbiTable, AutoAgent\sync-assets.bat.
call :goagent arm64-v8a   arm64 aarch64-linux-android21   agent.bin       1
if errorlevel 1 exit /b 1
call :goagent armeabi-v7a arm   armv7a-linux-androideabi21 agent-arm.bin   0
call :goagent x86_64      amd64 x86_64-linux-android21    agent-amd64.bin 0
call :goagent x86         386   i686-linux-android21       agent-386.bin   0
set "CC=" & set "CXX=" & set "CGO_ENABLED=" & set "GOOS=" & set "GOARCH=" & set "GOARM="
set "CGO_CPPFLAGS=" & set "CGO_CXXFLAGS=" & set "CGO_LDFLAGS="

echo === [2/3] sync assets into APK ===
call "%ROOT%\AutoAgent\sync-assets.bat"

if /i "%~1"=="noapk" ( echo (skip APK) & echo === DONE (agents only) === & goto :eof )

echo === [3/3] repackage APK (gradle assembleDebug) ===
set "JAVA_HOME=C:\Users\Public\jdk17"
set "ANDROID_HOME=C:\Users\Public\android-sdk"
pushd "%ROOT%\AutoAgent"
call "%ROOT%\AutoAgent\gradlew.bat" assembleDebug
if errorlevel 1 ( popd & echo [X] APK build failed & exit /b 1 )
popd
echo === DONE ===
echo APK: %ROOT%\AutoAgent\app\build\outputs\apk\debug\app-debug.apk
goto :eof

REM ------------------------------------------------------- activate
:activate
set "ADB=%ROOT%\tools\adb\adb.exe"
if not exist "%ADB%" set "ADB=adb"
if defined AA_ADB set "ADB=%AA_ADB%"
set "PKG=com.autoagent"
set "TMP=/data/local/tmp"
set "SERIAL=%~1"
set "SERVER=%~2"
set "TOKEN=%~3"
set "DEVID=%~4"
if "%SERVER%"=="" set "SERVER=ws://127.0.0.1:9091/agent"
set "SFLAG="
if not "%SERIAL%"=="" set "SFLAG=-s %SERIAL%"

echo [*] detect root...
set "ISROOT=0"
"%ADB%" %SFLAG% shell "su -c id" 2>nul | find "uid=0" >nul && set "ISROOT=1"
if "%ISROOT%"=="1" ( echo     rooted: app-managed path & goto :act_root )
echo     no root: adb-direct path
goto :act_noroot

:act_root
set "APK=%ROOT%\AutoAgent\app\build\outputs\apk\debug\app-debug.apk"
if not exist "%APK%" ( echo [X] APK not found, run: aa build & goto :eof )
echo [1/4] install APK...
"%ADB%" %SFLAG% install -r "%APK%"
if errorlevel 1 (
  echo     plain install blocked, trying root pm install...
  "%ADB%" %SFLAG% push "%APK%" %TMP%/aa.apk >nul
  "%ADB%" %SFLAG% shell "su -c 'pm install -r -g %TMP%/aa.apk'"
)
echo [2/4] adb reverse (only when server is 127.0.0.1)...
echo %SERVER% | find "127.0.0.1" >nul && ( "%ADB%" %SFLAG% reverse tcp:9091 tcp:9091 & echo     reverse tcp:9091 set )
echo [3/4] start service with config (no tap)...
set "EX=--es server %SERVER%"
if not "%TOKEN%"=="" set "EX=%EX% --es token %TOKEN%"
if not "%DEVID%"=="" set "EX=%EX% --es deviceId %DEVID%"
"%ADB%" %SFLAG% shell "su -c 'am start-foreground-service -n %PKG%/.AgentService %EX%'"
echo [4/4] wait then tail log...
ping -n 6 127.0.0.1 >nul
"%ADB%" %SFLAG% shell "su -c 'tail -n 12 %TMP%/agent.log'"
echo.
echo === activation sent (server=%SERVER%). Console: device should come online. ===
goto :eof

:act_noroot
echo [1/5] detect abi...
REM Pick from ro.product.cpu.abilist, first one we actually built -- NOT a substring match
REM on the primary abi. Two reasons the old `find "x86"` was wrong: it matched x86_64 and
REM handed the device a 32-bit kernel even when agent-amd64.bin existed, and it could not
REM express "this device also runs armeabi-v7a". The device's own list is already ordered
REM by preference and already contains every compatible fallback, so walking it is enough.
REM Same rule as payload.rs / deploy-phone\...bat.
set "ABILIST="
for /f "delims=" %%x in ('""%ADB%" %SFLAG% shell getprop ro.product.cpu.abilist"') do set "ABILIST=%%x"
set "ABILIST=%ABILIST: =%"
if not defined ABILIST for /f "delims=" %%x in ('""%ADB%" %SFLAG% shell getprop ro.product.cpu.abi"') do set "ABILIST=%%x"
set "BIN=" & set "LIBDIR="
for %%a in (%ABILIST%) do call :pickabi %%a
if not defined BIN (
  echo [X] no kernel we built runs on this device. it supports: %ABILIST%
  echo     build one with: aa build   ^(or drop in the missing ncnn/OpenCV prebuilts^)
  goto :eof
)
echo     abilist=%ABILIST%  using=%LIBDIR%  bin=%BIN%
echo [2/5] adb reverse (only when server is 127.0.0.1)...
echo %SERVER% | find "127.0.0.1" >nul && ( "%ADB%" %SFLAG% reverse tcp:9091 tcp:9091 & echo     reverse tcp:9091 set )
REM Enable adb-tcp so the APK's built-in adb can self-activate later (survives until reboot, no PC needed).
REM Android never has this on by default (security); we turn it on during this one PC activation.
REM Skip for 127.0.0.1 dev: `adb tcpip` restarts adbd and would drop the reverse tunnel above.
echo %SERVER% | find "127.0.0.1" >nul || ( echo [*] enable adb-tcp :5555 for app self-activation... & "%ADB%" %SFLAG% tcpip 5555 >nul 2>&1 & ping -n 3 127.0.0.1 >nul )
echo [3/5] push agent + libs + models...
for %%L in (libc++_shared.so libopencv_java4.so libyolo.so) do "%ADB%" %SFLAG% push "%ROOT%\agent\resources\libs\%LIBDIR%\%%L" %TMP%/%%L >nul && echo     lib %%L
for %%M in (yolov8n.bin yolov8n.param) do "%ADB%" %SFLAG% push "%ROOT%\agent\resources\models\yolo\%%M" %TMP%/%%M >nul && echo     model %%M
REM OCR: libppocr.so (x86 push fails silently if not built) + PP-OCRv5 models (device uses ocr_ prefix)
"%ADB%" %SFLAG% push "%ROOT%\agent\resources\libs\%LIBDIR%\libppocr.so" %TMP%/libppocr.so >nul 2>&1 && echo     lib libppocr.so
"%ADB%" %SFLAG% push "%ROOT%\agent\resources\models\ocr\det.param" %TMP%/ocr_det.param >nul && echo     model ocr_det.param
"%ADB%" %SFLAG% push "%ROOT%\agent\resources\models\ocr\det.bin" %TMP%/ocr_det.bin >nul && echo     model ocr_det.bin
"%ADB%" %SFLAG% push "%ROOT%\agent\resources\models\ocr\rec.param" %TMP%/ocr_rec.param >nul && echo     model ocr_rec.param
"%ADB%" %SFLAG% push "%ROOT%\agent\resources\models\ocr\rec.bin" %TMP%/ocr_rec.bin >nul && echo     model ocr_rec.bin
if exist "%ROOT%\agent\resources\utils.dex" "%ADB%" %SFLAG% push "%ROOT%\agent\resources\utils.dex" %TMP%/utils.dex >nul && echo     utils.dex
"%ADB%" %SFLAG% push "%BIN%" %TMP%/agent.bin >nul && echo     agent.bin
"%ADB%" %SFLAG% shell "chmod 755 %TMP%/agent.bin"
REM ADBKeyBoard: automation IME for reliable Chinese input (triggers suggestions where setText fails).
REM MUST pm install ON THE DEVICE, not `adb install` -- MIUI/HyperOS blocks adb-initiated installs
REM (INSTALL_FAILED_USER_RESTRICTED). On-device `pm install -i com.android.shell` bypasses it. Verified A14.
REM Install + ENABLE only, do NOT `ime set` it default -- it has no visible keyboard, so making it
REM default would stop a human typing on this phone. The agent switches to it on demand and switches
REM back (see motion/ime.go). Best-effort: absent/failed install just falls the agent back to the bridge.
set "ADBKB=%ROOT%\third_party\adbkeyboard\ADBKeyboard.apk"
if exist "%ADBKB%" (
  "%ADB%" %SFLAG% push "%ADBKB%" %TMP%/ADBKeyboard.apk >nul 2>&1
  "%ADB%" %SFLAG% shell "pm install -r -i com.android.shell %TMP%/ADBKeyboard.apk" >nul 2>&1
  "%ADB%" %SFLAG% shell "ime enable com.android.adbkeyboard/.AdbIME" >nul 2>&1
  echo     ADBKeyBoard installed + enabled (switched on demand, not default)
)
echo [4/5] launch (nohup, keepalive)...
set "AARGS=-server %SERVER%"
if not "%TOKEN%"=="" set "AARGS=%AARGS% -token %TOKEN%"
if not "%DEVID%"=="" set "AARGS=%AARGS% -id %DEVID%"
set "AARGS=%AARGS% -keepalive"
"%ADB%" %SFLAG% shell "pkill -f agent.bin" >nul 2>&1
REM Watchdog respawn: a tiny sh loop restarts agent 2s after the OS (LMK) kills it. sh is far smaller than
REM agent, so much less likely to be killed. Heavy foreground app + OCR memory spikes can kill a non-root
REM agent; the durable fix is the root APK foreground service.
REM Watchdog checks the pause gate each round. The gate is the file written by the APK's
REM "stop kernel" checkbox. Without this check the checkbox does nothing for adb-launched
REM agents: this loop is setsid'd (PPID=1), has no relation to the APK, and cannot read the
REM APK's private SharedPreferences -- so it happily restarts the agent 2s after the APK
REM kills it. Verified on a real device.
REM continue (not break): the checkbox can be unticked, so the watchdog must stay around
REM ready to resume -- non-root agents get silently reaped by LMK and need someone watching.
REM Same reason rc=3 (another agent already holds the singleton lock) no longer breaks out:
REM this loop is ALSO the remote-wake poller, and break made wake impossible on any device
REM where the APK had grabbed the lock first -- nobody was left to ask the server. Verified on
REM a real device: "duplicate agent, stop watching" and from then on the phone could only be
REM revived by hand. 5 min, not 2s, so two watchdogs can't spin each other up.
set "PAUSEF=/sdcard/Android/data/com.autoagent/files/agent.paused"
REM Remote wake. Once the gate is down the agent is GONE, so the server can no longer reach the
REM device at all -- the only thing still alive is this sh loop. So it has to ask, every 60s.
REM The URL is baked in right here, from the same source as -server/-token: it is install config.
REM Four things below look odd and every one of them is forced:
REM   - no & in the URL. The whole loop lives inside sh -c '...' and & is parsed as a background
REM     operator AT PARSE TIME, cutting the command in half with no trace. Hence id in the path.
REM   - no double quotes. The outer layer is cmd's "..."; adding quotes breaks the pairing.
REM     Hence [ x$R = xrun ] -- $R is empty when curl fails and without the x that is a syntax error.
REM   - wget fallback. curl exists on most ROMs (verified: /system/bin/curl 8.0.1 on A14) but is
REM     not guaranteed.
REM   - agent.paused.local means a human raised the gate on the phone itself (APK checkbox).
REM     We still poll, but via .../wake/<id>/local -- the server answers "run" for that one ONLY
REM     when somebody actually pressed wake, never just because it has no record of a stop.
REM     (Earlier this branch skipped polling entirely. Then pressing wake did nothing while the
REM     API happily reported success -- hit for real on 63dfa249.)
REM     The marker goes in the PATH, not &local=1, for the same & reason as above.
set "APIB=%SERVER:wss://=https://%"
set "APIB=%APIB:ws://=http://%"
set "APIB=%APIB:/agent=%"
REM Same id the agent registers under: it reads this very prop when -id is empty.
set "IDEXPR=$(getprop ro.serialno)"
if not "%DEVID%"=="" set "IDEXPR=%DEVID%"
REM Lift the gate before launching. Re-flashing a device that was stopped earlier would
REM otherwise look like "installed fine but never comes online": the agent checks the gate
REM at startup and exits immediately. Installing IS the intent to run.
"%ADB%" %SFLAG% shell "rm -f %PAUSEF% %PAUSEF%.local" >nul 2>&1
"%ADB%" %SFLAG% shell "nohup sh -c ': >%TMP%/agent.log; cd %TMP%; G(){ curl -s -m 8 $1 || wget -q -O - $1; }; WB=%APIB%/api/agent/wake/%IDEXPR%; TK=?token=%TOKEN%; while true; do if [ -f %PAUSEF% ]; then U=$WB$TK; if [ -f %PAUSEF%.local ]; then U=$WB/local$TK; fi; R=$(G $U); [ x$R = xrun ] && rm -f %PAUSEF% %PAUSEF%.local && continue; sleep 60; continue; fi; LD_LIBRARY_PATH=%TMP% ./agent.bin %AARGS% >>%TMP%/agent.log 2>&1; rc=$?; if [ $rc = 3 ]; then echo watchdog: another agent holds the lock, recheck in 5min >>%TMP%/agent.log; sleep 300; continue; fi; echo watchdog: agent exited rc=$rc, restart in 2s >>%TMP%/agent.log; sleep 2; done' </dev/null >/dev/null 2>&1 &"
echo [5/5] wait then tail log...
ping -n 6 127.0.0.1 >nul
"%ADB%" %SFLAG% shell "tail -n 12 %TMP%/agent.log"
echo.
echo === launched (server=%SERVER%). Console: device should come online. ===
goto :eof

REM ---------------------------------------------------------- helpers
REM :goagent <abi> <goarch> <clang-prefix> <out.bin> <required 1|0>
REM Cross-compiles one architecture's kernel. Skips (exit 0) when any of its material is
REM absent; only a REQUIRED abi turns that into a failure. Never leave a half-built abi
REM around: the four so and the bin must match, or the device segfaults at load.
:goagent
set "_ABI=%~1"
set "_GOARCH=%~2"
set "_CP=%~3"
set "_OUT=%~4"
set "_MUST=%~5"
set "_LIB=%ROOT%\agent\resources\libs\%_ABI%"
if not exist "%TC%\%_CP%-clang.cmd"        ( echo     [skip] %_ABI%: no NDK clang %_CP% & goto :goagent_absent )
if not exist "%OCVW%\libs\%_ABI%\libopencv_java4.so" ( echo     [skip] %_ABI%: no OpenCV libs\%_ABI% & goto :goagent_absent )
if not exist "%_LIB%\libyolo.so"           ( echo     [skip] %_ABI%: no libyolo.so ^(agent\yolo\native\build.bat^) & goto :goagent_absent )
REM -lppocr: the agent's ppocr package always cgo-links libppocr.so (OCR); without it ld
REM errors with undefined ppocr_*. So a missing libppocr.so means this abi cannot be built.
if not exist "%_LIB%\libppocr.so"          ( echo     [skip] %_ABI%: no libppocr.so ^(agent\ppocr\native\build.bat^) & goto :goagent_absent )
echo     building %_ABI% -^> %_OUT% ...
set "CC=%TC%\%_CP%-clang.cmd"
set "CXX=%TC%\%_CP%-clang++.cmd"
set "CGO_ENABLED=1"
set "GOOS=android"
set "GOARCH=%_GOARCH%"
REM 32-bit ARM must pin GOARM=7: the armeabi-v7a NDK clang only emits v7 code, while Go's
REM default varies by version. A mismatch compiles fine and SIGILLs on the device.
set "GOARM="
if "%_GOARCH%"=="arm" set "GOARM=7"
set "CGO_CPPFLAGS=-I%OCV%/jni/include"
set "CGO_CXXFLAGS=-I%OCV%/jni/include -std=c++11"
set "CGO_LDFLAGS=-L%OCV%/libs/%_ABI% -lopencv_java4 -L%YROOT%/%_ABI% -lyolo -lppocr -llog"
pushd "%ROOT%\agent"
REM -trimpath -ldflags "-s -w": strip symbols/DWARF/paths, ~30% smaller (the hot-update
REM package ships only this bin, so size matters).
REM -checklinkname=0: pion/anet uses //go:linkname on net.zoneCache; Go 1.23+ rejects it at link time. Do not remove.
"%GO%" build -trimpath -ldflags "-s -w -checklinkname=0" -o %_OUT% .
set "_RC=%ERRORLEVEL%"
popd
if not "%_RC%"=="0" (
  echo     [X] %_ABI% build failed
  if "%_MUST%"=="1" exit /b 1
  exit /b 0
)
echo     [OK] %_ABI% -^> agent\%_OUT%
exit /b 0
:goagent_absent
if "%_MUST%"=="1" ( echo [X] %_ABI% is required ^(real phones run it^) & exit /b 1 )
exit /b 0

REM :pickabi <abi> -- first device abi we have a COMPLETE kernel for wins (first call wins,
REM so the device's own preference order decides). Complete = bin + the so set; half a set
REM would push fine and then fail to load on the device.
:pickabi
if defined BIN exit /b 0
set "_B="
if "%~1"=="arm64-v8a"   set "_B=agent.bin"
if "%~1"=="armeabi-v7a" set "_B=agent-arm.bin"
if "%~1"=="x86_64"      set "_B=agent-amd64.bin"
if "%~1"=="x86"         set "_B=agent-386.bin"
if not defined _B exit /b 0
if not exist "%ROOT%\agent\%_B%" exit /b 0
if not exist "%ROOT%\agent\resources\libs\%~1\libppocr.so" exit /b 0
set "BIN=%ROOT%\agent\%_B%"
set "LIBDIR=%~1"
exit /b 0