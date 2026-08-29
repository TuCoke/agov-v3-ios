# 主仓库改动(实施时落到真实目录)

## 复用 agent 能力(不重写)
- agent/motion|images|uiacc|device|app|files|storages|https|system|ime|media|utils
  = **libagov.so 的能力实现**。两条路二选一:
  (A) sokernel import agent 现有包(go.mod replace => ../../agent),agent 保持原样;
  (B) 把这些包抽成中立 sdk-impl,agent 与 sokernel 都 import(更干净,推荐)。
- agent/motion/inject.c、capture C 侧 → 迁 sokernel/native/(agent 与 .so 都用)。

## agent 自身
- agent 仍是独立云控二进制;可改为「也走同一能力实现」= 框架/业务分离到位。
- [新] agent/commands/script_cmds.go  script_run(type=binary):与常驻 agent 同机时交接 UiAutomation(agent 让出→起用户二进制→退出恢复);无 agent 设备直接跑。

## server/(P1,远程设备开发)
- perm/actions.go  script_* 权限点(建议新增 DeviceDev)
- proto/router     script_* 转发
- mcp/devtools.go  dev 组:run_script/stop_script/read_script_logs/deploy_assets
