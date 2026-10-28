import { useEffect, useState } from 'react'
import { Button, Modal, NumberInput, PasswordInput, TextInput } from '@mantine/core'

// 客户管理:开一个【独立账号】,他自己的设备、自己的卡,和你互不可见。
//
// 【和「成员」的区别是这一页存在的全部理由】:
//   成员 = 你团队里的人,共享你名下的设备和卡密
//   客户 = 独立的一套,你看不到他的设备,他也看不到你的
// 这两个原来挤在同一页,而界面上一个字都没说 —— 结果是把客户当成员建,
// 对方一登录就看到了你全部的机器。分成两页,名字就是最好的说明。

type Customer = {
  tenant: string
  name: string
  status: string
  users: string[]
  cards: number
  /// slots = 他名下几张卡加起来的名额(他自己怎么分的),used = 实际装了几台
  slots: number
  used: number
  /// quota = 卖给他的【总数】(tenants.max_devices,999 = 不限)。
  /// 这才是"他能装几台"的依据 —— 只有我们能改,他那边没有任何接口碰得到。
  quota: number
  createdAt: number
}

export function Customers() {
  const [list, setList] = useState<Customer[]>([])
  const [err, setErr] = useState('')
  const [adding, setAdding] = useState(false)
  // 新开客户的账号密码和卡,只在这一次显示 —— 卡的明文之后还能在卡密页看,
  // 但密码是真的没了(库里只存哈希),所以这个框必须让人抄下来。
  const [created, setCreated] = useState<{ username: string; password: string; token?: string; maxDevices?: number } | null>(null)

  const load = () =>
    fetch('/api/customers')
      .then((r) => (r.ok ? r.json() : Promise.reject(new Error('HTTP ' + r.status))))
      .then((d) => { setList(d || []); setErr('') })
      .catch((e) => setErr(String(e.message || e)))

  useEffect(() => { void load() }, [])

  return (
    <div className="page">
      <div className="page-head">
        <div>
          <h2 className="page-title">客户</h2>
          <p className="page-sub">
            每个客户是<b>独立的一套</b>：自己的设备、自己的卡密，<b>你看不到他的，他也看不到你的</b>
          </p>
        </div>
        <Button size="xs" onClick={() => setAdding(true)}>+ 开一个客户</Button>
      </div>

      {err && <div className="page-err">{err}</div>}

      <div className="tablewrap">
        <table className="dtable">
          <thead>
            <tr><th>客户</th><th>账号</th><th>卡密</th><th>卖给他的总数</th><th>已装 / 已发名额</th><th>开通时间</th></tr>
          </thead>
          <tbody>
            {list.map((c) => (
              <tr key={c.tenant} className={c.status !== 'active' ? 'row-off' : ''}>
                <td><b>{c.name}</b></td>
                <td>{c.users.join('、') || <span className="dim">没有账号</span>}</td>
                <td>{c.cards ? `${c.cards} 张` : <span className="dim">还没发卡</span>}</td>
                <td>
                  {/* 配额单独一列。他把卡吊销了这个数也不会变 —— 这是卖出去的那个数 */}
                  {!c.quota || c.quota >= 999
                    ? <span className="pill">不限</span>
                    : <span className="pill ok">{c.quota} 台</span>}
                </td>
                <td>
                  {c.slots
                    ? <span className={'pill ' + (c.used >= c.slots ? 'warn' : 'ok')}>{c.used} / {c.slots}</span>
                    : <span className="dim">还没分名额</span>}
                </td>
                <td className="mono dim">{new Date(c.createdAt * 1000).toLocaleDateString()}</td>
              </tr>
            ))}
            {!list.length && (
              <tr><td colSpan={6} className="dim" style={{ textAlign: 'center', padding: 28 }}>
                还没有客户。点右上角开一个 —— 会同时给他建账号和发卡。
              </td></tr>
            )}
          </tbody>
        </table>
      </div>

      <p className="page-note">
        开客户会给他<b>单独建一套</b>：他登录后自己就是管理员，设备列表是空的，
        用你发给他的卡装机。
        <br />
        <b>「卖给他的总数」才是他的上限</b>（只有你能改）。他自己可以把这个数拆成几张卡
        分给员工，但加起来永远超不过它 —— 发卡和装机两处都会拦。
        他手里的卡吊销了这个数也不变，重新发一张就是。
        <br />
        要加的是<b>自己团队里的人</b>（和你看同一批设备）—— 去「成员」页。
      </p>

      {adding && (
        <CustomerForm
          onClose={() => setAdding(false)}
          onDone={(c) => { setAdding(false); setCreated(c); void load() }}
        />
      )}

      <Modal opened={!!created} onClose={() => setCreated(null)} title="客户已开通" zIndex={95}>
        {created && (
          <>
            {/* 【密码只有这一次】。库里只存哈希,关掉就真的没了 ——
                卡还能回卡密页点「显示」,密码只能重置。这里必须说死。 */}
            <p className="form-hint">
              把下面这些发给他。<b>密码只显示这一次</b>（库里只存哈希，忘了只能重置）。
            </p>
            <div className="tokenbox mono" style={{ lineHeight: 2 }}>
              账号：{created.username}
              <br />
              密码：{created.password}
              {created.token && <><br />卡密：{created.token}</>}
              {created.maxDevices && <><br />可装设备：{created.maxDevices} 台</>}
            </div>
            <div className="form-actions">
              <Button
                variant="default"
                onClick={() => navigator.clipboard?.writeText(
                  `账号：${created.username}\n密码：${created.password}` +
                  (created.token ? `\n卡密：${created.token}\n可装设备：${created.maxDevices} 台` : '')
                )}
              >
                全部复制
              </Button>
              <Button onClick={() => setCreated(null)}>我已保存</Button>
            </div>
          </>
        )}
      </Modal>
    </div>
  )
}

