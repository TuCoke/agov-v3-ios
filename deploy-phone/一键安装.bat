@echo off
REM 强制切到 GBK(936) —— 必须在任何中文输出之前。
REM 本文件是 GBK 编码保存的,而 Windows 11 只要开了
REM "Beta:使用 Unicode UTF-8 提供全球语言支持",cmd 的默认代码页就是 65001,
REM 于是整屏中文变乱码(实测踩到)。别以为"中文系统就一定是 936"。
chcp 936 >nul 2>&1
setlocal enableextensions
title AutoAgent 一键安装

REM ============================================================
REM  给拿到手机的人用的一键安装:装 App + 写配置 + 部署内核 + 启动。
REM
REM  和 activate.bat 的区别:那个是给自己人用的(不装 App、地址靠猜局域网 IP、
REM  没有 token)。这个是给别人用的,所以每一步失败都要说人话,而不是抛一行英文。
REM
REM  也可以带参数跑(自动化/重装用):  一键安装.bat <地址> <token>
REM ============================================================

REM 公网服务器地址。换服务器只改这一行。
set "PUBLIC_SRV=frpc.api-y.cn"

set "ROOT=%~dp0"
if "%ROOT:~-1%"=="\" set "ROOT=%ROOT:~0,-1%"
set "ADB=%ROOT%\tools\adb\adb.exe"
set "APK=%ROOT%\app.apk"
set "T=/data/local/tmp"

cls
echo ================================================================
echo                     AutoAgent  一键安装
echo ================================================================
echo.

REM ---------------- 1/5 检查安装包 ----------------
echo [1/5] 检查安装包...
if not exist "%ADB%" (
  echo    [失败] 找不到 tools\adb\adb.exe
  echo           安装包不完整,请重新下载整个压缩包再解压。
  goto :fail
)
if not exist "%APK%" (
  echo    [失败] 找不到 app.apk
  echo           安装包不完整,请重新下载整个压缩包再解压。
  goto :fail
)
echo    完整。
echo.

REM ---------------- 2/5 选服务端 + token ----------------
set "SRV=%~1"
set "TOKEN=%~2"
if defined SRV goto :havesrv

REM 自动检测本机局域网 IP,给"连本地"这个选项当默认值。
REM 这里的 for/f 用单引号是安全的:ipconfig 是裸命令,没有带引号的路径。
REM
REM 【不能直接取第一个 IPv4】:那台机器上第一个往往是虚拟网卡 ——
REM 198.18.x(Clash/TUN 代理)、172.17~20.x(Docker/WSL)、192.168.56.x(VirtualBox)。
REM 实测取到过 198.18.0.1,手机连它必然连不上。所以按真实局域网网段优先找:
REM 先 192.168.,再 10.,都没有才退回第一个。
set "LANIP="
for /f "tokens=2 delims=:" %%i in ('ipconfig ^| findstr /c:"IPv4" ^| findstr /c:"192.168."') do if not defined LANIP set "LANIP=%%i"
if not defined LANIP for /f "tokens=2 delims=:" %%i in ('ipconfig ^| findstr /c:"IPv4" ^| findstr /r /c:" 10\."') do if not defined LANIP set "LANIP=%%i"
set "LANIP=%LANIP: =%"

echo [2/5] 要把这台手机连到哪里?
echo.
echo      1^) 公网服务器      %PUBLIC_SRV%
echo         走互联网,装完拔线也能用,在哪都能连 ^(推荐^)
echo.
if defined LANIP (
  echo      2^) 本机/局域网     %LANIP%:9091
  echo         手机必须和这台电脑连同一个 WiFi
) else (
  echo      2^) 本机/局域网     ^(没检测到局域网 IP,选它需要手动填^)
)
echo.
echo      3^) 手动输入其它地址
echo.
set "CHOICE="
set /p "CHOICE=    请输入 1 / 2 / 3 后回车: "

