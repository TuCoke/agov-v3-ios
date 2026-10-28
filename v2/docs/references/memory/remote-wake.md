---
name: remote-wake
description: "远程停止/唤醒内核已实现并真机验证:轮询由守护 sh 做、URL 烧在命令行;顺带挖出三个存量 bug(aa.bat 守护根本没跑起来 / rc=3 break 掐死唤醒 / APK 不认闸)"
metadata:
  node_type: memory
  type: project
---

2026-08-16 实现 + 真机验证(63dfa249 / 2206122SC / A14)。控制台页面开关本次**没做**(用户:"远程开关不要放到页面上")——接口是通的,curl 就能用。

## 支点:唯一还活着的是守护 sh

停止内核 = agent 自己退出,那一刻服务端**再也够不着这台手机**。所以"能起了吗"只能反过来问 ——
装机脚本种下的守护循环每 60 秒 `curl` 一次服务端。这一条决定了后面所有形状。

```sh
G(){ curl -s -m 8 $1 || wget -q -O - $1; };
WAKE=<api>/api/agent/wake/$(getprop ro.serialno)?token=<token>;
while true; do
  if [ -f $GATE ]; then
    if [ -f $GATE.local ]; then sleep 60; continue; fi     # 手机上亲手停的,别叫醒
    R=$(G $WAKE); [ x$R = xrun ] && rm -f $GATE && continue;
    sleep 60; continue;
  fi
  agent.bin ...; rc=$?
  if [ $rc = 3 ]; then sleep 300; continue; fi              # 【不能 break】见下
  sleep 2
done
```

URL 烧在守护命令行里,和 `-server`/`-token` 同源。**不写进闸文件**(用户:"小宝是不知道这个 url 的")。

## 三个被 sh 逼出来的写法(照抄,别"优化")

1. **URL 里不能有 `&`** —— 整段在 `sh -c '...'` 里,`&` 在**解析期**当后台运算符,整条命令当场断且无痕。故 id 走路径段,只留一个 `?`。
2. **不能用双引号** —— 外层是 adb/cmd 的 `"..."`。故判等写 `[ x$R = xrun ]`(curl 失败 `$R` 为空,不加 `x` 是语法错)。
3. **回纯文本 `run`/`stop`,不回 JSON** —— 问的人是 toybox,解 JSON 每个 ROM 都差一点。

任何异常(401 / 查不到 / 超时)一律等价于 `stop`:误答 run 会把用户亲手停的机器叫醒,误答 stop 顶多晚一分钟。

## 顺带挖出三个存量 bug(都是这次真机才现形)

| bug | 症状 | 根因 / 修法 |
|---|---|---|
| **`echo ... ($rc) ...` 是语法错** | `aa.bat` / `一键安装.bat` 装的守护**从头到尾没跑起来**(`sh -c` 解析失败 = 整串不执行,LMK 杀了 agent 再没人拉) | `(` 在 sh 里是控制符。真机 `sh -c "echo x ($rc)"` → `syntax error: unexpected '('`。改成 `rc=$rc`。顺手把 `[watchdog]` 改 `watchdog:` —— 前者是 glob,真机上被展开成了 `d` |
| **`rc=3 → break`** | APK 抢到单例锁后守护直接退出,**从此没人轮询 = 唤不醒**,只能上手 | 改 `sleep 300; continue`。守护同时也是唤醒轮询器,它不能死 |
| **APK 不认闸文件** | 远程停了之后 `AgentService` 每 15 秒把 agent 拉起来一次、agent 一看闸又自退 —— 表面停住,实为空转耗电 | `Config.paused()` 原来只读 SharedPreferences。改成**并集**:`prefs \|\| 闸文件存在`。真机验证:落闸 25s 内 agent 消失、50s 内服务自己 stopSelf |

## 手机上勾的停止 vs 控制台唤醒(改过一版,别退回去)

APK 勾选框落闸时服务端不知道(库里还是"没停"),60 秒后会被叫醒。所以 `setPaused(true)` **多写一个 `agent.paused.local`**。

**第一版:看到 `.local` 就不轮询。错。** 真机撞出来的:用户在手机上勾了停止,再去点唤醒 —— 接口欢天喜地回
`{"msg":"已唤醒,最迟 60 秒后自己起来"}`,**而设备根本没在问,永远起不来**。接口撒谎比功能缺失更糟。

**现在:照样轮询,但换个问法。**

| 设备端问 | 服务端答 |
|---|---|
| `/api/agent/wake/<id>` | `paused==1` → stop,否则 run |
| `/api/agent/wake/<id>/local` | 只有 `paused==2`(**有人真按过唤醒**)才 run,其余一律 stop |

于是 `paused` 是三态,复用同一个 TINYINT:`0`=该跑 / `1`=停着 / `2`=有人按过唤醒但设备还没回来认领。
agent 一连上就清成 0。**两个 bug("按了唤醒没反应" 和 "手机上勾的停止自己复活")本来必须二选一,三态让它们同时消失。**

两个刻意的选择:

- **标记放在【问法】里,不新增回复词**。回复词永远只有 `run`/`stop` —— 已经装出去的老守护只认这两个,
  多一个词会让远程唤醒在存量机器上静默失效。
- **标记走路径段(`/local`)不走 `&local=1`** —— 老原因:URL 里不能有 `&`。

## 服务端

| | |
|---|---|
| `GET /api/agent/wake/<id>[/local]?token=` | 纯文本 run/stop。权限 `DeviceView`(带的是卡,和内核包下载同一档)。**只有 run 打日志** —— stop 每分钟一条会刷屏 |
| `GET\|POST /api/devices/pause?id=&paused=1\|0&token=` | paused=1 先落库再下发 `pause_kernel`(反了会被自己的守护 2 秒内叫醒);命令没送到就把库改回去。**离线拒绝**(409)。**GET 也放行**:控制台不做这个开关,人能用的入口只剩浏览器地址栏,而地址栏只发 GET。代价是链接预加载可能替你点一下,所以 `paused` 必填(原来缺省是"停",少打一截就停机),且参数校验排在查设备之前(漏参数报"设备不存在"会把人指到错方向) |
| `devices.paused` | migrate v11。**不进 `Device` 结构体**(要改 5 处 Scan) |
| agent 连上时 | 清 `paused` —— 连接是最硬的事实 |
| `perm.DangerousCmd` | `pause_kernel: DeviceAdmin`,和 `restart_agent` 同档 |

`SetDevicePaused` **故意不看 RowsAffected**:MySQL 驱动返回的是"真改了几行",1→1 返回 0,据此报"设备不存在"正好在"连点两次停止"时翻车。

## 真机实测数字

停止 245ms(回执)→ agent 退出;唤醒 POST 后 **41 秒**闸被删、agent 重连(轮询窗口 60s)。
`curl` 在这台是 `/system/bin/curl`,**`wget` 没有** —— 兜底那半边在这台用不上,但别删。

相关 [[apkless-mode]] [[nonroot-agent-lmk-oom]] [[conn-switch-endpoints]] [[phone-installer]]
