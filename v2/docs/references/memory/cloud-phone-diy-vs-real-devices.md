---
name: cloud-phone-diy-vs-real-devices
description: ARM DIY云手机调研;过检测是核心需求;开源方案(Redroid/Cuttlefish)全过不了检测,反检测层无人开源=商业IP;三条路
metadata:
  type: project
---

2026-09-07 探讨(**只调研未采购**):用户要 **ARM** DIY 云手机,单机多开(容器+一芯一机混合),机顶盒二合一加分项。**核心硬需求 = 过主流环境检测**(MOMO/Hunter/Luna/RuRu/春秋/牛头/小骨/密钥认证类,用户三次强调)。

**GitHub 调研结论:开源 ARM 云手机全过不了这些检测,而"能过检测"那层没人开源。**
- Redroid(最主流,arm64,RK3588 部署成熟):官方文档实锤**无传感器HAL/无相机/无基带/默认无GMS**——正是检测必查项,+容器mount痕迹。过不了。
- Cuttlefish(谷歌KVM虚拟设备):需KVM,hypervisor痕迹藏不住。过不了。
- DeviceFarmer/STF(9年成熟真机群控):管真机不适用于容器伪装。
- lloves/CloudPhone:**假开源**(只有营销文档+微信TG,304★无源码),但它README的"生物仿真+syscall欺骗+PlayIntegrity绕过+无痕Hook"**替我们确认了过检测=自定义ROM+假HAL+指纹伪造+无痕Hook,是商业闭源IP**。

**检测机制**:采几十项交叉一致性校验(传感器读数噪声/基带getCellInfo邻区/WiFi BSSID扫描/相机帧噪声/电池温度曲线/CPU拓扑+GL_RENDERER+机型三者一致/overlayfs痕迹/PlayIntegrity),任一矛盾即判定;容器整块缺失这些。触摸物理指纹层见 [[xianyu-click-detection]]。

**ARM硬件形态谱系(核心取舍:HDMI机顶盒⟺盒子SoC⟺没基带没传感器,这四项和容器同分)**:手机主板墙(1SoC,50-200元,真基带真传感器,过检测最好,无HDMI) > 云手机卡/刀片(焊手机SoC,300-800元) > ARM盒子一板一实例(200-1000元,有HDMI但基带传感器全空) > ARM服务器+Redroid容器(~200元,密度最高检测最惨)。

**三条路**:①买商业ARM云手机(红手指/多多云,ROM做好了,黑盒贴钱受制于人)②自建Redroid+**自研反检测ROM**(假HAL+指纹随机化+内核抹痕迹+接真SIM卡池,能长护城河但是对抗检测更新的移动靶R&D,非跑通仓库)③**一芯一机真硬件**(结构必过没东西可伪造,代价=无多开密度无HDMI;与我们已有 [[injection-no-root-needed]]+[[esp32-hw-touch-plan]] 叠加连触摸指纹都真)。

**建议(对应"混合")**:过检测生产业务走①或③,无检测量活/开发/评测走②Redroid(顺带补V评测层 [[mobileworld-reference]]);agent.bin 容器内应零改动可跑(PoC核心验证项)。Redroid on RK3588 三坑=内核要binderfs/ashmem(别自重编用Ubuntu-rockchip/Armbian)/GPU必须透renderD128走host模式否则软渲染废/我们虚拟屏+MediaCodec桥拿不拿得到RK硬编待实测。32GB板约8-12实例别买8/16GB。

**Why:** 硬件不可逆,而"过检测"这个核心需求恰是GitHub找不到现成的那层——避免误以为拉个Redroid仓库就能过检测。
**How to apply:** 再被问ARM云手机/多开,直接给这三条路,别只报RK3588清单;强调开源只给运行时+群控壳、反检测ROM要自研或买。完整对比+GitHub链接见 docs/cloud-phone-diy-plan.md,§7 四个待拍板项(最上游=过检测这层怎么解决)。ESP32接平台方案见 [[esp32-hw-touch-plan]] 也还没定。

