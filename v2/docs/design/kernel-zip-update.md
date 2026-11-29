# 内核 zip 更新包 + 版本切换 方案

> 目标：设备上**不再卸载重装**。导入一个 zip 更新包即可升级；保留历史版本，可随时切回。
> 现状基础：`v2/agent/selfupdate` 已有 A/B 双槽（`/data/local/tmp/autogov2/{active, slot_a, slot_b}`）、
> `applyToSlot` 写备槽、`update.pending` 在途标记、`rollbackSlotIfPending` 回滚。本方案在其上扩展。

---

## 1. 包格式

```
autogov-kernel-<version>.zip
├─ manifest.json
├─ agent.bin
├─ libs/                     # 与 bin 配套的 .so（ABI 必须一致）
│   ├─ libagovkit.so
│   ├─ libyolo.so
│   ├─ libppocr.so
│   └─ libc++_shared.so
├─ bridge/utils.dex          # 可选：框架桥
└─ payload/                  # 可选：RC 资源/字典/模型
```

`manifest.json`：

```json
{
  "schema": 1,
  "kind": "kernel",
  "version": "20261130010101",
  "abi": "arm64-v8a",
  "android": { "minSdk": 24, "maxSdk": 35 },
  "protocol": { "min": 2, "max": 3 },
  "files": [
    { "path": "agent.bin", "size": 20971520, "sha256": "..." },
    { "path": "libs/libagovkit.so", "size": 42728, "sha256": "..." }
  ],
  "signature": "ed25519:<base64>"
}
```

- 签名覆盖「去掉 signature 字段后的规范化 JSON」+ 所有文件 sha256
- 公钥**编译进当前内核**（支持多把，便于轮换）
- 版本号沿用现有时间戳格式（`protocol.CompareKernelVersions` 已能比较）

### 校验规则（拒绝优先）

| 检查 | 失败处理 |
|---|---|
| schema/kind/version 格式 | 拒绝 |
| 签名（远程 + 本地导入都验） | 拒绝 |
| 每个文件 sha256 | 拒绝 |
| ABI 与设备不符 | 拒绝 |
| minSdk/maxSdk 不符 | 拒绝 |
| protocol 区间不覆盖当前内核 | 拒绝（提示先升级桥接版本） |
| 解压总量 > 200 MB / 文件数 > 500 / 单文件 > 100 MB | 拒绝（zip 炸弹） |
| 含绝对路径 / `../` / 符号链接 | 拒绝 |

---

## 2. 安装流程（导入 zip）

```
选择 zip
  → 读 manifest、校验签名与哈希（边读边算，不落盘临时副本）
  → 版本策略：升级=允许；同版本=提示；降级=仅“手动切换”允许（带警告）
  → 解到 staging-<ver>/（在 autogov2 下，同一文件系统，便于硬链接）
  → 当前“备槽”若已有旧版本：归档到 versions/<oldver>/（硬链接）
  → 清空备槽 → 落新版本（bin + libs + dex + payload）
  → 写 update.pending（来源槽/旧版本/新版本）
  → 改写 active 指针 → 重启内核
  → 启动后 30 秒健康检查（注册成功 + 心跳 + 版本回报）
       ├─ 通过：删除 pending，提示“已切换到 <ver>”
       └─ 失败：自动回滚（active 改回原槽），上报失败原因
```

关键点：**换一整套文件 = 改一个指针**，失败时 `active` 没变，天然原子。

---

## 3. 版本仓库与“随意切换”

```
/data/local/tmp/autogov2/
├─ active                    # "a" / "b"
├─ slot_a/  slot_b/          # 两个运行槽（bin+libs+dex）
├─ versions/<version>/       # 归档：装过的每个版本一份
│   ├─ agent.bin, libs/, manifest.json
├─ staging-<ver>/            # 解包临时区（完成后删除）
└─ update.pending
```

- 归档用**硬链接**（同一分区，不额外占空间）；跨分区才退化为复制
- 切换版本 = 把 `versions/<ver>/` 硬链接进备槽 → 写 active → 重启（无需重新下载/导入）
- 保留策略：默认「当前 + 最近 3 个」，超出自动清理；可在控制台配置
- 磁盘预算：单版本约 25 MB（4 个 .so 中最大的 ~6 MB）→ 5 个版本约 125 MB

