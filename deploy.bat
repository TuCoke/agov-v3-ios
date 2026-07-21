@echo off
REM =====================================================================
REM  deploy.bat  --  ONE-SHOT device flash + run.
REM
REM  For every connected adb device (real phone or emulator, one or many):
REM    1. push the abi-matching agent binary
REM    2. push native libs  (libc++_shared / libopencv_java4 / libyolo)
REM    3. push yolo model    (yolov8n.bin / yolov8n.param)
REM    4. adb reverse :PORT   (so 127.0.0.1 reaches this PC over USB)
REM    5. launch the agent with KEEPALIVE ON and a multi-endpoint list:
REM         ws://127.0.0.1  (adb, while USB plugged)
REM         ws://<PC-LAN-IP> (WiFi, works after you unplug USB)
REM       -> first-time setup over USB, then it stays up on the LAN.
REM  Also starts the PC server on :PORT if it is not already running.
REM
REM  FRP / remote later:  set FRPC=ws://your-vps:9091/agent  before running
REM  (or wss://domain/agent) and it is appended as another endpoint; you can
REM  also switch a device to it live from the console (settings -> ??).
REM
REM  Prereq: prebuilt agent binaries in agent\ :
REM    agent\agent.bin        (arm64-v8a, real phones)   <- run.bat builds it
REM    agent\agent-386.bin    (x86, most emulators)
REM    agent\agent-amd64.bin  (x86_64, optional)
REM  Config below or via env:  ADB  PORT  FRPC
REM  (Use the adb that matches your emulator, or several adb versions fight.)
REM =====================================================================
setlocal enableextensions enabledelayedexpansion

if "%ADB%"==""  set "ADB=E:\leidian\LDPlayer9\adb.exe"
if "%PORT%"=="" set "PORT=9091"
REM optional public-server auth token (must equal server's AUTOGO_TOKEN)
set "TOKENARG="
if not "%TOKEN%"=="" set "TOKENARG=-token %TOKEN%"
set "TMP=/data/local/tmp"
set "HERE=%~dp0"
set "LIBSRC=%HERE%agent\resources\libs"
set "MODELSRC=%HERE%agent\resources\models\yolo"

REM PC LAN IP for the WiFi endpoint (NIC with a default gateway; .Where form = no pipe for cmd)
for /f "delims=" %%i in ('powershell -NoProfile -Command "@((Get-NetIPConfiguration).Where({$_.IPv4DefaultGateway -ne $null}).IPv4Address.IPAddress)[0]"') do set "LANIP=%%i"
set "WSURLS=ws://127.0.0.1:%PORT%/agent,ws://%LANIP%:%PORT%/agent"
if not "%FRPC%"=="" set "WSURLS=%WSURLS%,%FRPC%"

echo ADB       : %ADB%
echo Endpoints : %WSURLS%
echo Keepalive : ON
if not "%TOKEN%"=="" (echo Token     : set) else (echo Token     : none ^(local, no auth^))
echo.

REM start the PC server if it is not already listening on :PORT
powershell -NoProfile -Command "if(Get-NetTCPConnection -LocalPort %PORT% -State Listen -EA SilentlyContinue){exit 0}else{exit 1}" >nul 2>&1
if errorlevel 1 (
  if exist "%HERE%server\server.exe" (
    echo [server] starting %HERE%server\server.exe on :%PORT% ...
    start "autogov-server" /d "%HERE%server" "%HERE%server\server.exe" -addr :%PORT%
    timeout /t 2 >nul
  ) else (
    echo [warn] server not running and server\server.exe not found - build it ^(run.bat^) and start it, or devices will just keep retrying.
  )
) else (
  echo [server] already running on :%PORT%
)
echo.

set "COUNT=0"
for /f "skip=1 tokens=1,2" %%a in ('""%ADB%" devices"') do (
  if "%%b"=="device" ( set /a COUNT+=1 & call :deploy %%a )
)
echo.
echo Done. Flashed %COUNT% device(s). Console: http://127.0.0.1:%PORT%/
exit /b 0

:deploy
set "S=%~1"
echo === %S% ===
set "ABI="
set "FORCELIB="
for /f "delims=" %%x in ('""%ADB%" -s %S% shell getprop ro.product.cpu.abi"') do set "ABI=%%x"
set "ABI=%ABI: =%"
set "BIN="
set "LIBDIR="
if "%ABI%"=="arm64-v8a" set "BIN=%HERE%agent\agent.bin" & set "LIBDIR=arm64-v8a"
if "%ABI%"=="x86"       set "BIN=%HERE%agent\agent-386.bin" & set "LIBDIR=x86"
if "%ABI%"=="x86_64" (
  if exist "%HERE%agent\agent-amd64.bin" (
    set "BIN=%HERE%agent\agent-amd64.bin" & set "LIBDIR=x86_64"
  ) else (
    REM no native 64-bit build: x86_64 runs 32-bit x86 too. force libs: the device
    REM (e.g. a clone) may carry 64-bit libs the "exists" check can't tell apart.
    set "BIN=%HERE%agent\agent-386.bin" & set "LIBDIR=x86"
    echo   note: x86_64 device, no amd64 build - using 32-bit x86 agent
  )
)
if "%BIN%"=="" ( echo   [skip] unsupported abi: %ABI% & goto :eof )
if not exist "%BIN%" ( echo   [skip] binary not built: %BIN% - build it first & goto :eof )
echo   abi=%ABI%  bin=%BIN%

REM Always push native libs (do NOT skip-if-exists). A leftover lib of a
REM different arch (run.bat pushes arm64; a clone may carry 64-bit) would break
REM linking ("64-bit instead of 32-bit"). Libs are small enough to push each run.
for %%L in (libc++_shared.so libopencv_java4.so libyolo.so) do (
  echo   lib: %%L & "%ADB%" -s %S% push "%LIBSRC%\%LIBDIR%\%%L" %TMP%/%%L
)
REM yolo model files (agent loads them from /data/local/tmp, hardcoded)
for %%M in (yolov8n.bin yolov8n.param) do "%ADB%" -s %S% push "%MODELSRC%\%%M" %TMP%/%%M >nul && echo   model ok: %%M

REM stop old, push agent, launch with keepalive ON
"%ADB%" -s %S% shell "pkill -f agent.bin" >nul 2>&1
"%ADB%" -s %S% push "%BIN%" %TMP%/agent.bin
"%ADB%" -s %S% shell "chmod 755 %TMP%/agent.bin"
"%ADB%" -s %S% reverse tcp:%PORT% tcp:%PORT% >nul 2>&1
"%ADB%" -s %S% shell "echo '' > %TMP%/agent.log"
"%ADB%" -s %S% shell "LD_LIBRARY_PATH=%TMP% nohup %TMP%/agent.bin -server '%WSURLS%' -id %S% -keepalive %TOKENARG% >%TMP%/agent.log 2>&1 &"
echo   launched (keepalive ON), id=%S%
goto :eof
