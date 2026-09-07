---
name: sdk-source-hiding-options
description: "SDK 源码不暴露的技术选项与定案:.so 链接办不到,值钱的已进 cgo .so,残留 Go 胶水靠 AOT+embed/云编译/yaegi 三选一"
metadata: 
  node_type: memory
  type: project
  originSessionId: 0f2178ee-2cf0-4e8a-b83e-f4e6499baa96
  modified: 2026-08-31T11:19:03.512Z
---

探讨"用 .so 编译不泄露源码"的完整结论(2026-08-31),关联 [[closed-sdk-stub-model]] [[autogo-reference]]。

**铁律:把我们的 Go SDK 编成 .so 让用户 import/link,安卓上语言层面办不到。**
- c-shared / c-archive:各自带一个 Go 运行时 → 进用户 Go 程序=**一个进程两运行时**(不支持/符号重复),且边界只有 C 类型,传不了 Go struct/slice/interface/泛型(=被否的 v4)。
- plugin(唯一单运行时):**安卓/Windows 不支持** buildmode=plugin;还要求 Go 版本+所有公共依赖版本完全一致;只能按名 Lookup 断言,非自由混写。

**但值钱的部分早已用 .so 藏住**:cgo 调的 C/C++ 库能正常链进用户单个 Go 二进制(这就是 opencv/yolo/libagovkit/ppocr 的链法,C 不是 Go 无运行时重复)。所以 `libagovkit.so`(找色/找图/注入)+ yolo/ppocr/opencv + utils.dex **全二进制、零源码泄露**。**唯一不能进 .so 的只剩薄 Go 胶水**(motion.Tap 那种包装:发桥命令/cgo 调库/shell/解析),而它最低价值(AutoGo 等价物半公开)。→ **想更狠就把胶水里能沉的逻辑继续塞进 cgo C**,Go 暴露面压到接近零且不损混写(纯赚,该先做)。

**残留薄 Go 胶水,藏它只有三选一**:
| 方案 | 100%自由混写 | 源码真藏 | 特点 |
|---|---|---|---|
| AOT+embed/garble(现状小改) | ✅ | ⚠️障眼法(embed能抠、garble只混产物不混源) | 离线、1天 |
| 云编译(AOT在我们服务器) | ✅ | ✅真藏 | 要建编译服务+用户代码上传+联网 |
| yaegi 解释器(AutoGo的路) | ⚠️打折(泛型/cgo-in-user不行) | ✅真藏 | 离线但换发动机+永久双路维护 |

**"100%真Go + 源码真藏" 只有云编译能同时给到,其余必二选一。**

**AutoGo 实证机制(拆 ag.exe 得)**:插件里**无 Go 源码**(只发空壳 stub);真身用 **yaegi 解释器**跑用户 Go(=自由混写),SDK 编进 **libgoeval.so** 经 `Symbols` 表按名暴露(=源码不泄露);yaegi 搞不定的(泛型等)退回**本地 AOT 编译+缓存**(`goevalLocalCompileImportPath`/`goevalCachePackage`);再套 garble。源码在 ag.exe 里压缩打包或从 api.52ailin.com 下,**我们没抓到它真身 Go**。

**用户当前倾向:直接用 AOT(无上限自由混写=头号需求),源码隐藏暂缓不折腾解释器。** 我们现状=AOT 已真机跑通。下一步待定:①把胶水下沉 cgo 压缩 Go 暴露面;②残留走 embed/garble 还是云编译。别再提"Go SDK 编成 .so 给用户链接"这条死路。
