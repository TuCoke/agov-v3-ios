# iOS 穿透（frps 服务端 + frpc 手机端）

> 给 AgovHost 用的反向隧道：App 内 frpc 主动连接公网 frps，将手机本地端口映射出去。
> 本项目目前选择该连接方式；此前直连失败不等于 iOS 一律禁止普通 App 入站，
> frp 也不自动解决宿主后台挂起问题。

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
curl "http://<服务器IP>:18989/status"
```

## 五、App 内填写和修改配置

主界面右上角进入 **穿透设置**，填写服务器地址、连接端口、frps token、手机本地端口、公网映射端口、隧道名称，并选择是否启用 TLS。

- 默认地址 `49.235.187.13`，连接端口 `7000`，本地/公网端口均为 `18989`；完整调试 API 使用手机本地端口 `18990`。
- token 通过 Actions Secret `IOS_FRPS_TOKEN` 注入安装包，或由用户在 UI 输入并保存到本机 Keychain；Git 源码不含密钥。其他字段保存为 App 偏好设置。
- 保存后返回主界面点 **启动穿透**。配置不完整会打开设置页面。
- 已运行时不会重复启动进程。改配置后点 **停止穿透**，再点 **启动穿透**；仅保存不会偷偷重连。
- 启动时不再自动执行空参数的穿透探针，也不自动连接尚未确认的服务器配置。
- frpc 必需的 TOML、PID 与日志写到 `Documents/Tunnel`；TOML 含运行所需明文 token，权限为 `0600`。
- 多台手机使用不同的隧道名称、公网映射端口；服务器还需允许相应端口。

手机发起连接后，用“隧道状态”检查 frpc 日志。进程存在不代表服务端登录与代理注册成功，需要查看真实回执。

## 六、常见问题

| 现象 | 原因 |
|---|---|
| `缺少 serverAddr` | App 没拿到参数；在穿透设置中填写并保存（见第五节） |
| `token in login doesn't match` | 两边 token 不一致 |
| 连上又立刻断开 | 版本不匹配（客户端 0.67.0 ↔ 服务端版本不同） |
| 端口被占 | 同一 `remotePort` 已有别的设备在用，或 `allowPorts` 没放开 |
| 外网访问超时 | 云安全组没放行 `remotePort` |