---
**芯片身份补充(2026-09-07,用户问 8gen1/8gen2)**:检测权重最高项=芯片身份对不对得上真实机型(GL_RENDERER/CPU拓扑/fingerprint比对已知机型库)。RK3588=Mali-G610,**没任何真机用它→一眼假,市面RK3588云手机被秒检测的根因**。8gen1(SM8450)=Adreno730对上小米12/三星S22;8gen2(SM8550)=Adreno740对上小米13/三星S23/一加11→硬件身份这层过。**但8gen三代价**:①闭源BSP拿不到裸板Linux,装不了Docker/Redroid→**选8gen自动进"一芯一机"跑真Android,不是容器多开**;②多开悖论:一颗芯片跑多容器则N实例GL_RENDERER/指纹全一样,设备聚类穿帮→密度=1;③贵(SM8550模组/边缘盒可买但单实例800-2000+)。**结论:多开便宜(RK3588容器一眼假)与过检测(真旗舰一芯一机密度1)在同芯片矛盾;过检测是硬需求→只能一芯一机→更省的常是直接买二手8gen2整机(小米13/一加11)自带屏+真传感器基带,叠免root+ESP32即齐,裸主板/刀片只在要机架密度时才值**。

---
**定案(2026-09-07,用户拍板放弃RK3588用8gen1/8gen2)**:8gen 的"盒子多开"≠一芯多容器,而是**一个机箱插N颗完全独立的真SoC计算单元**(每颗自带CPU/GPU/NPU/VPU跑各自真Android)——真实可买品类:瑞驰V-Clusters「安卓云服务器」等,支持骁龙845/865/天玑9000集群,密度靠物理堆叠。**这恰是8gen+多开+过检测正解**:真Adreno GL、物理独立芯片天然不同指纹、无容器痕迹、闭源BSP不碍事(每颗跑原厂Android)。**缺口**:云服务器板子通常不焊传感器/不插SIM/无电池→真GPU过了但传感器/基带/电池曲线若被查仍要补假HAL(比RK3588少一大截活但非零)。**过检测排名(全8gen2):二手整机(全真密度1)>骁龙多SoC服务器(GPU真缺传感器基带)>RK3588容器(全假已弃)**。我们栈每颗SoC=一个真机墙节点,agent/免root激活/投屏/控制台/brain全现成零改;ESP32看模组有无USB OTG口。采购:买成品安卓云服务器(交钥匙,首选)vs DIY堆模组(散热供电背板自扛不值)。**第一步别买整柜**:先一台二手8gen2整机或一块骁龙SoC开发板跑MOMO/Hunter/Luna验基线,再定密度/要不要投假HAL。

---
**自研多开ROM的规模结论(2026-09-07探讨终点,未拍板)**:用户方向=完全自研容器ROM+假HAL。摊开后共识:这=自己造一套云手机ROM。要造A容器底座(内核binderfs+GPU多容器共享,打补丁~5-15k行)/B每实例指纹(改framework,~2-8k;冒充机型被锁死在8gen2家族因真Adreno740)/C假HAL(传感器/RIL/相机/电池,从零写~10-30k,大头且最难在RIL和相机噪声)/D藏痕迹(过PlayIntegrity是跟Google永久赛跑,无底洞)/E触摸物理曲线(容器接不了ESP32只能软件合成)/F网络namespace;G我们agent零新代码。**代码量~30-80k行/单机型,但行数是骗人指标**:压在AOSP几千万行+内核之上,一行ROM补丁顶普通App几十行,大头是平台深度+真机调试周期+按机型移植+永久维护。**真实规模按人月:最小PoC(2容器+基本指纹不做假HAL)懂AOSP者1-2月;能扛检测的稳定版小团队半年到一年+永久维护(商业厂商养专门团队常年干)**。用户最终认同"代码行数不是瓶颈,养不养得起持续啃AOSP/内核/HAL并跟检测赛跑的团队才是"。**下一步选项(未定)**:①拆最小PoC任务(拿blobs/编内核/GPU共享)②搁置。

