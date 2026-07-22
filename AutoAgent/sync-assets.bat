@echo off
REM Copy agent binaries + libs + models from ..\agent into app assets.
REM assets are gitignored (big), so run this after cloning / after rebuilding agent.
setlocal
set "HERE=%~dp0"
set "A=%HERE%..\agent"
set "AS=%HERE%app\src\main\assets"
mkdir "%AS%\arm64-v8a" 2>nul
mkdir "%AS%\x86" 2>nul
mkdir "%AS%\models" 2>nul

echo [arm64-v8a]
copy /y "%A%\agent.bin" "%AS%\arm64-v8a\agent.bin" >nul
copy /y "%A%\resources\libs\arm64-v8a\libc++_shared.so" "%AS%\arm64-v8a\" >nul
copy /y "%A%\resources\libs\arm64-v8a\libopencv_java4.so" "%AS%\arm64-v8a\" >nul
copy /y "%A%\resources\libs\arm64-v8a\libyolo.so" "%AS%\arm64-v8a\" >nul

echo [x86]  (agent-386.bin -^> agent.bin)
copy /y "%A%\agent-386.bin" "%AS%\x86\agent.bin" >nul
copy /y "%A%\resources\libs\x86\libc++_shared.so" "%AS%\x86\" >nul
copy /y "%A%\resources\libs\x86\libopencv_java4.so" "%AS%\x86\" >nul
copy /y "%A%\resources\libs\x86\libyolo.so" "%AS%\x86\" >nul

echo [models]
copy /y "%A%\resources\models\yolo\yolov8n.bin" "%AS%\models\" >nul
copy /y "%A%\resources\models\yolo\yolov8n.param" "%AS%\models\" >nul

echo [utils.dex]  (Java framework bridge: injectInputEvent/...)
if exist "%A%\resources\utils.dex" copy /y "%A%\resources\utils.dex" "%AS%\utils.dex" >nul

echo done. assets ready under app\src\main\assets
