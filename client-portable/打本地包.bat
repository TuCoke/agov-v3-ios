@echo off
setlocal
REM Package the LOCAL build: SQLite server + console pinned to 127.0.0.1:9091.
REM Output goes to a SEPARATE folder: client-portable-local\ (never touches the online client-portable\).
REM Smart path: works whether this bat sits in client-portable\ or was copied into client-portable-local\.
set "PS=%~dp0build-portable.ps1"
if not exist "%PS%" set "PS=%~dp0..\client-portable\build-portable.ps1"
if not exist "%PS%" ( echo [X] build-portable.ps1 not found next to this bat nor in ..\client-portable\ & pause & exit /b 1 )
echo === Packing LOCAL build (SQLite, 127) -^> client-portable-local\ ===
powershell -NoProfile -ExecutionPolicy Bypass -File "%PS%" -Local -NoAgentBuild -NoApkBuild
echo.
pause
