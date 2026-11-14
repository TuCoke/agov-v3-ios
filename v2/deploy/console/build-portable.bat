@echo off
REM ============================================================
REM  Build the Windows portable package (v2 sources).
REM  Output: v2\dist\AutoAgent...-portable-<ver>-win-x64\
REM  Also writes the zip next to that folder.
REM
REM  Usage:
REM    build-portable.bat                 full build (kernels + merged APK)
REM    build-portable.bat -SkipApk        reuse the merged APK already built
REM    build-portable.bat -SkipKernel     rebuild APK but reuse kernels
REM
REM  NOTE: keep this file ASCII-only. Chinese in .bat breaks under
REM  the default console code page and produces garbled commands.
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
echo.
echo [1/1] building portable package ...
powershell -NoProfile -ExecutionPolicy Bypass -File "%HERE%build-portable.ps1" %*
set "RC=%ERRORLEVEL%"

echo.
if not "%RC%"=="0" (
  echo [FAILED] exit code %RC% - see the output above.
  pause
  exit /b %RC%
)

echo [OK] done. Output folder:
echo   E:\Code\autogov1\v2\dist\AutoAgent...-portable-0.1.5-win-x64
echo.
echo Want to publish it to the site? run build-and-push.bat
pause
endlocal
