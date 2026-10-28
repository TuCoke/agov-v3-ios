# 安装时(Magisk 里刷入本模块)执行:给 payload 设权限 + 提示。
ui_print "- Gomaton Agent 模块"
ui_print "- payload: agent + 库 + 模型(systemless,不改 /system)"
set_perm_recursive "$MODPATH/payload" 0 0 0755 0644
set_perm "$MODPATH/payload/agent.bin" 0 0 0755
ui_print "- 装好了。重启后 agent 以 root 自启,连回服务端。"
ui_print "- 日志在 /data/local/tmp/agent.log;停用/删除在 Magisk 模块页。"
