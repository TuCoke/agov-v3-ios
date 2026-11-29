# 找图迁移：OpenCV → images 包内置 C 实现

> 目标：`FindImage / FindImageScaled / 多结果 / 透明模板` 四个匹配器改为 **images 包自带 C 源码 + cgo 直编**，
> 不再链接 OpenCV、不再分发 `libopencv_java4.so`；结果与旧版逐位一致，速度约 2 倍。
> 旧 `opencv` 接口保留（兼容既有脚本），iOS 暂不动。

---

## 1. 现状与痛点

```
项目侧 apps/sdk/go/images
  FindImage  → internal/kit.MatchGray      ┐ cgo
  Scaled     → internal/kit.MatchGrayScaled ┘ → libagovkit.so ─→ cv::matchTemplate(CCOEFF_NORMED)
                                                              └→ 依赖 libopencv_java4.so
                                                                    arm64 22.6 MB / x86_64 55.8 MB
```

- 每帧匹配要跨 cgo 边界 + OpenCV 内部再分配 Mat（金字塔/多尺度会多次 `matchTemplate`）
- 模板解码在 Go（`decodeTpl`，忽略 alpha，只取 RGB→灰度 BT.601 `299/587/114`）
- 旧版坐标/未命中/多结果顺序是既有脚本依赖的**事实契约**，迁移不能变

## 2. 目标与不变量

| 项 | 要求 |
|---|---|
| 依赖 | 不链接 OpenCV；`resources/libs` 去掉 `libopencv_java4.so` |
| 接口 | 公开 API 不变：`FindImage / FindImageScaled / WaitImage` + 内部 4 个匹配器 |
| 结果 | 坐标**完全相等**；未命中一致；多结果顺序一致（score 降序，同分 y 升序、再 x 升序） |
| 速度 | 三场景中位数约为旧版一半（沿用现有基准表） |
| 体积 | arm64 −22.6 MB、x86_64 −55.8 MB |
| 回退 | 环境变量 `AGOV_MATCH_LEGACY=1` 可切回旧 OpenCV 路径（排障用） |

## 3. 架构

```
Go（images 包）                          C（images/match.c，随包源码）
  decodeTpl: PNG/JPEG → 灰度 []byte  ──▶  match_gray(屏幕, w,h, 模板, tw,th, thresh)
  crop / region / 旋转                          → (x, y, score, found)
  Match 结构体装配                              match_scaled(...)
                                                match_multi(...)  → 结果数组 + NMS
                                                match_masked(...) → 透明/掩码
```

- C 文件放 `apps/sdk/go/images/match.c`（`//go:build cgo`），非 cgo 构建走 Go 兜底（返回未命中）
- `internal/kit` 里的 `MatchGray/MatchGrayScaled` 保留但标 deprecated；`images` 默认调新实现
- `libagovkit.so` 仍负责像素/多点比色（那部分不依赖 OpenCV），但要从 kit 中**摘掉** `cv::` 符号，否则动态依赖还在

## 4. 算法要点（对齐旧行为是硬约束）

1. **灰度**：与 `decodeTpl` 完全相同（`(r*299+g*587+b*114)/1000`，整数），屏幕侧复用 `dev.ScreencapGray`
2. **单尺度**：零均值归一化互相关（ZNCC ≡ `TM_CCOEFF_NORMED`）
   - 积分图算窗口均值/方差，滑动窗口算分子；整数累加（int64）后再转 float，保证跨平台可复现
   - 早停：当前窗口上界 < 已知 best 直接跳过
3. **金字塔**：1/4 降采样粗搜 → 命中邻域内全分辨率精搜（层数/邻域半径按旧版实测参数固定）
4. **多尺度**：模板按比例重采样（缩放步进与旧版一致），每档走单尺度；返回全局最高分
5. **多结果**：先按阈值收集候选 → NMS（IoU 或最小间距 = 模板尺寸的一半）→ 排序固定
6. **透明模板**：**先确认旧版语义**——当前 `decodeTpl` 丢弃 alpha，等价于"透明像素按解码后的 RGB 参与匹配"。
   - 若确认旧版就是这套：新实现同样按灰度全量匹配（最简单、结果必然一致）
   - 若旧版实际有 mask（`TM_CCORR_NORMED + mask`）：新实现按 mask 加权 ZNCC，逐项对齐
