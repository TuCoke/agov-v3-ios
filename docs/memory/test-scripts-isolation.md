---
name: test-scripts-isolation
description: "临时测试/探测脚本一律放 scratchpad,不进项目目录;跑完即弃,别留在仓库里"
metadata: 
  node_type: memory
  type: feedback
  originSessionId: 05acff0f-b635-422a-95d8-db43833ffa9d
  modified: 2026-08-11T08:48:23.119Z
---

用户 2026-08-11:「每次测试完成后删掉测试代码,或者测试代码单独写一个文件夹,不然我们分不清,还容易打包一些垃圾代码」(旧的不用管,从现在起守住)。

**Why:** 一次性的验证脚本(探控件、跑真机、验时序)数量远超正式代码 —— 光这次会话就写了 180+ 个。混在项目里既分不清哪些是产品代码,又会被打进发布包。

**How to apply:** 探测/验证脚本一律写到 scratchpad 目录(`C:\Users\hb\AppData\Local\Temp\claude\<项目>\<会话>\scratchpad`),**不要**放进 `e:\Code\autogov1` 任何位置。真正值得留下的验证写成 `_test.go`(跟着代码走、能重复跑、CI 能跑),而不是在仓库里留一个手工 .ps1。
