# 在公网 VPS 上部署 frps(frp 服务端)

**作用**:让外网的手机 agent 能连到你**本机**跑的 Go 云控 server。
拓扑:`手机 ─ws─> [VPS: frps:7000] ══隧道══ [本机: frpc → Go server:9091]`

> 前提认知:frps 是**中转**,手机看视频的数据会经 VPS 转发(穿透 = 能连上,≠ 省流量)。
> 控流量靠"主要跑自动化(截图便宜)+ 看视频时降码率 + 按需看",不是靠 frp。

本目录文件:`frps`(Linux/amd64 二进制,v0.70.0) · `frps.toml`(配置) · `autogo-frps.service`(systemd)

---

## 1. 传上 VPS
在本机(Git Bash / PowerShell)里:
```
ssh root@<VPS_IP> "mkdir -p /opt/autogo-frp"
scp frp/frps frp/frps.toml frp/autogo-frps.service root@<VPS_IP>:/opt/autogo-frp/
```

## 2. 改配置(在 VPS 上)
```
cd /opt/autogo-frp
chmod +x frps
openssl rand -hex 16          # 生成一个强 token,复制下来
vi frps.toml                  # 把 auth.token 换成上面生成的;面板 password 也改掉
```
**记住这个 token**,本机 frpc 要用同一个。

## 3. 放行端口(两处都要,少一处都连不上)
```
# ① VPS 系统防火墙(Ubuntu ufw 为例)
ufw allow 7000/tcp    # frpc 建隧道
ufw allow 9091/tcp    # 手机/浏览器访问的业务口
ufw allow 7500/tcp    # frps 面板(可选)
```
**② 云厂商安全组**(阿里云/腾讯云控制台的"安全组/防火墙"页)同样放行 `7000`、`9091`、`7500`。
—— 这步最容易漏,漏了从外面死活连不上。

## 4. 先手动跑通测一下
```
./frps -c frps.toml
```
看到 `frps started successfully` 即成功。浏览器开 `http://<VPS_IP>:7500`(admin / 你设的密码)能看到面板。
`Ctrl+C` 停掉。

## 5. 设成常驻(systemd,开机自启 + 崩溃重启)
```
cp autogo-frps.service /etc/systemd/system/
systemctl daemon-reload
systemctl enable --now autogo-frps
systemctl status autogo-frps      # 应是 active (running)
journalctl -u autogo-frps -f      # 实时看日志
```

## 6. 下一步(本机 frpc)
frps 起来后,本机要:①跑 frpc 连上它、把本机 9091 穿出去;②跑我们的 Go server;
③手机 `deploy.bat` 里 `set FRPC=ws://<VPS_IP>:9091/agent` 刷机。
**frpc 那一包我另外给你。**

---
**验证 frps 好了没**:`http://<VPS_IP>:7500` 面板能打开 = frps 通、端口放行对了。
此时还没有隧道(本机 frpc 未连),Proxies 里是空的,正常。