if "%CHOICE%"=="1" set "SRV=%PUBLIC_SRV%"
if "%CHOICE%"=="2" set "SRV=%LANIP%:9091"
if "%CHOICE%"=="3" set /p "SRV=    请输入服务端地址: "
if not defined SRV (
  echo.
  echo    [失败] 没有选择服务端,装了也连不上任何地方。
  goto :fail
)
if "%SRV%"==":9091" (
  echo.
  echo    [失败] 没检测到局域网 IP,请改选 3 手动输入。
  goto :fail
)

:havesrv
if defined TOKEN goto :havetoken
echo.
echo    Token 在网页控制台里复制,是一长串字符。
echo    在这个窗口里【点右键】就能粘贴。
set /p "TOKEN=    请粘贴 Token: "
:havetoken
if not defined TOKEN (
  echo    [失败] 没填 Token,服务端不知道这台手机是谁的。
  goto :fail
)

REM 把地址整理成 agent 要的 ws 地址:
REM   已经带协议的  -> 原样用
REM   带端口的      -> 局域网,用 ws
REM   不带端口的    -> 公网域名,用 wss(公网基本都在 https 后面)
REM
REM 用 goto 分支而不是 if(...)else(...):括号块里套管道再判 errorlevel
REM 是 bat 最经典的翻车写法(整块先展开,errorlevel 读到的常常是上一条命令的)。
set "WSURL="
echo %SRV% | findstr /i "://" >nul
if not errorlevel 1 goto :url_raw
echo %SRV% | findstr ":" >nul
if not errorlevel 1 goto :url_lan
set "WSURL=wss://%SRV%/agent"
goto :url_ok
:url_raw
set "WSURL=%SRV%"
goto :url_ok
:url_lan
set "WSURL=ws://%SRV%/agent"
:url_ok
REM 顺手推出 HTTP 地址,最后一步验证设备有没有真的上线要用
set "APIBASE=%WSURL:wss://=https://%"
set "APIBASE=%APIBASE:ws://=http://%"
set "APIBASE=%APIBASE:/agent=%"
echo.
echo    将连接到: %WSURL%

REM 装之前先拿这张 token 问服务端"我是谁",把账号名摆出来让人确认。
REM
REM 【这一步不能省】:token 填错不会报错,只会把手机装进【别人的账号】,
REM 然后在自己的控制台里死活看不到它。实测踩过 —— 网页上的「免费试用」
REM 每点一次就发一个【全新账号】,前后两次领的 token 是两个互不可见的租户,
REM 而设备一旦登记就不会跟着新 token 改主人(防的是别人把你的设备划走)。
where curl >nul 2>&1
if errorlevel 1 goto :whodone
set "WHOF=%TEMP%\autoagent_me.json"
set "CODEF=%TEMP%\autoagent_code.txt"
curl -s -o "%WHOF%" -w "%%{http_code}" -m 10 -H "Authorization: Bearer %TOKEN%" "%APIBASE%/api/me" >"%CODEF%" 2>nul
set "CODE="
set /p CODE=<"%CODEF%"
if "%CODE%"=="401" (
  echo.
  echo    [失败] 服务端不认这个 Token。
  echo           可能是复制时漏了字符,或者它已经过期^(试用只有 1 小时^)。
  goto :fail
)
if not "%CODE%"=="200" goto :whodone
echo.
echo    这张 Token 属于:
REM 服务端返回的 JSON 是 UTF-8,而整个窗口跑在 GBK(936) 下 ——
REM 直接 type 会把里面的中文显示成乱码(实测)。临时切到 65001 打这一段,
REM 打完【立刻切回】:切晚了脚本自己的 GBK 中文就该乱了。
chcp 65001 >nul 2>&1
type "%WHOF%"
chcp 936 >nul 2>&1
echo.
echo    请确认这就是你【网页控制台里登录的同一个账号】——
echo    不是的话手机会装进另一个账号,你在控制台里将看不到它。
echo.
set "OKGO="
set /p "OKGO=    确认无误请输入 y 回车(输入别的则退出): "
if /i not "%OKGO%"=="y" (
  echo    已取消。
  goto :fail
)
:whodone
echo.

