---
name: device-remove-lifecycle
description: "移除设备原来是 DELETE,agent 重连会自己回来(名额被抢回)——改成留无主行 tenant_id='' + removed_from;三处入口 + 可恢复"
metadata:
  node_type: memory
  type: project
  originSessionId: cfef085b-cc03-4ba3-93af-f940be51dd7e
  modified: 2026-08-14T00:00:00.000Z
---

2026-08-14 改。移除设备这件事原来有两个独立的毛病,**改任何"移除/名额/装机"相关代码前先看这条**。

## 原来错在哪

| 现象 | 真因 |
|---|---|
| 移除功能找不到 | 唯一入口是侧栏 hover 出来的 ✏ 弹窗左下角,确认用原生 `confirm()` |
| **移除了它自己又回来** | 移除 = `DELETE FROM devices`。手机上 agent 还在跑,重连时 `EnsureDevice` 看到"设备不存在"→ 当新设备重新登记,顺手把刚释放的名额抢回去 |
| 文案和实现相反 | 弹窗写"需要重新装机才能回来",实际是几秒后自己回来、只丢备注名 |
| 移除后还挂着连接 | 库里没了 → `TenantResolver` 返回空 → 控制台看不见,但 WS 还连着、继续传缩略图心跳(看不见的僵尸) |

最要命的是第二条:**"腾个名额换台手机"这个最主要的用途根本做不成**——老手机会把名额抢回去,新手机装不上。

## 现在的设计

移除 = 留一行**无主行**(`store.RemoveDevice`):`tenant_id=''` + `removed_from=<原租户>` + `token_hash=NULL`。
- 名额立刻释放、控制台立刻看不见 —— 因为所有计数/列表查询**本来就都带 `tenant_id`/`token_hash` 条件**
- 它连不回来 —— `EnsureDevice` **规则 0**:行存在但无主 → `ErrRemoved`
- 可恢复 —— `RestoreDevice`(要重查租户配额,名额被别人占了就 409)
- 重新装机也能救 —— `/api/devices/claim` 里 `DiscardRemoved` 硬删墓碑(装机要 USB,和 TakeoverDevice 同一个尺度)
- 移除时还要 `hub.Kick(id)` 断开当前连接,否则就是那个"看不见的僵尸"

**为什么不加 `blocked` 标记列**:那要在 ~10 处查询各加一句 `AND blocked=0`(3 处名额计数 + 几处列表 + BelongsTo + OwnerOf……),漏一处就是静默错(名额没释放 / 已移除的还能被操作)。无主行**一处都不用改**,新写的查询也自动是对的。
**唯一的例外**:`ListDevicesFor` 里平台管理员那条跨租户查询不带租户条件,必须显式 `WHERE tenant_id <> ''` —— 漏了它,平台管理员会看到所有客户移除掉的机器。

迁移 v9 = 一句 `ALTER TABLE devices ADD COLUMN removed_from VARCHAR(64) NOT NULL DEFAULT ''`。

## 入口(三处共用同一个确认框 `DeviceRemove.tsx`)

卡片标题栏 ⋯ 菜单 / 投屏详情栏 ⋯ 菜单 / 档案弹窗左下角。顶栏筛选条上有「🗑 已移除 N」(只在真有时出现)→ `RemovedDevices.tsx` 一键恢复接入。

**坑**:确认框(Mantine Modal,portal 到 body)必须挂在 `.modal` 里面,不能是 `.modal-bg` 的直接子节点 —— React 合成事件沿**组件树**冒泡,挂外面会让确认框里的任何点击都触发 `.modal-bg` 的 onClose,把两层弹窗一起关掉。

## 2026-08-14 追加:移除 = 默认把手机也清干净

用户定义的"移除设备"是**连 APK 和内核文件一起卸掉**,不只是服务端解绑。所以现在是二选一:

| | 做什么 | 可逆 |
|---|---|---|
| **移除并清空手机**(默认) | `self_uninstall`:卸 AutoAgent + 删 agent.bin/三个 so/两套模型/A、B 双槽,再解绑 | ❌ 要回来只能重新装机 |
| 只解绑 | 手机上软件原样留着,只是连不上;名额一样释放 | ✅ 「已移除」里一键恢复 |

**清空必须由 agent 自己做,不能只靠 adb** —— 移除最常用的场景是"那台机器不在手边",只做 adb 卸载这功能对远程机器等于不存在。agent 就在设备上、是 root/shell 身份,卸 APK + 删文件全干得了;adb 那条留给桌面客户端兜底。

三个实现要点(每个都是踩点):
1. **顺序不能反**:必须【先】发 `self_uninstall`、再解绑 + Kick。反了就是"命令永远发不出去",手机上留一个连不上服务端、还在耗电、又被无主行拦着不会回来的僵尸。
2. **不能在 agent 进程里删自己**:写一个 `setsid nohup` 的独立 sh 脚本(`.autogov-cleanup.sh`),先 `am force-stop`+`pm uninstall`(断看护的根,否则 APK 会从 assets 把 agent.bin 重新释放出来),再 pkill 桥/agent(两遍,adb 直连模式的 `while true` 看护循环命令行含 agent.bin 会被一并带走),再 rm 文件,最后 rm 自己。脚本自己的命令行里不能出现 `agent.bin`(pkill -f 匹配命令行)。
3. **离线清不了**:命令要有连接才发得出去。界面上直接禁掉"清空"选项并说明,服务端如实回 `wiped:false`+原因,绝不假装成功。

## 顺带堵的一个权限漏洞

WS 的权限判定只看**信封类型**(`cmd` → device:control),**内层 cmd 名一个都不判**。也就是说改之前:只有操控权限的操作员手写一条 WS 消息就能 `self_uninstall`/`reboot_device`/`restart_agent`。
修法:`perm.DangerousCmd` 小表 + `router.allowInner()` 在 cmd/batch 两条路上再判一次。名单外的沿用信封权限(不然要把上百条命令全登记)。

入口再加一处:**顶栏「全选」旁边常驻一个 `🗑 移除(N)`**(没勾选就禁用)—— 批量移除,和单台共用同一个确认框组件(`DeviceRemove` 收 `devs: Dev[]`,1 台和 N 台一套文案,免得两边说法不一致)。

测试见 `store/device_test.go` 的 `TestRemove_*` 三条(要 `AUTOGO_TEST_DSN`)。真机已验证:解绑+Kick+拒绝重连+恢复接入全通(见下)。**清空手机这条链还没在真机上跑过。** 相关:[[card-quota-model]]
