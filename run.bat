@echo off
setlocal enableextensions

REM ===== AutoGo portable one-click launcher (ASCII only) =====
REM Repo can live anywhere; adb is bundled under tools\adb.
REM If Go+NDK+OpenCV are present it rebuilds; otherwise it uses the
REM prebuilt agent.bin / server.exe / *.so shipped in the repo.

REM ROOT = folder of this .bat (drop trailing backslash). Most robust form.
set "ROOT=%~dp0"
if "%ROOT:~-1%"=="\" set "ROOT=%ROOT:~0,-1%"

REM Bundled adb (tools\adb = platform-tools v1.0.41, ships with the repo so any PC works
REM without installing Android SDK). Keep it v41 to match modern IDE adb and avoid the
REM "adb server version mismatch, killing" daemon war that breaks device detection.
REM Relative path -> portable: copy the whole folder to another PC and run.bat just works.
set "ADB=%ROOT%\tools\adb\adb.exe"
if not exist "%ADB%" for /f "delims=" %%g in ('where adb 2^>nul') do set "ADB=%%g"
set "PORT=9091"
set "WSURL=ws://127.0.0.1:%PORT%/agent"
REM PC LAN IP (WiFi fallback: after USB unplug the agent uses this). Take the IP of the NIC with a default gateway.
set "LANIP="
for /f "usebackq delims=" %%i in (`powershell -NoProfile -Command "(Get-NetIPConfiguration ^| Where-Object {$_.IPv4DefaultGateway -ne $null} ^| Select-Object -First 1 -ExpandProperty IPv4Address).IPAddress"`) do set "LANIP=%%i"
if defined LANIP (set "WSURLS=ws://127.0.0.1:%PORT%/agent,ws://%LANIP%:%PORT%/agent") else (set "WSURLS=ws://127.0.0.1:%PORT%/agent")

REM Go: prefer PATH, else common install path; if missing, skip build and use prebuilt.
set "GO="
for /f "delims=" %%g in ('where go 2^>nul') do if not defined GO set "GO=%%g"
if not defined GO if exist "C:\Program Files\Go\bin\go.exe" set "GO=C:\Program Files\Go\bin\go.exe"

REM NDK + OpenCV: only needed to REBUILD the cgo agent; otherwise prebuilt agent.bin is used.
set "NDK=C:\Users\Public\android-ndk-r27c"
set "OCV=C:\Users\Public\OpenCV-android-sdk\sdk\native"

REM Optional AI (LLM multi-step) config from a local, gitignored llm.env
REM Format: one KEY=VALUE per line -> LLM_API_KEY, LLM_BASE_URL, LLM_MODEL
set "HASLLM=0"
if exist "%ROOT%\llm.env" (
  for /f "usebackq eol=# tokens=1* delims==" %%a in ("%ROOT%\llm.env") do set "%%a=%%b"
  set "AUTOGO_LLM_URL=http://127.0.0.1:8010/locate"
  set "HASLLM=1"
)
set "PY="
for /f "delims=" %%p in ('where py 2^>nul') do if not defined PY set "PY=%%p"
if not defined PY for /f "delims=" %%p in ('where python 2^>nul') do if not defined PY set "PY=%%p"

echo ============================================
echo    AutoGo cloud-control (portable)
echo    ROOT=%ROOT%
echo ============================================

if not exist "%ADB%" ( echo    [X] bundled adb not found at "%ADB%" & pause & exit /b 1 )

echo [1/6] waiting for device...
REM Clean slate: kill any already-running (possibly other-version) adb server first, so our
REM bundled v41 becomes the sole adb daemon. Prevents the "server version mismatch, killing"
REM churn that silently breaks reverse/push and leaves the phone unable to connect.
"%ADB%" kill-server >nul 2>&1
"%ADB%" start-server >nul 2>&1
"%ADB%" wait-for-device
set "SERIAL="
for /f "usebackq delims=" %%s in (`"%ADB%" get-serialno 2^>nul`) do set "SERIAL=%%s"
if "%SERIAL%"=="" ( echo    [X] no device & "%ADB%" devices & pause & exit /b 1 )
echo    device: %SERIAL%