REM ---------------- 3/5 等手机 ----------------
echo [3/5] 连接手机...
"%ADB%" start-server >nul 2>&1
set /a TRIES=0

:waitdev
set "SERIAL="
set "STATE="
REM usebackq + 反引号,不是单引号:单引号形式下,带引号的可执行文件路径
REM 会被 cmd 当成路径的一部分去解析,报"文件名、目录名或卷标语法不正确"(踩过)。
REM skip=1 跳过表头那行,省掉一层 findstr 管道 —— 管道在 for/f 里又是一个转义雷区。
for /f "usebackq skip=1 tokens=1,2" %%a in (`"%ADB%" devices 2^>nul`) do (
  if not defined SERIAL if not "%%b"=="" (
    set "SERIAL=%%a"
    set "STATE=%%b"
  )
)

if "%STATE%"=="device" goto :devready

if "%STATE%"=="unauthorized" (
  echo    [请看手机屏幕] 手机上弹出了 "允许 USB 调试吗?"
  echo                   勾选 "一律允许",再点 "允许"。
  goto :retry
)
if "%STATE%"=="offline" (
  echo    [连接异常] 请把数据线拔下来重新插一次。
  goto :retry
)

echo    等待手机... 请确认:
echo      1. 数据线已插好 ^(有些线只能充电,不能传数据,换一根试试^)
echo      2. 手机上已打开 "USB 调试"
echo         设置 - 关于本机 - 连点"版本号"7次 - 返回 - 开发者选项 - USB调试

:retry
set /a TRIES+=1
if %TRIES% GTR 150 (
  echo.
  echo    [放弃] 等了 5 分钟还是没连上手机。
  goto :fail
)
ping -n 3 127.0.0.1 >nul
goto :waitdev

:devready
set "ABI="
for /f "usebackq delims=" %%a in (`"%ADB%" -s %SERIAL% shell getprop ro.product.cpu.abi 2^>nul`) do set "ABI=%%a"
set "ABI=%ABI: =%"
set "MODEL="
for /f "usebackq delims=" %%a in (`"%ADB%" -s %SERIAL% shell getprop ro.product.model 2^>nul`) do set "MODEL=%%a"
echo    已连接: %MODEL%  ^(%SERIAL%, %ABI%^)

REM 挑内核架构。【按设备的 abilist 找,别只看主 ABI】——
REM 主 ABI 是设备"最想用"的那个,而它列表里往往还有别的能跑的:x86_64 的模拟器
REM 列表里有 x86,arm64 手机列表里有 armeabi-v7a。只认主 ABI 的话,包里没带主 ABI
REM 的机器会被判成"不支持",而它其实完全跑得起来(32 位程序在 64 位上照跑,实测过)。
REM 顺序由设备给,我们只挑第一个包里有的 —— 和控制台那边(payload.rs)同一条规矩。
set "ABILIST="
for /f "usebackq delims=" %%a in (`"%ADB%" -s %SERIAL% shell getprop ro.product.cpu.abilist 2^>nul`) do set "ABILIST=%%a"
set "ABILIST=%ABILIST: =%"
if not defined ABILIST set "ABILIST=%ABI%"
set "BIN=" & set "LIBS=" & set "KABI="
for %%a in (%ABILIST%) do call :pickabi %%a
if not defined BIN (
  echo    [失败] 这个安装包没有能在这台机器上跑的内核。
  echo           它支持: %ABILIST%
  echo           包里带的架构见 agent\ 目录;请找发给你的人要完整版。
  goto :fail
)
echo    使用内核架构: %KABI%