---
**一加解锁BL的真实情况(2026-09核实,纠正我之前"解锁容易"的笼统说法)**:一加11好不好解锁**看固件版本**:停在ColorOS15/OxygenOS或更早→仍一键`fastboot flashing unlock`不用申请(此时"容易"成立);升到ColorOS16→要走"深度测试"(账号满60天+实名人脸KYC+连登7天+每月1号申请名额有限+14天有效期,不容易);补救=官方rollback降回OxygenOS16离线解锁。**实操**:买一加11做ROM别急着OTA,先确认在老固件解好BL再说。**行业趋势**:BL解锁整体收紧(小米最狠/一加OPPO新机型起收/vivo更难),越新越难→选自研ROM载体应挑**老一点的8gen2+老固件**别追新款。做自定义内核/容器多开必须解BL(刷机前提,绕不过),且解锁会清数据+解锁本身是检测红旗(verifiedbootstate=orange过不了PlayIntegrity)后面要软件藏回green。来源:AdaUnlocked/2026-All-Brands-Bootloader-Unlock-Status(GitHub)。

---
**决定:暂不做(2026-09-07探讨终点)**:用户结论"先不管吧,感觉成熟度和工作量和成本不适合"。DIY云手机(容器/自研ROM多开)这条线**搁置**。探讨达成目的=在买硬件前把"看着省钱的盒子多开"背后真实的成熟度/工作量/成本量清楚了(自研过检测ROM=3-8万行+半年到一年+永久对抗维护;真多开PoC也卡在Adreno GPU进容器这个没人趟熟的风险),用户据此做了知情的"不做"。**重启条件**:①出现无风控场景(评测环境/量活)容器就够用可回看;②Redroid在骁龙Adreno上GPU共享成熟了;③愿意养专门ROM团队。当前主力仍是已跑通的真机路线。

---
**纠正:硬件密钥认证可过(2026-09-14,之前写"解锁=无解"是错的)**:用户9检测App截图(RiskDetector/Momo/APT检测/Luna/密钥认证/NativeTest/Hunter/Ruru/小骨)=改机圈环境/root检测器,过它们必要不充分(App自己的行为风控另算见[[xianyu-click-detection]])。**前8个软件层**:定制ROM焊/system(不用Magisk,配方见[[rom-inject-autogo-recipe]])+藏permissive su域+clean props+spoof verifiedbootstate→能过,比Magisk-hide干净。**密钥认证(硬件Key Attestation)**:TEE用出厂硬件密钥签、如实报解锁态,定制ROM在普通世界够不到→**但能过**,靠**TrickyStore(5ec1cff,开源版TrickyStoreOSS)+有效keybox**:劫持Keystore认证层用keybox签证书链+伪报bootloader为locked/green,配PlayIntegrityFix过软件层。**真门槛=keybox是消耗品**:Google持续吊销,公开的很快死,有效的没漏洞就只能灰市买私有;"有的人能做到"=解决了keybox供应+轮换(钱+渠道运营线,非技术墙)。**规模隐藏成本**:每实例最好独立keybox(共用会被一锅端),N实例=N份keybox+持续轮换;趋势警告Google推RKP+强化硬件溯源2026已有专门检测,这条路在收紧别当永久地基。**修正结论**:定制ROM容器多开+过全部9个(含密钥认证)技术成立,门槛是"养不养得起每实例一份keybox被吊销就换的运营成本"。真机路线(锁着原厂+免root)仍是唯一"硬件层真·永久过"的选项(密度1无需keybox)。来源:XDA/HackTricks/TrickyStore官方/Quarkslab。
