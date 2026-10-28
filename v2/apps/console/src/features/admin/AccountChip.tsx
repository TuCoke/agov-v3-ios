import { useEffect, useState } from 'react'
import { useStore } from '../../app/store'

// 顶栏右上角的账号标。
//
// 为什么必须有:登录之后【看不到自己是谁】,在多账号场景里是会出事的 ——
// 今天就发生过一次:手机装进了 A 账号、控制台登着 B 账号,两边都显示"成功",
// 而设备死活不出现。界面上常驻一个"当前账号",这类问题一眼就能看破。
//
// 顺带把卡的名额也摆出来:装设备前先知道"还剩几个",
// 比装完了发现连不上再回头查要省事得多。

type Me = {
  name: string
  username?: string
  loggedIn?: boolean
  // 带卡进来的人才有这两个(这张卡的名额)
  maxDevices?: number
  usedSlots?: number
  // 账号总配额,一律都有 —— 登录进来的人只有这一组
  tenantMax?: number
  tenantUsed?: number
}

export function AccountChip() {
  const settings = useStore((s) => s.settings)
  const [me, setMe] = useState<Me | null>(null)

  useEffect(() => {
    let alive = true
    fetch('/api/me')
      .then((r) => (r.ok ? r.json() : null))
      .then((m) => { if (alive) setMe(m) })
      .catch(() => {})
    return () => { alive = false }
  }, [settings.token])

  if (!me) return null

  // 999 = 不限,不显示分数(显示"3/999"没有任何信息量)。
  // 历史数据里的 0 也是不限。
  //
  // 【卡的名额优先,账号总配额兜底】。原来只看卡:登录进来的人没带卡,
  // 于是这块常年空白 —— 谁也不知道自己总共能装几台,直到发卡时撞上"超出配额"。
  const max = me.maxDevices || me.tenantMax || 0
  const used = me.maxDevices ? (me.usedSlots ?? 0) : (me.tenantUsed ?? 0)
  const limited = max > 0 && max < 999
  const quota = limited ? `设备 ${used}/${max}` : ''

  const logout = async () => {
    // 两件事都要做:服务端删会话、本地清 token。
    // 只清一边的话,刷新之后又被另一边的凭证放进来,看起来像"退不出去"。
    try { await fetch('/api/logout', { method: 'POST' }) } catch { /* 网络不通也要把本地清掉 */ }
    useStore.getState().setSettings({ token: '' })
    location.reload()
  }

  return (
    <span className="acct">
      <span className="acct-name" title={me.loggedIn ? '已登录账号' : '用 Token 进入(非登录)'}>
        {me.loggedIn ? '👤' : '🔑'} {me.username || me.name}
      </span>
      {quota && <span className="acct-quota">{quota}</span>}
      <button className="btn" onClick={() => void logout()} title="退出登录并清除本地 Token">退出</button>
    </span>
  )
}
