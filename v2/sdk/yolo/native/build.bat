@echo off
REM ===== Build our own libyolo.so (ncnn statically bundled) for all Android ABIs =====
REM Output -> agent\resources\libs\<abi>\libyolo.so  (runtime .so, mirrors AutoGo layout)
REM Needs: Android NDK (clang++), and ncnn prebuilt under native\ncnn\<abi>\ (headers + libncnn.a)
setlocal enableextensions
set "HERE=%~dp0"
if "%HERE:~-1%"=="\" set "HERE=%HERE:~0,-1%"
set "NDK=C:\Users\Public\android-ndk-r27c"
set "BIN=%NDK%\toolchains\llvm\prebuilt\windows-x86_64\bin"
set "OUT=%HERE%\..\..\resources\libs"

if not exist "%BIN%\aarch64-linux-android21-clang++.cmd" ( echo [X] NDK not found at %NDK% & pause & exit /b 1 )

REM All Android ABIs. :build self-skips an ABI whose ncnn prebuilt is absent,
REM so armeabi-v7a is a no-op until ncnn v7a is dropped in.
call :build arm64-v8a   aarch64-linux-android21-clang++.cmd
call :build armeabi-v7a armv7a-linux-androideabi21-clang++.cmd
call :build x86_64      x86_64-linux-android21-clang++.cmd
call :build x86         i686-linux-android21-clang++.cmd
echo done.
exit /b 0

:build
set "ABI=%~1"
set "CXX=%BIN%\%~2"
set "NCNN=%HERE%\ncnn\%ABI%"
if not exist "%NCNN%\lib\libncnn.a" ( echo    [skip] %ABI%: no ncnn\%ABI%\lib\libncnn.a & exit /b 0 )
echo    building libyolo.so for %ABI% ...
call "%CXX%" -shared -fPIC -O2 -std=c++11 -fopenmp -static-openmp "%HERE%\yolo.cpp" -I"%NCNN%\include\ncnn" -I"%NCNN%\include" -Wl,--whole-archive "%NCNN%\lib\libncnn.a" -Wl,--no-whole-archive -llog -lm -landroid -ljnigraphics -o "%OUT%\%ABI%\libyolo.so"
if errorlevel 1 ( echo    [X] %ABI% build failed ) else ( echo    [OK] %ABI% -^> resources\libs\%ABI%\libyolo.so )
exit /b
