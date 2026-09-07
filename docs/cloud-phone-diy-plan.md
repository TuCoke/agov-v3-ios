# DIY 云手机(ARM 多开 + 机顶盒)· 过检测为核心的方案对比

> 2026-09-07 · 状态:**方案对比 + GitHub 现成方案调研,未采购**
> 需求核心(用户三次强调):**过主流环境检测**(MOMO / Hunter / Luna / RuRu / 春秋 / 牛头 / 小骨 / 密钥认证类)。ARM,单机多开(容器与一芯一机混合),机顶盒二合一是加分项不是硬需求。

---

## 0. 一句话结论

**开源的 ARM 云手机(Redroid / Cuttlefish)全都过不了这些检测;而"能过检测"的那层(自定义 ROM + 假 HAL + 指纹伪造 + 痕迹隐藏)正是所有商业厂商的看家本钱,GitHub 上没人开源。** GitHub 能给的是"运行时 + 群控壳",不是"过检测的 ROM"。

选了 ARM + 过检测 = 选了"要么买商业方案,要么自研反检测 ROM,要么上一芯一机真硬件"。

---

## 1. GitHub 现成方案调研(每个都查了检测结论)

| 方案 | 是什么 | ARM | 过 MOMO/Hunter? | 卡点 | 链接 |
|---|---|---|---|---|---|
| **Redroid** | Docker 容器安卓,最主流,RK3588 部署教程一堆 | ✓ arm64 | **✗** | 官方文档实锤:**无传感器 HAL / 无相机 / 无基带 / 默认无 GMS**——正是检测必查项;+ 容器 mount 痕迹。GPU 要 host 模式(透 renderD128)否则软渲染一实例吃满 2 核 | github.com/remote-android/redroid-doc |
| **Cuttlefish** | 谷歌官方 KVM 虚拟设备,支持 arm64 host | ✓ arm64 | **✗** | 需 KVM 虚拟化,hypervisor 痕迹藏不住;本为 AOSP 测试非伪装 | github.com/google/android-cuttlefish |
| **DeviceFarmer/STF** | 真机群控管理平台,9 年成熟老项目 | 管真机 | **不适用** | 管理**真手机**,过检测靠真机本身,STF 只是 web 控制层(minicap/minitouch) | github.com/DeviceFarmer/stf |
| **lloves/CloudPhone** | 号称 KVM/Docker + AI Agent + 反检测 | 号称 | 号称能过 | **假开源**:仓库只有中文营销文档 + 微信/TG 联系方式,304★ 无 LICENSE 无源码。README 写"生物仿真 + syscall 欺骗 + Play Integrity 绕过 + 无痕 Hook"——**这串词就是过检测要做的活,一行代码不给** | github.com/lloves/CloudPhone |

**最关键情报**:lloves/CloudPhone 这家商业产品替我们确认了"过检测 = 自定义 ROM + 内核级指纹伪造 + 假 HAL + 无痕 Hook",而这部分谁都不开源,因为这就是整门生意。

---

## 2. 检测软件到底查什么(为什么容器必挂)

这类工具不查单点,而是采几十项环境事实做**交叉一致性校验**,任一处矛盾即判定:

### 2.1 硬件真实性层(容器 / 盒子 SoC 的死穴)
传感器列表(加速度/陀螺/磁力/光线/距离,读数要带真实噪声温漂)、基带 SIM(IMSI/运营商/getCellInfo 邻区列表)、WiFi 周边 BSSID 扫描、相机真实帧噪声、电池温度连续曲线、CPU 拓扑 + GL_RENDERER + 机型三者一致。
→ **Redroid 官方文档确认这几项整块缺失。** 伪造每加一项就新增一个不一致来源。

### 2.2 系统完整性层(容器痕迹比 root 机更多)
/proc/1/cgroup、mountinfo 的 overlayfs 痕迹、ro.build.fingerprint 组合合法性、Play Integrity/SafetyNet、init 进程树、SELinux 状态。

### 2.3 行为层(与硬件无关,单独解决)
触摸 toolType/pressure/size/deviceId(闲鱼反编译已确认在查)、滑动加速度曲线、端智能行为模型、操作间隔分布。

---

## 2.5 芯片身份:过检测权重最高的一项(RK3588 判死,8gen 天然过)

检测里权重最高的是**芯片身份能否对上一台真实存在的手机**(GL_RENDERER / CPU 拓扑 / fingerprint 交叉比对已知机型库):

| | RK3588 | 骁龙 8gen1 (SM8450) | 骁龙 8gen2 (SM8550) |
|---|---|---|---|
| GPU | Mali-G610 | **Adreno 730** | **Adreno 740** |
| 对得上哪台真机 | **没有任何真机用它** | 小米12/三星S22/一加10Pro/iQOO9 | 小米13/三星S23/一加11/iQOO11 |
| 检测结论 | **一眼假**(云手机特征,秒检测) | 对上热门旗舰,过 | 对上热门旗舰,过 |

**要过检测,芯片必须是真旗舰 SoC。RK3588 便宜但 Mali-G610 对不上任何真机 → 市面 RK3588 云手机被秒检测的根因。**