CLI（放进 agov，便于本地/远程共用）：

```
agov kernel list                  # 列出槽内/归档版本，标出当前
agov kernel install <zip>         # 校验 + 装到备槽 + 切换 + 重启
agov kernel switch <version>      # 切到已归档的某版本
agov kernel rollback              # 切回上一次确认可用的版本
agov kernel prune --keep 3        # 清理归档
```

---

## 4. 与现有 selfupdate / 服务端的关系

- 现有 `Pkg{Arch,URL,SHA256,Version}` 只支持**单个 bin**；新增 `ZipPkg{URL/SHA256/Version/Signature}` 和 `ApplyZip()`，内部复用 `applyToSlot` 的 pending/rollback 逻辑
- 协议 `kernel_update` 增字段：`packageKind`（bin|zip）、`size`、`signature`、`abi`
- 服务端：
  - 上传：后台传 zip 到 `/opt/autogo-server/kernels/<version>/`，入库（version/abi/minSdk/size/sha256/signature）
  - 分发：设备详情页选「升级到 X」→ 下发 URL+sha+签名；支持按标签/租户灰度
  - 切换：下发 `kernel_switch`（本地执行，不重新下载）
  - 回滚：一键切回上一版本（审计记录操作人）
- 兼容：老内核收到 zip 包 → 返回「请先升级到 >= X」（服务端按版本过滤，不推给老内核）

---

## 5. 与 OpenCV 迁移的联动（打包侧必改）

`images` 改成 cgo 编译 C 源码、不再链接 OpenCV 后：

| 项 | 现在 | 迁移后 |
|---|---|---|
| 模板 `resources/libs/<abi>` | 5 个 .so（含 libopencv_java4.so） | 4 个（去掉 opencv） |
| 体积 | arm64 −22.6 MB / x86_64 −55.8 MB | 便携包 473 MB → 约 370 MB |
| `cmd/agov` 的 CGO_LDFLAGS | `-lagovkit -lopencv_java4 -lyolo -lppocr -llog` | 去掉 `-lopencv_java4` |
| 校验脚本 | libs 清单写死 5 个 | 改为按 manifest/目录动态校验 |
| 兼容性 | 新 bin 依赖旧 .so 集合 | **版本包必须自带配套 libs**（这正是 zip 包要解决的） |

> 注意：这批改动目前不在 `origin/v2`（本地/远端都没有 images 的 C 实现提交）。合并进来后，
> 我这边同步改模板 libs、agov 链接参数与打包脚本，并按新清单重打便携包。

---

## 6. 实施阶段

| 阶段 | 内容 | 预估 |
|---|---|---|
| P0 | zip 格式 + manifest + 签名/哈希校验 + `ApplyZip` 落备槽 + `agov kernel install/switch/list` | 2–3 天 |
| P1 | 健康检查 + 自动回滚 + 多版本归档/清理 + 磁盘预算 | 2 天 |
| P2 | 服务端上传/入库/分发/灰度 + 控制台版本列表（切换、回滚） | 2–3 天 |
| P3 | 灰度发布、升级成功率/回滚率监控、失败样本上报 | 1–2 天 |

---

## 7. 风险与待定

1. **签名密钥托管**：建议 ed25519，公钥数组编译进内核；私钥只在发布机（脚本签名），丢失可轮换
2. **legacy 迁移**：无槽位老布局首次启动 → 判定为 legacy，装进 `slot_a` 并写 `active=a`
3. **Magisk 模块**：模块只放启动脚本与权限，zip 只改 `autogov2/` 内容，不触碰 `/data/adb/modules`
4. **iOS**：WDA/ipa 的更新路径不同，本方案先只覆盖 Android
5. **降级语义**：远程只允许升级；降级/切换仅用户手动，记审计并提示“可能不兼容当前服务端”
6. **磁盘不足**：安装前预检（需要 ≈ 2× 包解压后大小），不足直接拒绝并提示清理哪个版本