REM 填了 127.0.0.1 的话手机根本没法连到电脑,除非借 adb 端口转发。
REM 自动建上,省得人对着"装完了却不在线"发懵。注意:拔线即失效。
echo %SRV% | findstr /c:"127.0.0.1" >nul
if errorlevel 1 goto :nofwd
"%ADB%" -s %SERIAL% reverse tcp:9091 tcp:9091 >nul 2>&1
echo    已建立 USB 端口转发 ^(127.0.0.1 专用;拔线后失效^)
:nofwd
echo.

REM ---------------- 4/5 装 App + 写配置 ----------------
echo [4/5] 安装 App 并写入配置...
"%ADB%" -s %SERIAL% install -r "%APK%" >"%TEMP%\autoagent_install.log" 2>&1
if errorlevel 1 (
  findstr /i "INSTALL_FAILED_USER_RESTRICTED" "%TEMP%\autoagent_install.log" >nul
  if not errorlevel 1 (
    echo    [被拦截] 手机拦下了 USB 安装 ^(小米/红米常见^)。
    echo             请在手机上打开: 设置 - 更多设置 - 开发者选项 - "USB安装"
    echo             打开后回到这里按任意键重试。
    pause >nul
    "%ADB%" -s %SERIAL% install -r "%APK%" >"%TEMP%\autoagent_install.log" 2>&1
  )
)
if errorlevel 1 (
  echo    [失败] App 安装失败。详细信息:
  type "%TEMP%\autoagent_install.log"
  goto :fail
)
echo    App 已安装。

REM 把地址和 token 用启动参数灌进 App(MIUI 上只有 Activity 这条路可靠)。
REM 这里【不带 start】:agent 由下一步的 adb 拉起,免 root 也能跑;
REM App 里配置好只是为了用户能看日志、重启、开机自启。
"%ADB%" -s %SERIAL% shell am start -n com.autoagent/.MainActivity --es server "%WSURL%" --es token "%TOKEN%" >nul 2>&1
echo    配置已写入 App。
echo.

REM ---------------- 5/5 部署内核并启动 ----------------
echo [5/5] 部署内核并启动 ^(约 20 秒^)...
"%ADB%" -s %SERIAL% push "%BIN%" %T%/agent.bin >nul 2>&1
"%ADB%" -s %SERIAL% push "%LIBS%\libyolo.so" %T%/libyolo.so >nul 2>&1
"%ADB%" -s %SERIAL% push "%LIBS%\libopencv_java4.so" %T%/libopencv_java4.so >nul 2>&1
"%ADB%" -s %SERIAL% push "%LIBS%\libc++_shared.so" %T%/libc++_shared.so >nul 2>&1
"%ADB%" -s %SERIAL% push "%LIBS%\libppocr.so" %T%/libppocr.so >nul 2>&1
"%ADB%" -s %SERIAL% push "%ROOT%\agent\resources\models\yolo\yolov8n.param" %T%/yolov8n.param >nul 2>&1
"%ADB%" -s %SERIAL% push "%ROOT%\agent\resources\models\yolo\yolov8n.bin" %T%/yolov8n.bin >nul 2>&1
"%ADB%" -s %SERIAL% push "%ROOT%\agent\resources\models\ocr\det.param" %T%/ocr_det.param >nul 2>&1
"%ADB%" -s %SERIAL% push "%ROOT%\agent\resources\models\ocr\det.bin" %T%/ocr_det.bin >nul 2>&1
"%ADB%" -s %SERIAL% push "%ROOT%\agent\resources\models\ocr\rec.param" %T%/ocr_rec.param >nul 2>&1
"%ADB%" -s %SERIAL% push "%ROOT%\agent\resources\models\ocr\rec.bin" %T%/ocr_rec.bin >nul 2>&1
"%ADB%" -s %SERIAL% shell "chmod 755 %T%/agent.bin"
REM ADBKeyBoard:自动化中文输入法(顽固框 setText 塞不进时靠它,走 commitText 触发联想)。
REM 必须在设备上 pm install,不能 adb install —— MIUI/HyperOS 拦 adb 发起的安装
REM (INSTALL_FAILED_USER_RESTRICTED);设备内 pm install -i com.android.shell 可绕过,A14 实测通。
REM 只装 + enable,【不设默认】—— 它没可见键盘,设成默认人就打不了字了(养号机要人登录/验证码)。
REM agent 用时临时切过去、用完切回(见 motion/ime.go)。缺失或装失败,输入自动退回桥,不影响别的。
set "ADBKB=%ROOT%\ADBKeyboard.apk"
if not exist "%ADBKB%" set "ADBKB=%ROOT%\third_party\adbkeyboard\ADBKeyboard.apk"
if exist "%ADBKB%" (
  "%ADB%" -s %SERIAL% push "%ADBKB%" %T%/ADBKeyboard.apk >nul 2>&1
  "%ADB%" -s %SERIAL% shell "pm install -r -i com.android.shell %T%/ADBKeyboard.apk" >nul 2>&1
  "%ADB%" -s %SERIAL% shell "ime enable com.android.adbkeyboard/.AdbIME" >nul 2>&1
  echo    ADBKeyBoard 已安装并启用(用时切换,不设默认)
)
"%ADB%" -s %SERIAL% shell "pkill -f agent.bin" >nul 2>&1

