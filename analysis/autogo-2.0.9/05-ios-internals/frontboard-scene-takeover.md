# 05-3. `agoverlayd` FrontBoard 场景创建、UIKit 初始化服务与无重启托管

本章基于 `20261209-native-samples/analysis/native-cfstrings.txt`、`init-server-arm64.txt`、`launch-arm64.txt`、`context-find-arm64.txt` 以及 `agoverlayd` 完整符号表，还原 AutoGo 2.0.9 在 iOS 上托管外部 App（包括微信、抖音等复杂 App）的精确状态机——**这也直接解答了我们此前 v3 在微信上只出地球背景的根因**。

---

## 1. 为什么常规 FrontBoard 启动微信会“只有背景/空窗”？

在 iOS 15/16+ 中，App 冷启动进入 `UIApplicationMain` 时，UIKit 会通过 BoardServices 向 **`com.apple.uis.applicationSupportService`** 拉取 `UISApplicationInitializationContext`（包含初始显示配置 `UISDisplayContext`、默认场景令牌 `defaultSceneToken`、安全区与界面样式）。
如果只调用 `FBSceneManager.createSceneWithDefinition:` 而**没有向目标 App 提供自定义的初始化上下文**，复杂 App（如微信）仍会按主屏或空场景上下文初始化，导致托管的远程场景停留在启动图/地球背景！

---

## 2. `agoverlayd` 完整 6 步启动与托管序列（实测符号与调用顺序）

### Step 1：构建虚拟分辨率 `FBSDisplayConfiguration`（`_AGVBuildDisplay`）
- 优先使用 `FBSDisplayConfigurationBuilder`：
  - `initWithConfiguration:` → `setPixelSize:nativeBounds:bounds:` → `buildConfigurationWithError:`
- 兼容旧版 iOS 降级路径：
  - `currentMode` → `copyWithOverrideMode:pixelSize:nativeBounds:` 或 `_copyWithOverrideSize:scale:`
  - 校验生成后的 `pixelSize` / `bounds` / `_nativeBounds` 一致性（避免出现 `legacy display configuration geometry mismatch`）。

### Step 2：预留自定义 Scene Identity Token
- 构造唯一场景标识：`com.autogo.vdisplay.<displayId>.<uuid>`（`FBSSceneIdentity.identityForIdentifier:`）；
- 通过 `FBSceneManager` 调用 `newSceneIdentityTokenForIdentity:` 拿到 `defaultSceneToken`；
- 构造 `UISDisplayContext`（`initWithDisplayConfiguration:displayEdgeInfo:exclusionArea:`）并组装 `UISApplicationInitializationContext.defaultContext`：
  - `setDefaultSceneToken:`
  - `setDisplayContext:`

### Step 3：发布动态 BoardServices 初始化服务端（`AGVUIInitServer`）★ 最关键差异
1. 动态生成唯一域与 Mach 服务名：`com.autogo.uiinit.<pid>.<uuid>`；
2. 构造动态配置 plist（含 `Start`、`ManualSession`、`Services` → `com.apple.uis.applicationSupportService`），调用：
   - `BSServicesConfiguration.registerDynamicDomainsFromPlist:`
   - `BSServiceConnectionListener.listenerWithConfigurator:`（设置 `setDomain:`、`setService:`、`setDelegate:`）→ `activate`
   - `activateManualDomain:`
3. 为连接配置 `BSMutableServiceInterface`（`interfaceWithIdentifier:` + `BSObjCProtocol.protocolForProtocol:`）与 `BSServiceQuality.userInteractive`；
4. 校验连入客户端的 `bundle` 与 `pid`（不匹配则拒绝：`rejected initialization connection`），并返回 Step 2 构造的 `UISApplicationInitializationContext`！

