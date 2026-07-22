@echo off
setlocal enableextensions
REM ============================================================
REM  build-all: rebuild BOTH agents (arm64 + x86) via NDK+OpenCV,
REM  sync into APK assets, then repackage the AutoAgent APK.
REM  One command replaces the manual multi-step flow. ASCII only.
REM  Usage:  build-all.bat            (build agents + APK)
REM          build-all.bat noapk      (agents only, skip APK)
REM ============================================================
set "ROOT=%~dp0"
if "%ROOT:~-1%"=="\" set "ROOT=%ROOT:~0,-1%"

set "GO=C:\Program Files\Go\bin\go.exe"
if not exist "%GO%" for /f "delims=" %%g in ('where go 2^>nul') do set "GO=%%g"
if not exist "%GO%" ( echo [X] Go not found & exit /b 1 )

set "NDK=C:\Users\Public\android-ndk-r27c"
set "OCVW=C:\Users\Public\OpenCV-android-sdk\sdk\native"
set "TC=%NDK%\toolchains\llvm\prebuilt\windows-x86_64\bin"
set "OCV=%OCVW:\=/%"
set "YROOT=%ROOT:\=/%/agent/resources/libs"
if not exist "%TC%\aarch64-linux-android21-clang.cmd" ( echo [X] NDK not found at %NDK% & exit /b 1 )

echo === [1/4] build arm64 agent (agent.bin) ===
set "CC=%TC%\aarch64-linux-android21-clang.cmd"
set "CXX=%TC%\aarch64-linux-android21-clang++.cmd"
set "CGO_ENABLED=1"
set "GOOS=android"
set "GOARCH=arm64"
set "CGO_CPPFLAGS=-I%OCV%/jni/include"
set "CGO_CXXFLAGS=-I%OCV%/jni/include -std=c++11"
set "CGO_LDFLAGS=-L%OCV%/libs/arm64-v8a -lopencv_java4 -L%YROOT%/arm64-v8a -lyolo -llog"
pushd "%ROOT%\agent"
"%GO%" build -o agent.bin .
if errorlevel 1 ( popd & echo [X] arm64 build failed & exit /b 1 )
popd

echo === [2/4] build x86 agent (agent-386.bin) ===
set "CC=%TC%\i686-linux-android21-clang.cmd"
set "CXX=%TC%\i686-linux-android21-clang++.cmd"
set "GOARCH=386"
set "CGO_LDFLAGS=-L%OCV%/libs/x86 -lopencv_java4 -L%YROOT%/x86 -lyolo -llog"
pushd "%ROOT%\agent"
"%GO%" build -o agent-386.bin .
if errorlevel 1 ( popd & echo [X] x86 build failed & exit /b 1 )
popd

set "CC="
set "CXX="
set "CGO_ENABLED="
set "GOOS="
set "GOARCH="
set "CGO_CPPFLAGS="
set "CGO_CXXFLAGS="
set "CGO_LDFLAGS="

echo === [3/4] sync assets into APK ===
call "%ROOT%\AutoAgent\sync-assets.bat"

if /i "%~1"=="noapk" ( echo (skip APK) & echo. & echo === DONE (agents only) === & endlocal & exit /b 0 )

echo === [4/4] repackage APK (gradle assembleDebug) ===
set "JAVA_HOME=C:\Users\Public\jdk17"
set "ANDROID_HOME=C:\Users\Public\android-sdk"
pushd "%ROOT%\AutoAgent"
call "%ROOT%\AutoAgent\gradlew.bat" assembleDebug
if errorlevel 1 ( popd & echo [X] APK build failed & exit /b 1 )
popd

echo.
echo === DONE ===
echo APK: %ROOT%\AutoAgent\app\build\outputs\apk\debug\app-debug.apk
echo Next: activate-adb.bat  (install + start, no manual tap)
endlocal
