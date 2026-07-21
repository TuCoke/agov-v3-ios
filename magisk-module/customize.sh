ui_print "- 安装 AutoGo Cloud Agent (agent + OpenCV 找图)"
ui_print "- 开机以 root 自启,连接 server.txt 里的服务端,自动亮屏常亮"
set_perm_recursive "$MODPATH" 0 0 0755 0755
set_perm "$MODPATH/agent" 0 0 0755
set_perm "$MODPATH/service.sh" 0 0 0755
