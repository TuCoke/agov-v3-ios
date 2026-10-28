---
name: goland-no-redis-default
description: "go_luntan/go_spider 默认不能依赖 Redis(大多用户没有),缓存默认进程内存,Redis 只做显式开启的可选项"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 2d367a6c-c4e9-48e1-805e-dddf48fdf65b
  modified: 2026-09-25T16:42:58.630Z
---

go_luntan 爬虫及 go_spider 框架:**默认不用 Redis**,因为大多用户没有 Redis(用户 2026-09-26 两次强调:框架里引入 redigo 被叫停;代理缓存也要求默认不走 Redis)。

**Why:** 用户机器/部署环境普遍没有 Redis;依赖它会让程序跑不起来或每次调用卡连接超时。
**How to apply:** 缓存、去重、队列一律默认进程内存实现;需要 Redis 的做成显式开关(如环境变量 PROXY_CACHE=redis)才启用;框架核心 go.mod 不加 Redis 依赖。相关:[[no-go-build-in-goland]]