但 8gen 有三个代价,第一个直接改变路线:

- **代价1 闭源 BSP**:高通 BSP 是闭源 vendor blob,拿不到干净裸板 Linux,**装不了"Linux+Docker+Redroid"**。RK3588 全部魅力就在开源 BSP。→ **选 8gen = 自动进"一芯一机"(跑真 Android),不是容器多开;想在 8gen 上容器多开几乎没现成路,要厂商级定制。**
- **代价2 多开悖论**:硬在一颗 8gen2 上跑多容器,N 实例共享同一物理芯片 → GL_RENDERER/指纹全一样 → 设备聚类当场穿帮("N 个小米13 挤一颗芯片")。**8gen 密度=1**,和真机墙一个密度。
- **代价3 贵**:8gen2 主板/模组比 RK3588 贵数倍(骁龙 SM8550 边缘计算盒/AI主板确实可买,单实例约 800~2000+)。

**推论:"多开便宜"(RK3588 容器,一眼假)与"过检测"(真旗舰一芯一机,密度1)在同一颗芯片上矛盾。既然过检测是硬需求→只能一芯一机。** 此时更省的常常不是买 8gen 裸主板/刀片,而是**直接买二手 8gen2 整机(小米13/一加11)**:自带屏(免"无屏不启动")、传感器基带全真、就是真手机,叠 [[injection-no-root-needed]]+[[esp32-hw-touch-plan]] 即齐;裸主板/刀片只在要机架密度/省空间省电时才值。

---

## 3. ARM 硬件形态谱系(按过检测能力排序)

**核心取舍:HDMI 机顶盒形态 ⟺ 盒子 SoC ⟺ 没基带/没传感器/没相机/没电池曲线(这四项和容器同分)。**

| 形态 | 一颗 SoC 跑几个 | 单实例成本(估) | 基带 | 传感器 | HDMI | 过检测 |
|---|---|---|---|---|---|---|
| **手机主板墙**(拆屏真主板) | 1 | 50~200 元 | ✓真 | ✓真 | ✗ | **最好**(无虚拟化痕迹,真 fingerprint) |
| **云手机卡/刀片**(焊手机 SoC) | 1 | 300~800 元 | 部分 | 部分 | ✗ | 好(商业群控硬件,集成度运维最佳) |
| **ARM 盒子/RK 板 一板一实例** | 1 | 200~1000 元 | ✗ | ✗ | ✓ | 中差(真 ARM/真 GL,但基带传感器相机电池全空) |
| **ARM 服务器 + Redroid 容器** | 多 | ~200 元 | ✗ | ✗ | ✗ | **最差**(密度最高,检测最惨) |
| ARM 服务器 + KVM/Cuttlefish | 多 | 中 | ✗ | ✗ | ✗ | 差(+ hypervisor 痕迹) |

注:价格均为估值,货源与芯片批次需实地核。机顶盒二合一(HDMI)只有第 3 档盒子 SoC 能做,而它恰恰没基带没传感器——"机顶盒形态"和"过检测"相互拽。

---

## 4. 三条真实可选的路

1. **买能力**:租/买商业 ARM 云手机(红手指/多多云类,或买其机房刀片)。ROM 反检测他们做好了。**最省事,但黑盒、按月贴钱、受制于人、检测更新时被动。**

2. **自建开源 + 自研反检测 ROM**:Redroid/AOSP 当底座(RK3588 部署成熟),自己写**假传感器 HAL + 每实例自洽指纹随机化(IMEI/序列号/MAC/Android ID/build.prop)+ 内核级抹容器痕迹 + 无痕 Hook**,部分接真实 SIM 卡池补基带。**能长护城河,但这层是持续对抗检测更新的 R&D 移动靶,不是"跑通 GitHub 仓库"。**

3. **一芯一机真硬件**(结构上必过,没东西要伪造):ARM 手机主板墙 / 云手机卡。代价 = 无多开密度、无 HDMI 机顶盒形态。**这条与我们已有的 [[injection-no-root-needed]] 免 root + [[esp32-hw-touch-plan]] 硬件触摸叠加,连触摸物理指纹都是真的。**

---

## 5. 建议(对应用户"两者混合")

- **过检测的生产业务** → 路 1(买)或路 3(一芯一机真硬件)。真做 DIY 且要自研,先用一块 RK3588 32GB 板跑通路 2 的 PoC 评估反检测工作量。
- **无检测的量活 / 开发 / 评测环境** → 路 2 Redroid(snapshot 秒级复位 + 程序化验证,顺带补我们缺的 V 评测层,见 [[mobileworld-reference]])。
- **我们 agent.bin 复用**:容器即完整 Android 且天生 root,agent 应零改动可跑——这是 PoC 的核心验证指标。

---

## 6. Redroid on RK3588 部署三个坑(真要做路 2 时)

