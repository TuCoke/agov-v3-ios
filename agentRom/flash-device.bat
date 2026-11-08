@echo off
chcp 65001 >nul
setlocal
cd /d "%~dp0"

echo ============================================================
echo   Gomaton 模块烧录（新设备一次装好）
echo ============================================================
echo.
echo   直接回车 = 用默认参数烧录当前唯一连接的那台设备
echo   也可以把参数接在后面，例如：
echo     flash-device.bat -Serial 286a593b9805
echo     flash-device.bat -Token 你的32位token
echo     flash-device.bat -Check            (只体检不安装)
echo     flash-device.bat -ResetFence       (清旧写栅栏后再装)
echo.

powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0flash-device.ps1" %*

echo.
echo ============================================================
echo   结束。按任意键关闭窗口。
echo ============================================================
pause >nul
endlocal
