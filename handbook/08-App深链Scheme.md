# 08 · App 深链(URL Scheme)速查

> **为什么要这个**:深链能绕开 UI 导航。闲鱼脚本用 `fleamarket://simple_post/?desc=` 直达发布页,
> 省掉五六步点击——**少五六步就是少五六个失败点**。同理小红书搜索直达能把
> 「点搜索框 → 输入 → 点搜索按钮」三步压成一步。
>
> ⚠️ **本页内容来自网络资料,不是我们验证过的。** scheme 随 App 版本变动,
> 上真机前务必按最后一节验一遍。

---

## 小红书 `xhsdiscover://`

### 首页与频道

| 用途 | Scheme |
|---|---|
| 主页 | `xhsdiscover://home` |
| **发现流(推荐)** | `xhsdiscover://home/explore` |
| 关注列表 | `xhsdiscover://home/follow` |
| 同城列表 | `xhsdiscover://home/localfeed` |
| 商城 | `xhsdiscover://home/store` |

### 内容详情

| 用途 | Scheme |
|---|---|
| **图文笔记** | `xhsdiscover://item/{id}` |
| **视频笔记** | `xhsdiscover://item/{id}?type=video` |
| 视频作品页 | `xhsdiscover://video_feed/{id}` |

另有版本差异写法(注意 `xhsdiscover` 与 `xhsdiscover**y**` 不同):

```
Android:  xhsdiscovery://note?noteId=6483db67000000001303ab3f
iOS:      xhsdiscover://detail?noteId=6483db67000000001303ab3f
```

### 搜索

| 用途 | Scheme |
|---|---|
| **搜索结果页** | `xhsdiscover://search/result?keyword=红烧肉` |

### 消息与个人

| 用途 | Scheme |
|---|---|
| 收到的评论和@ | `xhsdiscover://message/comments` |
| 收到的赞和收藏 | `xhsdiscover://message/collections` |
| 新增关注 | `xhsdiscover://message/followers` |
| 编辑资料 | `xhsdiscover://me/profile` |
| 通用设置 | `xhsdiscover://general_setting/` |
| 账号与安全 | `xhsdiscover://account/bind/` |
| 分享给用户 | `xhsdiscover://choose_share_user` |

### ❗ 发布入口没找到

闲鱼有 `fleamarket://simple_post/` 直达发布页,**小红书没搜到对应的**。
很可能它没对外暴露发布深链,或藏在内部路由里。**发布这一步目前仍需走 UI 点击。**

---

## 深链在我们业务里的实际价值

不是所有场景都用得上,关键看**目标 ID 事先知不知道**:

| 场景 | 能否用深链 | 说明 |
|---|---|---|
| 搜索关键词 | ✅ **很值** | 一步顶三步;真机实测那次就花了 3 步在搜索上 |
| 进入推荐流 | ✅ 值 | `home/explore` 可跳过启动页/开屏广告/弹窗 |
| 打开指定笔记 | ⚠️ 需先有 id | "浏览推荐流"是探索性的,事先没 id,仍要 `observe` + `tap_element` |
| 发布笔记 | ❌ | 没有可用入口 |

**结论**:深链是 UI 操作的**加速器**,不是替代品。对我们这种"探索型"任务
(浏览、种草、看评论),主要收益在入口环节。

---

## 怎么自己提取(比抄网上的可靠)

网上流传的列表往往过时或混版本——`xhsdiscover` / `xhsdiscovery` 两种写法并存就是证据。
**权威来源是 APK 里注册的 `intent-filter`。**

### 用我们的工具

```powershell
# 从设备上已装的 App 提取(自动 pull APK)
.\tools\extract-scheme.ps1 -Package com.xingin.xhs

# 或直接解析本地 APK
.\tools\extract-scheme.ps1 -Apk D:\xhs.apk

# 多设备时指定
.\tools\extract-scheme.ps1 -Package com.xingin.xhs -Serial 63dfa249
```

依赖 Android SDK build-tools 里的 `aapt`(本机在 `C:\Users\Public\android-sdk\build-tools\`)。

### 手动方式

```bash
# 看 App 注册了哪些 scheme
adb shell dumpsys package com.xingin.xhs | grep -iE "scheme|android.intent.action.VIEW" -A3

# 或从 APK 直接读 manifest
aapt dump xmltree base.apk AndroidManifest.xml | grep -iE "scheme|host|path"
```

### 局限:manifest 看不全

很多 App 在 manifest 里**只注册一个 scheme**,具体路径在代码里二次分发
(`switch (uri.getHost())` 之类)。这部分要反编译(jadx/apktool)看路由表才拿得到。
所以「manifest 里没有」不等于「不支持」。

---

## 验证方法(必做)

提取出来的不一定真能跳,逐条实测:

```bash
adb shell am start -a android.intent.action.VIEW -d "xhsdiscover://search/result?keyword=红烧肉"
```

跳成功 = 界面确实到了目标页(不是停在首页)。验证通过后,在我们这边直接用 MCP 的
`open_url` 工具即可,不需要新增能力。

---

## 其他 App

| App | Scheme | 已知入口 |
|---|---|---|
| 闲鱼 | `fleamarket://` | `fleamarket://simple_post/?desc=…` 直达发布页(**已实跑验证**) |
| 微信 | `weixin://` | — |
| 抖音 | `snssdk1128://` | — |
| 快手 | `kwai://` | — |

---

## 资料来源

以下均为网络资料,仅作线索,**以自行提取和真机验证为准**:

- [小红书 (RED) URL Scheme 最全指南](https://blog.csdn.net/weixin_48141487/article/details/148844320)
- [小红书 Scheme 规范详解](https://blog.csdn.net/weixin_38337609/article/details/138202537)
- [常见 app 跳转 scheme 整理(GitHub Gist)](https://gist.github.com/h1code2/d32252836c85eef6c2f4c9340c652f38)
- [小红书可用的 scheme 地址](http://www.feiyunjs.com/3598.html)
