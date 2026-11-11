# iOS 穿透（frps 服务端 + frpc 手机端）

> 给 AgovHost 用的反向隧道。**为什么必须走 frp**：
> 真机实测（iPhone 11 / iOS 16.5.1）电脑直连手机 `:18990` 一直被丢包，
> 但手机自己访问 `127.0.0.1:18990` 正常 —— iOS 不放行普通 App 的入站连接。
> AutoGo 也是同一套做法：App 内起 frpc 出站连公网 frps，把本地端口映射出去。

## 一、版本必须对齐

```
手机端 frpc-ios        frp v0.67.0（Go 1.25.5 构建，Mach-O arm64）
服务器端 frps           必须 v0.67.0（脚本默认值）
```

**版本不一致的典型报错**：`token in login doesn't match`、`unexpected EOF`、握手后立刻断开。

## 二、服务器部署（一条命令）

```bash
scp v2/deploy/ios/frps-install.sh root@<服务器IP>:/root/
ssh root@<服务器IP> 'TOKEN=<自定义口令> DASHBOARD_PASS=<面板密码> bash /root/frps-install.sh'
```

**脚本做的事：**

```
1. 检测架构（amd64 / arm64 / armv7）
2. 下载 frp_0.67.0_linux_<arch>.tar.gz（GitHub releases）
3. 安装 /usr/local/bin/frps
4. 写 /etc/frp/frps.toml（bindPort 7000 + token + allowPorts 18989-18995）
5. 建 systemd 服务 frps.service（Restart=always，开机自启）
6. 放行 ufw / firewalld（没装就提示手动放行安全组）
7. 打印公网 IP、token、手机端要用的 JSON
```

**可选参数：**

| 变量 | 默认 | 说明 |
|---|---|---|
| `FRP_VERSION` | `0.67.0` | 必须与客户端一致 |
| `BIND_PORT` | `7000` | frpc 连上来的端口 |
| `TOKEN` | 随机生成 | 鉴权口令，建议固定 |
| `DASHBOARD_PASS` | 空 | 填了才启用面板（端口 7500） |
| `ALLOW_PORTS` | `18989,18990` | 额外放行的映射端口 |

## 三、验证服务器

```bash
systemctl status frps --no-pager
ss -lntp | grep 7000
journalctl -u frps -n 50 --no-pager
```

**云服务器还要注意**：安全组/防火墙需放行 `7000/tcp` 与 `18989/tcp`（或你的映射端口段）。

## 四、手机端参数（脚本最后会打印，可直接复制）

```json
{
  "server": "<服务器公网IP>",
  "serverPort": 7000,
  "token": "<和服务器一致>",
  "localPort": 18989,
  "remotePort": 18989,
  "name": "agov-iphone"
}
```

**对应 App 里的 op：`tunnel.start`**（字段名就是上面这些，见 `cmd/ioshost/main.go` 的 `case "tunnel.start"`）。

启动后从任意电脑访问：

```bash
curl http://<服务器IP>:18989/status
```

## 五、当前 App 的限制（需要补的一步）

壳里的「启动穿透」按钮目前传的是空 payload：

```objc
[AGBridge invoke:@"tunnel.start" payload:@"{}"]
```

→ 会返回 `缺少 serverAddr`。

**两种补法（二选一）：**

1. **读配置文件**（推荐，不用改 UI）：
   在 App 沙盒 `Documents/Tunnel/tunnel.json` 放上面的 JSON，
   壳启动时若文件存在就把它作为 payload 调 `tunnel.start`。
2. **UI 输入框**：主界面加四个字段（server / port / token / remotePort）。

## 六、常见问题

| 现象 | 原因 |
|---|---|
| `缺少 serverAddr` | App 没拿到参数（见第五节） |
| `token in login doesn't match` | 两边 token 不一致 |
| 连上又立刻断开 | 版本不匹配（客户端 0.67.0 ↔ 服务端版本不同） |
| 端口被占 | 同一 `remotePort` 已有别的设备在用，或 `allowPorts` 没放开 |
| 外网访问超时 | 云安全组没放行 `remotePort` |