set "ISROOT=0"
"%ADB%" -s %SERIAL% shell "su -c id" 2>nul | find "uid=0" >nul && set "ISROOT=1"
if "%ISROOT%"=="1" (echo    [OK] rooted -- on-device agent + OpenCV) else (echo    [!] no root -- adbagent bridge)

echo [2/6] server binary...
if defined GO (pushd "%ROOT%\server" & "%GO%" build -trimpath -ldflags "-s -w -checklinkname=0" -o server.exe . & popd)
if not exist "%ROOT%\server\server.exe" ( echo    [X] no server.exe and no Go to build & pause & exit /b 1 )

echo [3/6] agent binary...
if "%ISROOT%"=="0" goto build_adbagent
REM Use prebuilt agent.bin by default (fast). Set REBUILD=1 to recompile via NDK+OpenCV.
if not "%REBUILD%"=="1" if exist "%ROOT%\agent\agent.bin" ( echo    using prebuilt agent.bin & goto check_agent )
set "CANBUILD=1"
if not defined GO set "CANBUILD=0"
if not exist "%NDK%\toolchains\llvm\prebuilt\windows-x86_64\bin\aarch64-linux-android21-clang.cmd" set "CANBUILD=0"
if not exist "%OCV%\libs\arm64-v8a\libopencv_java4.so" set "CANBUILD=0"
if "%CANBUILD%"=="0" ( echo    no Go/NDK/OpenCV - using prebuilt agent.bin & goto check_agent )
echo    rebuilding agent via NDK + OpenCV, may take about 1 min...
set "TC=%NDK%\toolchains\llvm\prebuilt\windows-x86_64\bin"
set "CC=%TC%\aarch64-linux-android21-clang.cmd"
set "CXX=%TC%\aarch64-linux-android21-clang++.cmd"
set "CGO_ENABLED=1" & set "GOOS=android" & set "GOARCH=arm64"
set "OCVSL=%OCV:\=/%"
set "CGO_CPPFLAGS=-I%OCVSL%/jni/include"
set "CGO_CXXFLAGS=-I%OCVSL%/jni/include -std=c++11"
REM 注意:agent 里 yolo 包用 cgo 调 libyolo.so(yolo_load/detect/close),链接必须带 -lyolo,
REM 否则 ld.lld 报 undefined symbol。libyolo.so 由 agent\yolo\native\build.bat 预编到 resources\libs\<abi>\。
set "YOLOSL=%ROOT:\=/%/agent/resources/libs/arm64-v8a"
set "CGO_LDFLAGS=-L%OCVSL%/libs/arm64-v8a -lopencv_java4 -L%YOLOSL% -lyolo -llog"
pushd "%ROOT%\agent" & "%GO%" build -trimpath -ldflags "-s -w -checklinkname=0" -o agent.bin . & popd
set "CC=" & set "CXX=" & set "CGO_ENABLED=" & set "GOOS=" & set "GOARCH="
:check_agent
if not exist "%ROOT%\agent\agent.bin" ( echo    [X] no prebuilt agent.bin and cannot build & pause & exit /b 1 )
goto after_build
:build_adbagent
if defined GO (pushd "%ROOT%\adbagent" & "%GO%" build -trimpath -ldflags "-s -w -checklinkname=0" -o adbagent.exe . & popd)
:after_build
echo    ok

