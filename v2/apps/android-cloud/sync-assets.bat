@echo off
REM ===== Copy agent kernels + libs + models from ..\agent into the APK's assets =====
REM assets are gitignored (big), so run this after cloning / after rebuilding agent.
REM
REM Usage:
REM   sync-assets.bat                          all four ABIs (default)
REM   sync-assets.bat arm64-v8a x86_64 x86     only these
REM   sync-assets.bat arm64-v8a                real phones only -> ~34MB APK
REM
REM [WHY this takes an ABI list] The APK is what the desktop installer actually
REM `adb install`s onto every phone, and the APK's own deploy paths read the kernel
REM straight out of these assets:
REM   - AgentDeployer   (root: boot-time autostart)
REM   - Assets.prepare  (no-root / no-PC activation)
REM An abi missing here means those two paths have no kernel on that device -- while
REM the same package's payload\agent\ DOES carry it, so the desktop flash still works
REM and only autostart-after-reboot quietly does not. That split is the bug this
REM parameter removes: ONE abi policy, chosen in build-portable.ps1 (-Abis / -NoX86),
REM applied to both the loose kernels in payload AND the ones inside the APK.
REM
REM Everything goes to app\src\main\assets so the RELEASE apk carries it. There is no
REM main/debug split any more -- it made the release apk arm64-only no matter what the
REM rest of the package shipped.
REM
REM Size, measured 2026-08-18: arm64 only = 34.4MB APK; arm64+x86_64+x86 = 102.9MB.
REM Shrinking it is a SEPARATE job (see docs/memory apk-size-hotupdate: move assets out
REM of the APK, download on demand). Do not shrink it by dropping abis -- that breaks
REM devices instead of the download.
REM
REM Keep the abi names in sync with:
REM   payload.rs ABI_TABLE            (runtime: which bin name per abi)
REM   build-portable.ps1 $AbiTable    (packaging: which abis to build)
REM   aa.bat :goagent / :pickabi
setlocal enableextensions
set "HERE=%~dp0"
set "A=%HERE%..\..\device\android"
set "KERNELS=%HERE%..\..\dist"
set "AS=%HERE%app\src\main\assets"
set "ASD=%HERE%app\src\debug\assets"

REM No args -> all four. armeabi-v7a self-skips while its ncnn/OpenCV prebuilts are absent.
set "ABIS=%*"
if not defined ABIS set "ABIS=arm64-v8a armeabi-v7a x86_64 x86"
echo [abis] %ABIS%

REM Drop every abi dir NOT in this run's list, from BOTH source sets.
REM Without this, going from a full build to -NoX86 would leave the previous run's x86
REM assets inside the APK -- a 70MB stowaway in a package whose own manifest says it
REM has no x86. The debug set is swept too: x86 lived there for a while, and a leftover
REM there still merges into debug builds.
for %%E in (arm64-v8a armeabi-v7a x86_64 x86) do call :prune %%E
mkdir "%AS%" 2>nul

for %%B in (%ABIS%) do call :abi %%B

echo [models]
mkdir "%AS%\models" 2>nul
copy /y "%A%\resources\models\yolo\yolov8n.bin" "%AS%\models\" >nul
copy /y "%A%\resources\models\yolo\yolov8n.param" "%AS%\models\" >nul
echo [ocr models]  (det/rec -^> ocr_det/ocr_rec, names agent expects)
copy /y "%A%\resources\models\ocr\det.bin" "%AS%\models\ocr_det.bin" >nul
copy /y "%A%\resources\models\ocr\det.param" "%AS%\models\ocr_det.param" >nul
copy /y "%A%\resources\models\ocr\rec.bin" "%AS%\models\ocr_rec.bin" >nul
copy /y "%A%\resources\models\ocr\rec.param" "%AS%\models\ocr_rec.param" >nul

echo [utils.dex]  (Java framework bridge: injectInputEvent/...)
if exist "%A%\resources\utils.dex" copy /y "%A%\resources\utils.dex" "%AS%\utils.dex" >nul

echo done. assets under %AS%
exit /b 0

REM :prune <abi> -- remove this abi from both source sets unless it is in %ABIS%
:prune
echo %ABIS% | find "%~1" >nul && exit /b 0
if exist "%AS%\%~1" rd /s /q "%AS%\%~1"
if exist "%ASD%\%~1" rd /s /q "%ASD%\%~1"
exit /b 0

REM :abi <abi>
REM Lays one architecture's kernel + 4 so into assets\<abi>\. The kernel is always
REM stored as agent.bin regardless of its source name -- Assets/AgentDeployer read
REM "<abi>/agent.bin", so the arch is the directory, not the filename.
REM Skips the whole abi when its material is absent (armeabi-v7a has no ncnn/OpenCV
REM prebuilt yet), because a HALF-laid abi is worse than a missing one: the app would
REM find agent.bin, start deploying, and die on the missing so.
:abi
set "_ABI=%~1"
set "_BIN="
if "%_ABI%"=="arm64-v8a"   set "_BIN=agent-arm64.bin"
if "%_ABI%"=="armeabi-v7a" set "_BIN=agent-arm.bin"
if "%_ABI%"=="x86_64"      set "_BIN=agent-amd64.bin"
if "%_ABI%"=="x86"         set "_BIN=agent-386.bin"
if not defined _BIN ( echo    [skip] %_ABI%: unknown abi name & exit /b 0 )
set "DST=%AS%\%_ABI%"
set "SRC=%A%\resources\libs\%_ABI%"
if not exist "%KERNELS%\%_BIN%" ( echo    [skip] %_ABI%: no %_BIN% & exit /b 0 )
if not exist "%SRC%\libppocr.so" ( echo    [skip] %_ABI%: no resources\libs\%_ABI%\libppocr.so & exit /b 0 )
echo [%_ABI%]  (%_BIN% -^> agent.bin)
mkdir "%DST%" 2>nul
REM Drop stray real *.so left by older versions of this script: we ship *.so.bin now,
REM and having both would double this abi's weight in the APK.
del /q "%DST%\*.so" 2>nul
copy /y "%KERNELS%\%_BIN%" "%DST%\agent.bin" >nul
REM .so are stored as .so.bin on purpose: AGP force-disables compression for the .so
REM suffix (a 22MB libopencv would go in verbatim). Changing the suffix dodges that
REM special case and saves ~40%; Assets/AgentDeployer restore the real libX.so name on
REM the device, so loading is unchanged.
REM All four are required -- AgentDeployer.LIBS copies every one of them for every abi,
REM so a single missing file makes on-device deploy fail with IOException.
for %%L in (libc++_shared.so libopencv_java4.so libyolo.so libppocr.so) do (
  copy /y "%SRC%\%%L" "%DST%\%%L.bin" >nul || echo    [X] %_ABI%: missing %%L
)
exit /b 0