REM 脱离 adb 运行(拔线也不停) + 看护循环(被系统杀掉后 2 秒重启)。
REM 先抬闸:之前停过的机器重装时,agent 启动查到闸会立刻退,现象是「装完了却不上线」。
REM 远程唤醒:落闸之后 agent 就没了,服务端再也够不着这台手机 —— 还活着的只有这个 sh 循环,
REM 所以只能由它每 60 秒回来问一句。地址烧在这里,和 -server/-token 同一个来源(都是装机配置)。
REM 三处写法是被逼的(详见 aa.bat):URL 里不能有 &(解析期就当后台运算符,整条命令断掉,
REM 所以设备 id 走路径段)、不能加双引号(外层是 cmd 的引号)、curl 不保证有所以 wget 兜底。
REM agent.paused.local = 人在手机上亲手勾的停止(APK 勾选框)。照样轮询,但改问 /local ——
REM 服务端只在【真有人按过唤醒】时才对它答 run,不会因为"库里没记录"就把它叫醒。
set "PAUSEF=/sdcard/Android/data/com.autoagent/files/agent.paused"
"%ADB%" -s %SERIAL% shell "rm -f %PAUSEF% %PAUSEF%.local" >nul 2>&1
"%ADB%" -s %SERIAL% shell "nohup sh -c ': >%T%/agent.log; cd %T%; G(){ curl -s -m 8 $1 || wget -q -O - $1; }; WB=%APIBASE%/api/agent/wake/$(getprop ro.serialno); TK=?token=%TOKEN%; while true; do if [ -f %PAUSEF% ]; then U=$WB$TK; if [ -f %PAUSEF%.local ]; then U=$WB/local$TK; fi; R=$(G $U); [ x$R = xrun ] && rm -f %PAUSEF% %PAUSEF%.local && continue; sleep 60; continue; fi; LD_LIBRARY_PATH=%T% ./agent.bin -server %WSURL% -token %TOKEN% >>%T%/agent.log 2>&1; rc=$?; if [ $rc = 3 ]; then echo watchdog: another agent holds the lock, recheck in 5min >>%T%/agent.log; sleep 300; continue; fi; echo watchdog: agent exited rc=$rc, restart in 2s >>%T%/agent.log; sleep 2; done' </dev/null >/dev/null 2>&1 & exit"
echo    内核已启动。
echo.

