@echo off
chcp 65001 >nul
setlocal
REM ================== 按需修改这几项 ==================
REM 你签名安装 WDA 时用的 runner bundleId(必填,go-ios 激活需要):
set "BUNDLE=com.you.WebDriverAgentRunner"
REM 多设备时填 UDID,单设备留空:
set "UDID="
REM 首次可填【已签名】ipa 路径先装一遍;已装过就留空:
set "IPA="
REM 拉起器:auto / go-ios / tidevice
set "TOOL=auto"
REM 本机转发端口(默认 8100):
set "PORT=8100"
REM ===================================================

powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0activate.ps1" -Bundle "%BUNDLE%" -Udid "%UDID%" -Ipa "%IPA%" -Tool "%TOOL%" -Port %PORT%

echo.
echo [activate] 结束。按任意键关闭窗口。
pause >nul
endlocal