### Step 4：带自定义环境变量拉起目标 App（`_AGVLaunch`）
1. 通过 `LSApplicationProxy.applicationProxyForIdentifier:` 校验 App 已安装；
2. 通过 `RBSProcessIdentity.identityForEmbeddedApplicationIdentifier:` 解析目标进程身份；
3. 检查目标 App 是否已在其他副屏运行（防冲突）；若需先退出旧实例，先安全终止并调用 `_AGVWaitProcessExit` 等待退出（**明确防护**：`refusing to terminate the scene host`，绝不误杀自身）；
4. 使用 `FBApplicationProcessLaunchTransaction.initWithProcessIdentity:executionContextProvider:` + `FBMutableProcessExecutionContext`：
   - `setIdentity:`
   - `setEnvironment:` —— **注入核心环境变量 `APPLICATION_SUPPORT_SERVICE_MACH_NAME = <AGVUIInitServer 的 Mach 服务名>`**！
   - `setLaunchIntent:`
   - `setCompletionBlock:` → `begin`

### Step 5：注册进程审计令牌并创建托管场景（`_AGVCreateScene`）
1. 通过 `RBSProcessPredicate.predicateMatchingIdentity:` + `RBSProcessHandle.handleForPredicate:error:` 获取运行中目标进程的 `auditToken`；
2. 向 `FBProcessManager` 注册进程：`registerProcessForAuditToken:`；
3. 组装 `FBSMutableSceneDefinition`：
   - `setIdentity:`（Step 2 的 `com.autogo.vdisplay.<id>.<uuid>`）
   - `setClientIdentity:`（`FBSSceneClientIdentity` 绑定目标进程 `identity`）
   - `setSpecification:`（`UIApplicationSceneSpecification`）
4. 组装 `FBSMutableSceneParameters`：
   - `UIMutableApplicationSceneSettings`：`setDisplayConfiguration:`、`setFrame:`、`setForeground:YES`、`setInterfaceOrientation:`、`setDisplayConfigurationRequest:`（`FBSMutableDisplayConfigurationRequest.setNativePixelSize:`）
   - `UIMutableApplicationSceneClientSettings`
5. 调用 `FBSceneManager.createSceneWithDefinition:initialParameters:` 创建场景。

### Step 6：创建 Presenter、挂载并等待远程 `CALayerHost` 就绪（`_AGVWaitSourceReady` + `_AGVFindRemoteContext`）
1. 通过 `scene.uiPresentationManager` 调用 `createPresenterWithIdentifier:("<sceneId>.presenter")`；
2. 获取 `presenter.presentationView`，挂载到 `agoverlayd` 的 overlay 宿主窗口（或隐藏容器）；
3. 轮询/遍历 `presentationView` 图层树（`_AGVCollectRemoteContexts` / `_AGVFindRemoteContext`），找到 **`CALayerHost`** 并读取非零 `contextId`（标记 `contextSource = "FBScene.presenter.presentationView.CALayerHost"`）；
4. 一旦拿到有效 `contextId` 且在 15 秒超时内完成，返回 `launch` 成功（状态：`source-context-ready-preview-hidden`）；若超时或中途取消，有序调用 `_AGVCancelTransaction` / `_AGVReleaseScene` / `destroyScene:withTransitionContext:` 与注销 `AGVUIInitServer` Mach 端口。

---

## 3. 销毁与异常清理契约（`_AGVDestroy` / `_AGVReleaseScene`）

- 若 `launch` 进行中发生 `destroy` 或客户端断开，立刻置取消令牌（`AGVLaunchToken`），中断 15 秒等待；
- 先调用 `_AGVCancelSessionInput` 结束/取消该屏所有进行中触摸手势（防止抬起丢失导致系统触摸卡死）；
- 释放 `AGVInputPresentation`（`_AGVReleaseInputPresentation`）；
- 停用 `presenter.deactivate` 并 `destroyScene:withTransitionContext:`；
- 若销毁中途失败，标记会话 `faulted`（要求客户端重试 `destroy` 释放资源，不允许直接复用脏会话 `launch`）。