7. **SIMD**：arm64 NEON、x86_64 SSE2 的乘加；标量版本保底。SIMD 与标量必须逐位一致（整数累加顺序固定）
8. **内存上限**：模板面积 > 屏幕 1/4 或 > 4 MP 时拒绝并返回未命中（防 OOM）；多尺度最多同时持 2 档

## 5. 一致性验证（迁移的验收线）

```
样本：376 组（同一批真机截图 + 模板，含透明 PNG、1x1、灰度文字、列表小图标）
对比：旧版 vs 新版
  · x/y 必须完全相等
  · found 必须相同
  · score 允许 |Δ| ≤ 0.001（float32 输出时按 float32 对齐）
  · 多结果：数组长度、元素顺序、坐标全部相同
性能：预热 5 次，测 10 次取中位数，三场景（全屏彩色图标 / 列表透明箭头 / 局部透明灰度文字）
边界：模板大于屏幕、全透明模板、旋转 90/180/270、4K 屏、连续 100 次调用内存不增长
```

## 6. 打包 / 构建改动（迁移落地必改）

| 文件 | 改动 |
|---|---|
| `apps/sdk/go/images/match.c`（新） | 4 个匹配器实现 |
| `apps/sdk/go/images/images.go` | `FindImage/Scaled` 改调新实现，保留 legacy 开关 |
| `apps/sdk/go/internal/kit/kit.go` | 移除/弃用 `MatchGray*`，确保 kit 不再引用 `cv::` |
| `cmd/agov/main.go` | `CGO_LDFLAGS` 去掉 `-lopencv_java4` |
| `templates/android-app/resources/libs/<abi>` | 删 `libopencv_java4.so`（5 → 4 个） |
| `verify-toolchain.ps1` / `package-zip.ps1` | libs 清单改为按目录/清单校验 |
| 便携包 | 473 MB → 约 370 MB；重打并跑 29 项自测 |

## 7. 阶段

| 阶段 | 内容 | 预估 |
|---|---|---|
| P0 | 单尺度 ZNCC + 回归脚本（376 组） | 1–2 天 |
| P1 | 多尺度 + 多结果 + NMS | 1–2 天 |
| P2 | 透明模板语义对齐 + NEON/SSE 优化 | 1–2 天 |
| P3 | 摘 OpenCV 链接、清 libs、改打包、重打便携包 | 0.5 天 |

## 8. 风险

1. **浮点差异**：不同 CPU 的 FMA/累加顺序会让 score 抖动 → 用整数累加 + 固定顺序，score 最后统一转 float32
2. **透明语义误判**：必须先用一批透明模板反查旧版行为（有/无 mask），否则坐标会偏
3. **多尺度坐标偏移**：缩放再匹配会引入 ±1 px 误差 → 命中后在该点附近做全分辨率精搜补正
4. **kit 残留依赖**：只删 Go 侧调用不够，`libagovkit.so` 里若还有 `cv::` 符号，opencv .so 仍会被加载
5. **iOS**：`v2/sdk/ios` 仍走旧路径，需单独排期

## 9. 需要确认

1. 四个匹配器具体是：单尺度 / 多尺度 / 多结果 / 透明，对吗？
2. 旧版透明模板到底有没有 mask（决定第 6 条实现）？
3. 旧的 `opencv` 接口保留在哪一层：SDK 独立包（`images/opencv`）还是只在 kernel 内部？
4. 迁移代码现在在哪个分支/机器（本仓库 `apps/sdk/go/images` 下还没有 .c 文件）？合进来我按第 6 节改打包并回归。
