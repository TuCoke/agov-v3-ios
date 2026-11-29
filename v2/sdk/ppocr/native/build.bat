@echo off
REM ===== Build libppocr.so (PP-OCRv5 on ncnn; opencv split modules, no java4) =====
REM Output -> agent\resources\libs\<abi>\libppocr.so (runtime .so, mirrors libyolo.so).
REM Reuses ncnn prebuilt from ..\..\yolo\native\ncnn\<abi>\ ; links opencv_java4 (already on device).
setlocal enableextensions
set "HERE=%~dp0"
if "%HERE:~-1%"=="\" set "HERE=%HERE:~0,-1%"
set "NDK=C:\Users\Public\android-ndk-r27c"
set "BIN=%NDK%\toolchains\llvm\prebuilt\windows-x86_64\bin"
set "OCVINC=C:\Users\Public\OpenCV-android-sdk\sdk\native\jni\include"
set "OUT=%HERE%\..\..\resources\libs"
set "NCNNROOT=%HERE%\..\..\yolo\native\ncnn"

if not exist "%BIN%\aarch64-linux-android21-clang++.cmd" ( echo [X] NDK not found at %NDK% & pause & exit /b 1 )

REM All Android ABIs. Each :build self-skips when its ncnn / OpenCV material is absent,
REM so armeabi-v7a stays a no-op until ncnn + OpenCV v7a are dropped in.
REM Keep this list in sync with the ABI table in client-portable\build-portable.ps1.
call :build arm64-v8a   aarch64-linux-android21-clang++.cmd
call :build armeabi-v7a armv7a-linux-androideabi21-clang++.cmd
call :build x86_64      x86_64-linux-android21-clang++.cmd
call :build x86         i686-linux-android21-clang++.cmd
echo done.
exit /b 0

REM ===== Why simpleomp instead of -fopenmp -static-openmp =====
REM LLVM libomp aborts under an APP uid: it fails to detect CPU affinity, then
REM __kmp_create_affinity_none_places asserts and calls abort(). Verified on a
REM Xiaomi 12S Pro / HyperOS on 2026-09-26 - ppocr_detect died every single time.
REM KMP_AFFINITY=disabled does NOT help: when affinity is deemed unavailable,
REM libomp forces the type to affinity_none and walks into that same assert.
REM The Go kernel never hit this because it runs as shell (uid 2000).
REM ncnn's own simpleomp.cpp implements the 13 symbols ncnn needs - no libomp.
:build
set "ABI=%~1"
set "CXX=%BIN%\%~2"
set "NCNN=%NCNNROOT%\%ABI%"
if not exist "%NCNN%\lib\libncnn.a" ( echo    [skip] %ABI%: no ncnn\%ABI%\lib\libncnn.a & exit /b 0 )
set "OCVLIB=%HERE%\..\..\opencv\%ABI%\lib"
if not exist "%OCVLIB%\libopencv_core.so" ( echo    [skip] %ABI%: no opencv_core.so in %OCVLIB% & exit /b 0 )
if not exist "%NCNN%\lib\libncnn.so" ( echo    [skip] %ABI%: no libncnn.so in %NCNN%\lib & exit /b 0 )
echo    building libppocr.so for %ABI% ...
call "%CXX%" -shared -fPIC -O2 -std=c++11 "%HERE%\ppocrv5.cpp" "%HERE%\ppocr_c.cpp" "%HERE%\simpleomp.cpp" -I"%NCNN%\include\ncnn" -I"%NCNN%\include" -I"%OCVINC%" -L"%OCVLIB%" -lopencv_core -lopencv_imgproc -lopencv_imgcodecs -L"%NCNN%\lib" -lncnn -llog -lm -landroid -o "%OUT%\%ABI%\libppocr.so"
if errorlevel 1 ( echo    [X] %ABI% build failed ) else ( echo    [OK] %ABI% -^> resources\libs\%ABI%\libppocr.so )
exit /b
