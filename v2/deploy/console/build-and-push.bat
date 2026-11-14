@echo off
REM ============================================================
REM  Build + publish the Windows portable package.
REM    1) build-portable.ps1  -> dist folder + zip
REM    2) push-portable.ps1   -> upload to /exeApk/ + update downloads.json
REM
REM  Usage:
REM    build-and-push.bat                  full build, then publish
REM    build-and-push.bat -SkipApk         reuse merged APK, then publish
REM    build-and-push.bat -SkipBuild       publish the latest zip only
REM
REM  SSH: uses %USERPROFILE%\.ssh\agov_vm by default (scp will ask for the
REM  passphrase once). For unattended runs set AGOV_PUSH_PYTHON and
REM  AGOV_SSH_PASSPHRASE in the environment.
REM
REM  NOTE: keep this file ASCII-only.
REM ============================================================
setlocal
chcp 65001 >nul

set "JAVA_HOME=C:\Users\Public\jdk17"
set "ANDROID_SDK_ROOT=D:\Program Files\AS_SDK"
set "ANDROID_HOME=D:\Program Files\AS_SDK"
set "ANDROID_NDK_HOME=C:\Users\Public\android-ndk-r27c"
set "OPENCV_ANDROID_HOME=C:\Users\Public\OpenCV-android-sdk"
set "PATH=C:\Program Files\Go\bin;D:\Program Files\nodejs;%JAVA_HOME%\bin;%PATH%"

set "HERE=%~dp0"
set "SKIPBUILD="
set "BUILDARGS="
for %%A in (%*) do (
  if /I "%%A"=="-SkipBuild" (set "SKIPBUILD=1") else (set "BUILDARGS=%BUILDARGS% %%A")
)

if not defined SKIPBUILD (
  echo.
  echo [1/2] building portable package ...
  powershell -NoProfile -ExecutionPolicy Bypass -File "%HERE%build-portable.ps1" %BUILDARGS%
  if errorlevel 1 (
    echo [FAILED] build failed - aborting, nothing was published.
    pause
    exit /b 1
  )
) else (
  echo.
  echo [1/2] skipped build ^(-SkipBuild^)
)

echo.
echo [2/2] publishing to the download center ...
powershell -NoProfile -ExecutionPolicy Bypass -File "%HERE%push-portable.ps1"
if errorlevel 1 (
  echo [FAILED] publish failed - see the output above.
  pause
  exit /b 1
)

echo.
echo [OK] build + publish finished.
pause
endlocal