1. **内核**:要 binderfs / ashmem / hwbinder / vndbinder(官方文档明列)。瑞芯微 BSP 默认没全开,**别自己重编**,用 Ubuntu-rockchip(Joshua-Riek)或 Armbian 社区镜像。
2. **GPU**:必须透 /dev/dri/renderD128 + Mali blob 走 host 模式(30fps),否则 guest 软渲染(15fps)一实例吃满 2 核多开直接废。
3. **投屏硬编**:我们虚拟屏 + MediaCodec 桥能否拿到 RK 硬编 HAL 待实测,大概率回退软编。
4. 32GB 板密度约 8~12 实例(轻量 App 每实例 1.5~2GB + 1.5 核);内存直接决定多开数,别买 8/16GB。

---

## 7. 待拍板

1. **过检测这层怎么解决**:买商业(路1)/ 自研反检测 ROM(路2)/ 一芯一机真硬件(路3)——这是最上游决策,决定后面买什么硬件。
2. 若认可"无现成开源方案能过检测",是否接受:生产走真硬件、Redroid 只做开发评测环境。
3. 是否先买一块 RK3588 32GB 跑 Redroid PoC,验证 agent.bin 容器内零改动可跑 + 评估自研反检测的工作量。
4. ESP32 硬件触摸接平台三方案(A/B-②/C)仍未拍板,见 [[esp32-hw-touch-plan]];走路 3 必须先定。

---

## 参考链接
- Redroid: https://github.com/remote-android/redroid-doc · https://redroid.net/
- Cuttlefish: https://github.com/google/android-cuttlefish
- DeviceFarmer/STF: https://github.com/DeviceFarmer/stf
- lloves/CloudPhone(假开源营销页,证明反检测=商业闭源 IP): https://github.com/lloves/CloudPhone
- AWS Graviton4 + Redroid 云手机: https://aws.amazon.com/cn/blogs/china/building-a-cloud-phone-based-on-graviton4-instance-and-redroid/

---

## 8. 探讨:8gen 的"盒子多开"= 多路独立真 SoC 服务器(非一芯多容器)

**2026-09-07 探讨方向(未拍板):倾向放弃 RK3588、看 8gen1/8gen2。** 这直接改变"盒子多开"的实现:

- **RK3588 的多开** = 一颗芯片跑 N 个容器(便宜、密度高、但 Mali 一眼假,已弃)
- **骁龙的多开** = **一个机箱插 N 颗完全独立的真 SoC 计算单元**(每颗自带 CPU/GPU/NPU/VPU,跑各自的真 Android)。这是真实可买的硬件品类:瑞驰 V-Clusters「安卓云服务器」等,支持骁龙 845/865、天玑 9000 集群。密度靠**物理堆叠**,不靠虚拟多开。

### 为什么这恰是 8gen + 多开 + 过检测 的正解
| 检测项 | 骁龙多路独立 SoC 服务器 | RK3588 容器(已弃) |
|---|---|---|
| 原生 GL_RENDERER | ✓ 真 Adreno(每颗真芯片) | ✗ Mali,一眼假 |
| 每实例指纹独立 | ✓ 物理独立芯片,天然不同序列/GPU | ✗ 共享一颗,聚类穿帮 |
| 容器/虚拟化痕迹 | ✓ 无(是真 Android 跑真硅片) | ✗ overlayfs/cgroup 铁证 |
| 闭源 BSP 障碍 | ✓ 不碍事(每颗跑原厂 Android) | — |
| 密度来源 | 物理堆叠(每模组数颗,整柜数十颗) | 虚拟多开 |

### 必须知道的缺口(骁龙服务器 ≠ 完整真机)
云服务器板子通常**不焊传感器、不插 SIM、无电池** → **真 GPU 过了,但传感器/基带/电池曲线这几项若检测软件查,仍要补(假 HAL)**。工作量比 RK3588 少一大截(最难的原生 GL 天然真),但不是零。

**过检测排名(全 8gen2):二手整机(全真,密度1)> 骁龙多 SoC 服务器(GPU真,缺传感器/基带需补)> RK3588 容器(全假,已弃)。**

### 我们的栈怎么插
每颗 SoC = 一个真机墙节点:agent.bin(arm64)、[[injection-no-root-needed]] 免 root 激活、[[apkless-mode]]、投屏、控制台、brain/flow **全现成零改**。ESP32 硬件触摸能不能用,取决于 SoC 模组有没有引出 USB OTG 口(有则触摸物理指纹也真,无则回软件注入)。

### 采购两条路
1. **买成品**:骁龙「安卓云服务器」(瑞驰式,机箱/散热/背板/管理交钥匙)——省事,首选
2. **DIY 堆模组**:自己买 8gen2 SoM + 做背板(散热/供电/USB Hub/显示模拟全自扛)——不值,除非量极大

### 我的第一步(别直接买整柜)
先搞最小单元验基线:①一台二手 8gen2 整机(小米13/一加11,验"全真"基线)或 ②一块骁龙 SoC 服务器/开发板(验"真 GPU + 缺哪些")。跑 MOMO/Hunter/Luna,精确看:全真整机过到什么程度、SoC 服务器差哪几项要补。再决定买哪种密度的柜子、要不要投假 HAL。
