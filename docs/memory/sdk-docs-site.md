---
name: sdk-docs-site
description: agent-sdk/website 文档站(VuePress)结构、自动生成管道与部署
metadata: 
  node_type: memory
  type: project
  originSessionId: 45300582-603a-4e25-b141-59d08740fe1c
  modified: 2026-09-01T05:25:26.668Z
---

SDK 文档站在 `agent-sdk/website`(VuePress 2,自包含,可整体挪独立 GitHub 仓库)。定位=对标 escrcpy 的文档站那块,给开发者看的 Go SDK 文档;和官网首页(`server/site/index.html`)、GitHub README 是三块不同的东西。

**结构**:`docs/README.md` 首页(6 feature)、`docs/guide/`(getting-started / capabilities 能力速查 / how-it-works)、`docs/api/*.md` 14 个包 API、`docs/.vuepress/config.js` 导航侧栏。

**API 页是自动生成的,别手改**:`tools/genapi`(Go,用 go/parser 抽签名+文档注释)从 `../../../sdk`(=agent-sdk/sdk)读真源码写 `docs/api/`。SDK 改了 API 后 `npm run gen-api` 重跑。14 包 243 个 API,order/labels 在 genapi 和 config.js 各一份要对齐。

**跑法坑**:①Go 不在 PATH,PowerShell 里先 `$env:Path="C:\Program Files\Go\bin;"+$env:Path` ②npm 是 .cmd,Start-Process 起 dev 会报"不是有效 Win32 程序",要 npm.cmd;验证直接 `npm run build`(过=18~19页)看 dist 即可。

**部署**:已写 `.github/workflows/deploy.yml`(push main→build→gh-pages,独立仓库用)。API 页随仓库提交、构建不依赖 SDK(独立仓库没 SDK 源码,改 API 要回主仓库重跑 gen-api 再同步)。base 默认 '/'(自定义域名),项目站改 '/<repo>/'。

关联:[[landing-site-routing]] 官网首页那块、[[autogo-cc-docs-and-mcp-npm]] 对标的 autogo.cc、[[say-token-not-kami]]/[[reply-in-chinese]] 对外用词。三块对外前的待拍板:开不开源+统一叫什么名(现 AutoGov/AutoGo/AutoAgent 三名混用)+文档站放哪。