echo [4/6] starting server...
REM Firewall: allow WS %PORT% (TCP) + discovery 9092 (UDP). Needs admin; failure is non-fatal.
netsh advfirewall firewall add rule name="autogov-ws-%PORT%" dir=in action=allow protocol=TCP localport=%PORT% >nul 2>&1
netsh advfirewall firewall add rule name="autogov-discovery" dir=in action=allow protocol=UDP localport=9092 >nul 2>&1
taskkill /f /im server.exe >nul 2>&1
timeout /t 1 >nul
if "%HASLLM%"=="1" (
  if defined PY (
    echo    LLM adapter on :8010 ^(model=%LLM_MODEL%^)
    REM Force PORT=8010 for app.py: it reads env PORT, else inherits this script's PORT=9091
    REM and grabs 9091 (IPv4 0.0.0.0 beats Go's :: for loopback) -> console root 404.
    start "AutoGo LLM :8010" /d "%ROOT%\locate-adapter" cmd /k "set PORT=8010&& "%PY%" app.py"
    timeout /t 1 >nul
  ) else (
    echo    [!] llm.env found but Python missing -- AI step disabled
  )
) else (
  echo    ^(no llm.env -- AI multi-step disabled; screen/inject/findtap still work^)
)
start "AutoGo Server %PORT%" /d "%ROOT%\server" cmd /k .\server.exe -addr :%PORT% -web web
timeout /t 3 >nul
REM Verify the server is really listening on %PORT% (else the agent just gets connection refused).
netstat -ano | findstr ":%PORT%" | find "LISTENING" >nul && (echo    server up on :%PORT%) || (echo    [!] server NOT up on :%PORT% -- check the "AutoGo Server" window for the error)

echo [5/6] deploying agent...
if "%ISROOT%"=="1" goto agent_root
start "AutoGo Agent adb %SERIAL%" /d "%ROOT%\adbagent" cmd /k .\adbagent.exe -adb "%ADB%" -s %SERIAL% -server %WSURL%
goto agent_done
:agent_root
"%ADB%" -s %SERIAL% reverse tcp:%PORT% tcp:%PORT% >nul
"%ADB%" -s %SERIAL% shell "su -c 'pkill -f agent.bin'" >nul 2>&1
timeout /t 1 >nul
"%ADB%" -s %SERIAL% push "%ROOT%\agent\agent.bin" /data/local/tmp/agent.bin
"%ADB%" -s %SERIAL% push "%ROOT%\agent\resources\libs\arm64-v8a\libopencv_java4.so" /data/local/tmp/libopencv_java4.so
"%ADB%" -s %SERIAL% push "%ROOT%\agent\resources\libs\arm64-v8a\libc++_shared.so" /data/local/tmp/libc++_shared.so
"%ADB%" -s %SERIAL% push "%ROOT%\agent\resources\libs\arm64-v8a\libyolo.so" /data/local/tmp/libyolo.so
"%ADB%" -s %SERIAL% push "%ROOT%\agent\resources\models\yolo\yolov8n.param" /data/local/tmp/yolov8n.param
"%ADB%" -s %SERIAL% push "%ROOT%\agent\resources\models\yolo\yolov8n.bin" /data/local/tmp/yolov8n.bin
"%ADB%" -s %SERIAL% shell "su -c 'chmod 755 /data/local/tmp/agent.bin'"
REM Detached (nohup): survives USB unplug / window close. Multi-endpoint + UDP discovery self-heals. Log: /data/local/tmp/agent.log
"%ADB%" -s %SERIAL% shell "su -c 'LD_LIBRARY_PATH=/data/local/tmp nohup /data/local/tmp/agent.bin -server %WSURLS% >/data/local/tmp/agent.log 2>&1 &'"
echo    agent(root) started in background, endpoints=%WSURLS%
:agent_done

echo [6/6] opening console...
timeout /t 2 >nul
start "" http://127.0.0.1:%PORT%/
echo.
echo ============================================
echo    done. console: http://127.0.0.1:%PORT%/
echo    device %SERIAL%  root=%ISROOT%   adb=tools\adb (bundled)
echo    to stop: close the Server and Agent windows
echo ============================================
pause
