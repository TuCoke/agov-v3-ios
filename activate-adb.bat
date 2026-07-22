@echo off
setlocal enableextensions
REM ============================================================
REM  activate-adb: install AutoAgent APK + start it via adb with
REM  config baked in as intent extras -- NO manual tap in the app.
REM  Reduces the flow to ONE command. ASCII only.
REM
REM  Usage: activate-adb.bat [serial] [server] [token] [deviceId]
REM    serial   : adb serial (blank = first device)
REM    server   : ws url (default ws://127.0.0.1:9091/agent, also sets adb reverse)
REM    token    : server token (blank = none)
REM    deviceId : device name in console (blank = agent uses model)
REM  Examples:
REM    activate-adb.bat                                  (first dev, local via reverse)
REM    activate-adb.bat emulator-5554 "" "" emu          (local, name=emu)
REM    activate-adb.bat 63dfa249 wss://your-domain/agent YOUR_TOKEN redmi
REM ============================================================
set "ROOT=%~dp0"
if "%ROOT:~-1%"=="\" set "ROOT=%ROOT:~0,-1%"
REM adb: env AA_ADB wins (e.g. leidian/nox need their own adb to avoid version clashes),
REM else bundled tools\adb, else PATH adb.
set "ADB=%ROOT%\tools\adb\adb.exe"
if not exist "%ADB%" set "ADB=adb"
if defined AA_ADB set "ADB=%AA_ADB%"
set "APK=%ROOT%\AutoAgent\app\build\outputs\apk\debug\app-debug.apk"
set "PKG=com.autoagent"
if not exist "%APK%" ( echo [X] APK not found, run build-all.bat first & exit /b 1 )

set "SERIAL=%~1"
set "SERVER=%~2"
set "TOKEN=%~3"
set "DEVID=%~4"
if "%SERVER%"=="" set "SERVER=ws://127.0.0.1:9091/agent"
set "SFLAG="
if not "%SERIAL%"=="" set "SFLAG=-s %SERIAL%"

echo [1/5] install APK...
"%ADB%" %SFLAG% install -r "%APK%"
if errorlevel 1 (
  echo    plain install blocked, trying root pm install...
  "%ADB%" %SFLAG% push "%APK%" /data/local/tmp/aa.apk >nul
  "%ADB%" %SFLAG% shell "su -c 'pm install -r -g /data/local/tmp/aa.apk'"
)

echo [2/5] adb reverse (only when server is 127.0.0.1)...
echo %SERVER% | find "127.0.0.1" >nul && ( "%ADB%" %SFLAG% reverse tcp:9091 tcp:9091 & echo    reverse tcp:9091 set )

echo [3/5] detect root...
set "ISROOT=0"
"%ADB%" %SFLAG% shell "su -c id" 2>nul | find "uid=0" >nul && set "ISROOT=1"
if "%ISROOT%"=="1" (echo    rooted) else (echo    no root -- relying on exported service)

echo [4/5] start service with config (no tap)...
set "EX=--es server %SERVER%"
if not "%TOKEN%"=="" set "EX=%EX% --es token %TOKEN%"
if not "%DEVID%"=="" set "EX=%EX% --es deviceId %DEVID%"
if "%ISROOT%"=="1" (
  "%ADB%" %SFLAG% shell "su -c 'am start-foreground-service -n %PKG%/.AgentService %EX%'"
) else (
  "%ADB%" %SFLAG% shell "am start-foreground-service -n %PKG%/.AgentService %EX%"
)

echo [5/5] wait then show agent log tail...
REM ping instead of timeout: timeout fails ("Input redirection not supported") when stdin is redirected.
ping -n 6 127.0.0.1 >nul
if "%ISROOT%"=="1" (
  "%ADB%" %SFLAG% shell "su -c 'tail -n 10 /data/local/tmp/agent.log'"
) else (
  "%ADB%" %SFLAG% shell "tail -n 10 /data/local/tmp/agent.log"
)
echo.
echo === activation sent. Check console: device should come online. ===
endlocal
