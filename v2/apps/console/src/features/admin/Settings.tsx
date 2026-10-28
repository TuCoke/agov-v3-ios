import { useState } from 'react'
import { useStore } from '../../app/store'
import { Credentials } from '../integrations/Credentials'

// 顶层系统设置弹层。目前:公网地址(frpc)。配好后设备详情可"切到公网"。
export function Settings() {
  const settings = useStore((s) => s.settings)
  const setSettings = useStore((s) => s.setSettings)
  const setSettingsOpen = useStore((s) => s.setSettingsOpen)
  const reconnect = useStore((s) => s.reconnect)
  const [frpc, setFrpc] = useState(settings.frpcUrl)
  const [token, setToken] = useState(settings.token)
  const [serverUrl, setServerUrl] = useState(settings.serverUrl)

  const close = () => setSettingsOpen(false)
  const save = () => {
    const tokenChanged = token.trim() !== settings.token
    const serverChanged = serverUrl.trim() !== settings.serverUrl
    setSettings({ frpcUrl: frpc.trim(), token: token.trim(), serverUrl: serverUrl.trim() })
    close()
    if (tokenChanged || serverChanged) reconnect() // token / 服务端地址 变了要重连 /client
  }
  const looksOk = !frpc.trim() || /^wss?:\/\/.+\/agent$/.test(frpc.trim())

  return (
    <div className="overlay" onClick={close}>
      <div className="settings" onClick={(e) => e.stopPropagation()}>
        <div className="bar">
          <span className="title">⚙ 系统设置</span>
          <span className="spacer" />
          <button className="btn" onClick={close}>关闭</button>
        </div>

        <div className="setgroup">
          <label>服务端地址(客户端要连的 server)</label>
          <input
            className="search"
            style={{ width: '100%' }}
            value={serverUrl}
            onChange={(e) => setServerUrl(e.target.value)}
            placeholder="留空:桌面App默认连本机 127.0.0.1:9091;手机填 ip:port,如 192.168.1.3:9091"
          />
          <p className="hint">桌面客户端留空即可(连本机 sidecar)。手机 / 远程客户端填服务端地址(<b>ip:port</b> 或 <b>ws://主机:端口</b>)。保存后自动重连。</p>
        </div>

        <div className="setgroup">
          <label>Token</label>
          <input
            className="search"
            style={{ width: '100%' }}
            value={token}
            onChange={(e) => setToken(e.target.value)}
            placeholder="已登录的话留空即可"
          />
          <p className="hint">
            <b>登录之后这里留空</b> —— 身份由账号决定,不需要再填 Token。
            <br />
            Token 是<b>设备接入凭证</b>(一张卡 = N 台设备的授权),给手机用的:
            装机时填在一键安装器里,那台设备就归到卡所属的账号名下。
            <br />
            这个框只在<b>没登录</b>时才起作用(用别人给的卡临时进来看看,或者调试)。
            已登录时服务端一律以账号为准,填了也不会生效。
          </p>
        </div>

        <div className="setgroup">
          <label>公网地址(frpc / 内网穿透)</label>
          <input
            className="search"
            style={{ width: '100%' }}
            value={frpc}
            onChange={(e) => setFrpc(e.target.value)}
            placeholder="ws://VPS公网IP:9091/agent   或   wss://域名/agent"
          />
          {!looksOk && <div className="hint" style={{ color: 'var(--warn)' }}>格式一般是 ws(s)://主机:端口/agent</div>}
          <p className="hint">
            配好后,在设备详情「连接方式」点 <b>「切到公网」</b>,该地址会下发给设备,让它经 frp 隧道连回来(异地 / 4G 也能控)。
            部署:公网 VPS 跑 <b>frps</b> + 本机跑 <b>frpc</b> 把 9091 映射出去;远程看视频需 HTTPS/WSS。
          </p>
        </div>

        <Credentials />
        <div className="row" style={{ justifyContent: 'flex-end' }}>
          <button className="btn" onClick={() => setFrpc('')}>清空</button>
          <button className="btn primary" onClick={save}>保存</button>
        </div>
      </div>
    </div>
  )
}
