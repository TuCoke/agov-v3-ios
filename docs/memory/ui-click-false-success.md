---
name: ui-click-false-success
description: ui_click 爬可点祖先致假成功;控件树走 uitree 通道不是 op_result;新增控件点坐标/点网格图两个动作
metadata: 
  node_type: memory
  type: project
  originSessionId: 05acff0f-b635-422a-95d8-db43833ffa9d
  modified: 2026-08-10T14:51:40.289Z
---

小红书选图这条链上撞出的三个坑,都属于"报成功但没生效"这一族(见 [[false-success-family]]):

1. **ui_click 爬祖先假成功** —— `agent/utils/Utils.java` 的 `uiAct` 对不可点节点 `while (!t.isClickable()) t = t.getParent()`,**没有层数上限**。相册下拉里文件夹名 `clickable=false`,一路爬到 RecyclerView,`performAction(CLICK)` 返回 true,引擎报 ok,界面纹丝不动。
   修法:新增 flow 动作 **`控件点坐标`** —— 读控件树取节点中心,发 tap。触摸分发决定命中谁,不存在"点到容器上"。test.js 同场景用的也是 `bounds().centerX()`。

2. **控件树不走 op_result 通道** —— agent 回的是 `uitree` 消息,hub 有专门的 `CaptureUITree` 在等。用 `h.Query(id, Cmd{Cmd:"ui_dump"})` 会一直等一个永远不来的 `op_result`,报"查询超时: ui_dump",看着像设备慢,其实是等错了信箱。MCP 那边一直用的是 `h.CaptureUITree`。

3. **硬编码网格坐标必错** —— expand.go 里那组"真机实测"坐标(0.164/0.499/0.835,首行 0.205)复测是错的(实际 0.267/0.602/0.938,首行 0.158),而且它有测试"通过"——测的只是"我抄对了自己写错的常量"。
   修法:**`点网格图`** 动作 + `server/flows/grid.go` 的 `PickGridItem`,按**形状**认网格(同尺寸、面积最大的一档,排除勾选圈和标签栏),按阅读顺序取第 N 个。纯函数,用真机 dump 的样本离线测,不用每改一次上一趟真机。

**多图选择(3 张真机验证)另外三坑** —— 单图全部跑通也掩盖不了,必须拿多图测:
4. **点缩略图中心 ≠ 勾选**。点中心跳进 `MaterialPreviewActivity` 预览页;要留在相册页多选,得点**每张图右上角的勾选圈**(小 FrameLayout,缩略图是大 ImageView)。单图时因为预览页也有「下一步」而一路蒙混过关。
5. **选中第一张后底部弹出已选预览条**,那张预览图**比网格缩略图还大**,"取面积最大的一档"当场被顶掉,第 2 张点到 (0.720,0.866) 的预览条上。修法:网格区加下界 `gridMaxY=0.80` + 改用"同尺寸且**个数最多**的一档"(网格是页面上唯一成规模重复的同尺寸元素)。
6. **选中后按钮文字变成「下一步(3)」**,`by=text` 精确匹配「下一步」直接失效,要用 `textContains`。

配套:`点网格图` 每步点完读底部「下一步(N)」核对选中数(`ParseSelectedCount`),对不上就报错重试 —— tap 是即发不等回执的,不核对就是又一个假成功。引擎里还打了 `选图: 第 N 张 → 缩略图 X 张,点 (x,y),点前已选 M`,这条日志是定位上面 5 的唯一线索(外挂 PowerShell 探测脚本反复出 bug,比排查对象还费时间,别再写)。

另两条经验:
- 小红书相册页**有两个「全部」**:顶部文件夹下拉(y≈0.058)和标签栏内容筛选(y≈0.103)。`by=text` 点会命中标签栏。
- **改完 server 一定要确认重启的是同一个进程** —— 进程名是 `autogov-server`,按端口找 owner 再杀(`Get-NetTCPConnection -LocalPort 9091`),否则新二进制根本没跑,白排查一轮。

完整发布流程 JSON:`server/data/flows/小红书发布-完整.json`(最后一步「发笔记」默认 `可选=true`,不会真发)。相关 [[flow-record-replay]]、[[xianyu-autojs-pattern]]。
