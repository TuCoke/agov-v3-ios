@echo off
setlocal enableextensions
REM Build utils.dex from Utils.java (javac + jar + d8). ASCII only.
REM utils = the on-device Java framework bridge (shell uid, run by app_process):
REM   injectInputEvent / UiAutomation control-tree / clipboard / text ... (things Go can't call).
REM Hidden APIs are reached via reflection, so compiling against public android.jar is enough.
set "HERE=%~dp0"
if "%HERE:~-1%"=="\" set "HERE=%HERE:~0,-1%"
set "SDK=C:\Users\Public\android-sdk"
set "AJAR=%SDK%\platforms\android-34\android.jar"
set "D8=%SDK%\build-tools\35.0.0\d8.bat"
set "JDK=C:\Users\Public\jdk17"
REM d8.bat finds java via JAVA_HOME; must be JDK11+ (system PATH java may be 8 -> class version 55 error)
set "JAVA_HOME=%JDK%"
set "PATH=%JDK%\bin;%PATH%"

if not exist "%AJAR%" ( echo [X] android.jar missing & exit /b 1 )
if not exist "%D8%" ( echo [X] d8 missing & exit /b 1 )
if not exist "%HERE%\Utils.java" ( echo [X] Utils.java missing & exit /b 1 )

rmdir /s /q "%HERE%\classes" 2>nul
mkdir "%HERE%\classes"

echo [1/3] javac...
REM Compile every .java here, not just Utils.java -- the bridge is more than one file now
REM (VideoEncoder.java = virtual display + MediaCodec screen mirroring).
REM javac does NOT expand wildcards on Windows (cmd does not either, for quoted args),
REM so feed it an @argfile listing the sources. Adding a .java file needs no edit here.
pushd "%HERE%"
dir /b *.java > sources.txt
"%JDK%\bin\javac.exe" -encoding UTF-8 -source 8 -target 8 -nowarn -classpath "%AJAR%;%HERE%\rhino.jar" -d "%HERE%\classes" @sources.txt
set "JRC=%errorlevel%"
del sources.txt 2>nul
popd
if not "%JRC%"=="0" ( echo [X] javac failed & exit /b 1 )
if errorlevel 1 ( echo [X] javac failed & exit /b 1 )

echo [2/3] jar + d8 -> classes.dex (jar covers inner classes)...
  "%JDK%\bin\jar.exe" cf "%HERE%\utils_classes.jar" -C "%HERE%\classes" .
if errorlevel 1 ( echo [X] jar failed & exit /b 1 )
call "%D8%" --min-api 24 --lib "%AJAR%" --output "%HERE%" "%HERE%\utils_classes.jar" "%HERE%\rhino.jar"
if errorlevel 1 ( echo [X] d8 failed & exit /b 1 )

echo [3/3] place as agent\resources\utils.dex...
copy /y "%HERE%\classes.dex" "%HERE%\..\script\internal\bridge\utils.dex" >nul
if errorlevel 1 ( echo [X] script sdk dex copy failed & exit /b 1 )
move /y "%HERE%\classes.dex" "%HERE%\..\resources\utils.dex" >nul
del "%HERE%\utils_classes.jar" 2>nul
rmdir /s /q "%HERE%\classes" 2>nul
echo done: agent\resources\utils.dex