function CustomerForm({ onClose, onDone }: {
  onClose: () => void
  onDone: (c: { username: string; password: string; token?: string; maxDevices?: number }) => void
}) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [devices, setDevices] = useState<number | string>(2)
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = async () => {
    setBusy(true); setErr('')
    try {
      const n = Number(devices) || 0
      const r = await fetch('/api/customers', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username: username.trim(), password, maxDevices: n }),
      })
      if (!r.ok) { setErr((await r.text()).trim() || '开通失败'); return }
      const d = await r.json()
      if (d.cardError) setErr(d.cardError)
      onDone({ username: d.username, password, token: d.token, maxDevices: d.maxDevices })
    } catch (e) {
      setErr(String((e as Error).message || e))
    } finally { setBusy(false) }
  }

  return (
    <Modal opened onClose={onClose} title="开一个客户" zIndex={90}>
      <div className="form">
        <p className="form-hint">
          他会拿到<b>独立的一套</b>：自己的设备和卡密，和你的完全隔开。
          <br />
          要加自己团队里的人（看同一批设备）请用「成员」页。
        </p>
        <TextInput label="登录账号" placeholder="给客户用的用户名" value={username} onChange={(e) => setUsername(e.currentTarget.value)} />
        <PasswordInput
          label="初始密码"
          description="至少 6 位。只显示这一次,忘了只能重置"
          value={password} onChange={(e) => setPassword(e.currentTarget.value)}
        />
        <NumberInput
          label="送一张卡，可装几台设备"
          description="0 = 先不发卡，以后再补。这个数字就是他能装几台手机"
          min={0} max={999} value={devices} onChange={setDevices}
        />
        {err && <p className="form-err">{err}</p>}
        <div className="form-actions">
          <Button variant="default" onClick={onClose}>取消</Button>
          <Button loading={busy} disabled={!username.trim() || password.length < 6} onClick={() => void submit()}>
            开通
          </Button>
        </div>
      </div>
    </Modal>
  )
}