REM ---------------- 验证真的上线了 ----------------
REM 装完就报"成功"是不负责任的:地址填错、网络不通的情况下,
REM App 装好了、内核也跑着,但控制台里根本没有这台手机。回头查一次才算闭环。
echo 正在确认设备是否已上线...
ping -n 6 127.0.0.1 >nul
set "RESP=%TEMP%\autoagent_devices.json"
where curl >nul 2>&1
if errorlevel 1 (
  echo    [跳过] 这台电脑没有 curl,无法自动确认。
  echo           请打开网页控制台看看设备在不在列表里。
  goto :done
)
REM 【拿 HTTP 状态码判断,不要猜响应内容】。
REM 上一版用"响应里有没有 id 字段"来判断服务端通不通:租户名下还没有设备时
REM 返回的是 [],不含 id,于是把"一切正常"误报成"连不上服务端"(踩过)。
REM 另注:响应是 JSON、满屏双引号,绝不能 echo %VAR% ^| findstr —— cmd 会把管道符
REM 当成引号内的普通字符,整条命令被原样打印出来(也踩过)。落文件再匹配。
set "CODEF=%TEMP%\autoagent_code.txt"
curl -s -o "%RESP%" -w "%%{http_code}" -m 10 -H "Authorization: Bearer %TOKEN%" "%APIBASE%/api/devices" >"%CODEF%" 2>nul
set "CODE="
set /p CODE=<"%CODEF%"

if "%CODE%"=="200" goto :srv_ok
if "%CODE%"=="401" (
  echo    [注意] 服务端不认这个 Token ^(手机仍会不停重试^)。
  echo           请回控制台确认 Token 复制完整,再重新运行本程序。
  goto :done
)
if "%CODE%"=="" goto :noserver
if "%CODE%"=="000" goto :noserver
echo    [注意] 服务端返回了 %CODE%,无法自动确认。
echo           请打开网页控制台看看设备在不在列表里。
goto :done

:srv_ok
findstr /i "%SERIAL%" "%RESP%" >nul
if errorlevel 1 (
  echo    [稍等] 服务端连上了,但列表里还没有这台手机。
  echo          内核可能还在启动,过半分钟刷新一下控制台再看。
  goto :done
)
echo    已上线!网页控制台里现在能看到这台手机了。
goto :done

:noserver
echo    [注意] 连不上服务端 %APIBASE%
echo           手机上的 App 会一直重试;请检查网络、或地址填得对不对。

:done
echo.
echo ================================================================
echo                        安装完成
echo ================================================================
echo    设备: %MODEL%
echo    连接: %WSURL%
echo.
echo    现在可以拔掉数据线了,手机会自己保持连接。
echo.
echo    [重要] 手机【重启】之后需要再插上电脑运行一次本程序。
echo           这是安卓的限制:没有 root 的手机不允许开机自动启动。
echo ================================================================
echo.
pause
exit /b 0

:fail
echo.
echo ================================================================
echo    安装未完成。修好上面提示的问题后,重新双击运行本程序即可。
echo ================================================================
echo.
pause
exit /b 1

REM :pickabi <abi> —— 设备支持的架构里,第一个【包里真有】的就用它。
REM 先到先得(BIN 一旦定下就不再改),所以调用顺序就是设备自己给的偏好顺序。
REM 内核和 so 【必须成套】才算有:半套(有 bin 没 so)会一路装到 push so 那步
REM 才在设备上炸,而人已经插着线在等结果了。
:pickabi
if defined BIN exit /b 0
set "_B="
if "%~1"=="arm64-v8a"   set "_B=agent.bin"
if "%~1"=="armeabi-v7a" set "_B=agent-arm.bin"
if "%~1"=="x86_64"      set "_B=agent-amd64.bin"
if "%~1"=="x86"         set "_B=agent-386.bin"
if not defined _B exit /b 0
if not exist "%ROOT%\agent\%_B%" exit /b 0
if not exist "%ROOT%\agent\resources\libs\%~1\libppocr.so" exit /b 0
set "BIN=%ROOT%\agent\%_B%"
set "LIBS=%ROOT%\agent\resources\libs\%~1"
set "KABI=%~1"
exit /b 0
