---
name: product-name-gomaton
description: "产品定名 Gomaton(替代 AutoGov),全量改名待做"
metadata: 
  node_type: memory
  type: project
  originSessionId: 45300582-603a-4e25-b141-59d08740fe1c
  modified: 2026-09-02T06:22:44.626Z
---

**2026-09-01 定名:产品对外叫 Gomaton**(Go + automaton/自动机 = "自动化的 Go 脚本")。取代之前混用的 AutoGov / AutoGo / AutoAgent。选它的理由:要在名里保留"自动化"含义又不撞车——查了一圈 auto+go 的词全被占(AutoGo=竞品、GoAuto/Gauto/Autopher=汽车、Gomatic=旅行包、Gomation/Automago=别的自动化 SaaS),Gomaton 是唯一在软件圈干净能占的(只撞墨西哥粘鼠板,无关)。用户强调:**要和现有的 AutoGo 项目区分开、发展自己的产品**;**名里要有"自动化/auto"的意思**。

**已做**:文档站(agent-sdk/website)已 git init 成独立仓库、推到 **https://github.com/TuCoke/Gomaton**(用户 GitHub=TuCoke)。但**站内容还全是 AutoGov / autogov.dev**——首个公开版本品牌不一致。

**已做:import 路径全量改名 `autogov.dev/sdk` → `gomaton.dev/sdk`(2026-09-01,55 文件,0 残留)**。范围=sdk/stub/testdemoSDK(含 vendored sdk)/tools(stubgen+vendorsync+agov-build.ps1)/agov/website(docs+**website/tools/genapi** 那个一开始漏了单独补)。验证:stub 重生成、testdemoSDK 空壳编译 + 真身 cgo x86_64 编译(7.17MB)全绿;文档 0 残留已重推;~/.autogov/home 的 sdk/stub/agov.exe 已同步;插件 0.2.4 重打(bundle 从改名后的源重生成)。改名靠 `sed 's#autogov\.dev/sdk#gomaton.dev/sdk#g'`,gomaton.dev 非真域名、靠 replace 本地解析(和旧的一样)。

**仍未改(用户只要求 sdk import 路径)**:CLI `agov`、家目录 `~/.autogov`、插件 id `dev.autogov.plugin` + 菜单显示名 "AutoGov"、落地页(server/site 叫 AutoAgent)。这些是内部/技术标识,要不要改待用户拍板。

**init demo 特性(2026-09-01)**:`agov init -demo` 额外拷 `demo/`(14 能力示例包+tk)进新项目作参考,只带 demo/ 文件夹、**不带分发器 main.go**(它 import 全部子包会让 run 跑全部测试/触发 OCR 崩溃——用户明确要求只要 demo/);main.go 保持极简。copyDemo 把 `testdemoSDK` 模块名改写成项目名。插件菜单「初始项目 › 示例 Demo」。bundle.ps1 把 testdemoSDK/demo 打进 home/demo,dev 回退 home/testdemoSDK/demo。[[sdk-capability-test-harness]]
关联 [[sdk-docs-site]] [[closed-sdk-stub-model]] [[agov-plugin-packaging]] [[landing-site-routing]] [[promote-multiplatform-not-xhs]]。
