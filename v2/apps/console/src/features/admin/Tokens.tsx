import { useEffect, useState } from 'react'
import { Button, Modal, NumberInput, Select, TextInput } from '@mantine/core'
import { usePerm, useStore } from '../../app/store'

// 卡密管理:发卡、看名额、吊销。
//
// 一张卡 = N 台设备的接入授权。装机时填它,名额靠"移除设备"释放。
// 之前这些只能在服务器上敲 token 命令,运营每次发卡都要 SSH。

// 999 = 不限。历史数据里可能还有 0(旧语义),那也当不限 ——
// 判断统一走这个函数,不要各处和 999 比。
const UNLIMITED = 999
const isUnlimited = (n: number) => n <= 0 || n >= UNLIMITED

// 租户配额:上级卖给你的总数,你自己改不了。
//
// 【发卡界面必须先把它摆出来】。原来这一页只显示每张卡各自的名额,
// 于是"我总共能装几台、还能发几台"在界面上根本不存在 —— 运营只能填一个数
// 点生成,撞上"超出配额"才知道超了。服务端一直是拦住的(装机时还会再拦一层),
// 但用户看不见上限,就会以为是系统出了问题。
type Quota = {
  /// 总名额(999 = 不限)
  max: number
  /// 已经装了几台真机
  used: number
  /// 已经发出去的卡加起来占了多少名额 —— 「还能发几台」看的是这个,不是 used
  issued: number
}

type Token = {
  /// 卡的【指纹】(哈希前 10 位),不是卡本身 —— 明文只在生成那一刻出现过。
  /// 界面靠它指认"这一行是哪张卡",吊销也用它。
  id: string
  tenant: string
  label: string
  status: string
  expiresAt?: number
  createdAt: number
  lastUsedAt?: number
  maxDevices: number
  usedSlots: number
  /// 明文还看得到吗。加密存储上线【之前】发的卡是 false —— 它们从没存过明文,
  /// 不是"我们不给看",是真的没有,只能重新生成一张。
  hasSecret: boolean
}

export function Tokens() {
  const canIssue = usePerm('token:issue')
  const canRevoke = usePerm('token:revoke')
  // 平台管理员：列表是跨租户的，发卡时能选「发给哪个客户」。
  const me = useStore((s) => s.me)
  const isAdmin = !!me?.perms?.includes('platform:*')
  const [tenants, setTenants] = useState<{ value: string; label: string }[]>([])
  const [list, setList] = useState<Token[]>([])
  const [quota, setQuota] = useState<Quota | null>(null)
  const [err, setErr] = useState('')
  const [adding, setAdding] = useState(false)
  const [issued, setIssued] = useState('')
  // 点了"显示"之后临时放在这儿。刷新页面就没了 —— 凭证没必要一直挂在内存里。
  const [shown, setShown] = useState<Record<string, string>>({})

  // 配额跟着列表一起刷。发一张卡、吊销一张卡都会改变"还能发几台",
  // 只刷列表的话头上那行数字就成了旧的 —— 而它正是用户拿来做决定的那个数。
  const load = () => {
    void fetch('/api/me')
      .then((r) => (r.ok ? r.json() : null))
      .then((m) => {
        if (m && typeof m.tenantMax === 'number') {
          setQuota({ max: m.tenantMax, used: m.tenantUsed ?? 0, issued: m.issuedSlots ?? 0 })
        }
      })
      .catch(() => {})
    if (isAdmin) {
      void fetch('/api/customers')
        .then((r) => (r.ok ? r.json() : []))
        .then((cs: { tenant: string; name?: string; users?: string[] }[]) => {
          setTenants((cs || []).map((c) => ({
            value: c.tenant,
            label: (c.name || c.tenant) + (c.users?.length ? ' · ' + c.users.join('/') : ''),
          })))
        })
        .catch(() => {})
    }
    return fetch('/api/tokens')
      .then((r) => (r.ok ? r.json() : Promise.reject(new Error('HTTP ' + r.status))))
      .then((d) => { setList(d || []); setErr('') })
      .catch((e) => setErr(String(e.message || e)))
  }

  useEffect(() => { void load() }, [])

  // 还能发几台。不限就是无限;限额的话是【总数 - 已发出去的名额】,
  // 不是"总数 - 已装设备数" —— 发了不装的卡照样占着名额。
  const remaining = !quota || isUnlimited(quota.max) ? Infinity : Math.max(0, quota.max - quota.issued)
  const full = remaining <= 0

  // 按指纹吊销。
  //
  // 【为什么不用明文】:明文只在生成那一刻出现过,库里只有哈希 ——
  // 这个按钮以前只能弹一句"请去服务器敲命令",等于没有。指纹是界面上
  // 唯一能指认某张卡的东西,服务端限定了租户,所以拿去吊销是安全的。
  // 显示明文。【不放在列表接口里】—— 列表每次开页面都要调,把凭证塞进去
  // 等于让它出现在每一次响应、每一条日志、每一张截图里。要看才单独取,
  // 而且服务端那一下会记审计。
  const reveal = async (t: Token) => {
    const r = await fetch('/api/tokens/reveal?id=' + encodeURIComponent(t.id))
    if (!r.ok) { setErr((await r.text()).trim() || `取不到(${r.status})`); return }
    setShown({ ...shown, [t.id]: (await r.json()).token })
    setErr('')
  }

  // 重新生成:老卡没存过明文,想给人只能换一张。
  //
  // 【服务端一次做完】。前端原来是"先发新的、再吊销旧的"两步 ——
  // 中间那一瞬间两张卡同时有效,名额加起来超过配额,于是名额刚好用满的账号
  // (配额 7 台 + 一张 7 台的卡)点这个按钮永远报"超出配额"。
  // 换成 /api/tokens/regenerate,它在一个事务里吊销+新发,名额始终守恒。
  const regenerate = async (t: Token) => {
    if (!confirm(`重新生成「${t.label || t.id}」?\n\n会换一张【新卡】,备注、名额、到期时间都不变,旧的当场吊销。\n名额不会变多也不会变少。\n用旧卡装的手机要重新填新卡才能连上。`)) return
    const r = await fetch('/api/tokens/regenerate?id=' + encodeURIComponent(t.id), { method: 'POST' })
    if (!r.ok) { setErr((await r.text()).trim() || `重新生成失败(${r.status})`); return }
    setIssued((await r.json()).token || '')
    void load()
  }

  const revoke = async (t: Token) => {
    const who = t.label ? `「${t.label}」` : `编号 ${t.id}`
    if (!confirm(`吊销${who}?\n\n用这张卡装的手机会连不上服务端,需要重装。\n这一步【不可撤销】,卡不能恢复,只能重新发一张。`)) return
    const r = await fetch('/api/tokens?id=' + encodeURIComponent(t.id), { method: 'DELETE' })
    if (!r.ok) { setErr((await r.text()).trim() || `吊销失败(${r.status})`); return }
    void load()
  }

  return (
    <div className="page">
      <div className="page-head">
        <div>
          <h2 className="page-title">卡密</h2>
          <p className="page-sub">一张卡 = N 台设备的接入授权。装机时填它;名额靠移除设备释放</p>
        </div>
        {canIssue && (
          <Button size="xs" disabled={full} onClick={() => setAdding(true)}
            title={full ? '名额已经全部发出去了 —— 先吊销一张卡,或找上级加配额' : ''}>
            + 发一张卡
          </Button>
        )}
      </div>

      {/* 总数/剩余摆在最上面。用户做的第一个决定就是"这张卡给几台",
          而在看到这行之前他没有任何依据。 */}
      {quota && (
        <div className="quotabar">
          {isUnlimited(quota.max) ? (
            <span>设备名额 <b>不限</b> · 已装 <b>{quota.used}</b> 台</span>
          ) : (
            <>
              <span>总名额 <b>{quota.max}</b> 台</span>
              <span className="dim">·</span>
              <span>已发出 <b>{quota.issued}</b> 台</span>
              <span className="dim">·</span>
              <span className={full ? 'q-warn' : 'q-ok'}>
                还能发 <b>{remaining}</b> 台
              </span>
              <span className="dim">·</span>
              <span className="dim">实际已装 {quota.used} 台</span>
            </>
          )}
        </div>
      )}
      {quota && !isUnlimited(quota.max) && full && (
        <p className="page-note" style={{ marginTop: 0 }}>
          名额已经全部发出去了。要再发卡有两条路:<b>吊销</b>一张不用的卡把名额退回来,
          或者找上级<b>加配额</b>(总名额只有上级能改,你这边改不了)。
        </p>
      )}

      {err && <div className="page-err">{err}</div>}

      <div className="tablewrap">
        <table className="dtable">
          <thead>
            <tr><th>卡密</th><th>备注</th><th>设备名额</th><th>到期</th><th>最近使用</th><th style={{ width: 90 }}>操作</th></tr>
          </thead>
          <tbody>
            {list.map((t, i) => {
              const full = !isUnlimited(t.maxDevices) && t.usedSlots >= t.maxDevices
              return (
                <tr key={i} className={t.status !== 'active' ? 'row-off' : ''}>
                  <td>
                    {shown[t.id] ? (
                      <span className="cardshow">
                        <code>{shown[t.id]}</code>
                        <button className="linkbtn" onClick={() => navigator.clipboard?.writeText(shown[t.id])}>复制</button>
                        <button className="linkbtn" onClick={() => { const n = { ...shown }; delete n[t.id]; setShown(n) }}>隐藏</button>
                      </span>
                    ) : (
                      <span className="cardshow">
                        <code className="dim" title="卡的指纹(哈希前 10 位),不是卡本身">{t.id}</code>
                        {canIssue && (t.hasSecret
                          ? <button className="linkbtn" onClick={() => void reveal(t)}>显示</button>
                          : <button className="linkbtn" title="这张卡是加密存储上线之前发的,从没存过明文" onClick={() => void regenerate(t)}>重新生成</button>)}
                      </span>
                    )}
                  </td>
                  <td><b>{t.label || '(无备注)'}</b>{t.status !== 'active' && <span className="minipill off">已吊销</span>}</td>
                  <td>
                    {isUnlimited(t.maxDevices)
                      ? <span className="pill">不限</span>
                      : <span className={'pill ' + (full ? 'warn' : 'ok')}>{t.usedSlots} / {t.maxDevices}{full && ' 已满'}</span>}
                  </td>
                  <td className="mono dim">{t.expiresAt ? new Date(t.expiresAt * 1000).toLocaleDateString() : '永久'}</td>
                  <td className="mono dim">{t.lastUsedAt ? new Date(t.lastUsedAt * 1000).toLocaleString() : '从未使用'}</td>
                  <td>
                    {canRevoke && t.status === 'active' && (
                      <Button size="compact-xs" variant="default" color="red" onClick={() => void revoke(t)}>
                        吊销
                      </Button>
                    )}
                  </td>
                </tr>
              )
            })}
            {!list.length && <tr><td colSpan={6} className="dim" style={{ textAlign: 'center', padding: 28 }}>还没有卡</td></tr>}
          </tbody>
        </table>
      </div>

      <p className="page-note">
        卡密在库里是<b>加密存的</b>,钥匙不在库里 —— 库被拖走也拿不到能用的卡。
        点「显示」会取回明文,<b>每一次都记进操作日志</b>。
        <br />
        列表里显示的那串短的是<b>指纹</b>(哈希前 10 位),不是卡本身,给不了别人也用不了。
        <br />
        标着「重新生成」的是<b>加密存储上线之前发的老卡</b> —— 它们从没存过明文,
        不是我们不给看,是真的没有。想给别人只能换一张新的。
        <br />
        <b>卡的保管等级和账号密码相同</b>:拿到它就等于拿到这个账号下所有设备的接入权。
      </p>

      {adding && (
        <IssueForm
          remaining={remaining}
          tenants={isAdmin ? tenants : []}
          onClose={() => setAdding(false)}
          onDone={(tok) => { setAdding(false); setIssued(tok); void load() }}
        />
      )}

      <Modal opened={!!issued} onClose={() => setIssued('')} title="卡已生成" zIndex={95}>
        <p className="form-hint">
          复制给要用它的人。关掉之后在列表里点「显示」还能再看到 ——
          它是加密存在服务端的,不是只显示这一次。
        </p>
        <div className="tokenbox mono">{issued}</div>
        <div className="form-actions">
          <Button variant="default" onClick={() => navigator.clipboard?.writeText(issued)}>复制</Button>
          <Button onClick={() => setIssued('')}>我已保存</Button>
        </div>
      </Modal>
    </div>
  )
}

function IssueForm({ remaining, tenants, onClose, onDone }:
  { remaining: number; tenants: { value: string; label: string }[]; onClose: () => void; onDone: (token: string) => void }) {
  const limited = Number.isFinite(remaining)
  const [label, setLabel] = useState('')
  // 默认值不能超过还能发的数量 —— 原来固定 5,配额只剩 2 台的人打开就是个必错的值。
  const [devices, setDevices] = useState<number | string>(limited ? Math.min(5, remaining) : 5)
  const [days, setDays] = useState<number | string>(0)
  // 平台管理员可选目标客户；不选 = 发给自己（沿用原有行为）。
  const [tenant, setTenant] = useState<string | null>(null)
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)

  // 前端只是【提前告知】,真正的闸在服务端(AddTokenWithQuota 和装机时的 EnsureDevice)。
  // 两边都要有:少了前端这层,用户填完才知道超;少了后端那层,改个请求就能突破配额。
  const over = limited && Number(devices) > remaining

  const submit = async () => {
    setBusy(true); setErr('')
    try {
      const r = await fetch('/api/tokens', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          label: label.trim(),
          days: Number(days) || 0,
          maxDevices: Number(devices) || 0,
          ...(tenant ? { tenantId: tenant } : {}),
        }),
      })
      if (!r.ok) { setErr((await r.text()).trim() || '发卡失败'); return }
      const d = await r.json()
      onDone(d.token || '')
    } catch (e) {
      setErr(String((e as Error).message || e))
    } finally { setBusy(false) }
  }

  return (
    <Modal opened onClose={onClose} title="发一张卡" zIndex={90}>
      <div className="form">
        <TextInput label="备注" placeholder="给人看的,如「张三的手机」" value={label} onChange={(e) => setLabel(e.currentTarget.value)} />
        {tenants.length > 0 && (
          <Select
            label="发给哪个客户"
            description="不选 = 发给当前账号（你自己的租户）"
            placeholder="选择客户（租户）"
            data={tenants}
            value={tenant}
            onChange={setTenant}
            searchable
            clearable
          />
        )}
        <NumberInput
          label="设备名额"
          description={limited
            ? `这张卡最多能装几台。你还能发 ${remaining} 台`
            : '这张卡最多能装几台。999 = 不限'}
          min={1}
          // 限额账号上把上限压到"还能发几台"—— 让人填 999 再报错是没必要的一趟。
          max={limited ? Math.max(1, remaining) : UNLIMITED}
          value={devices}
          onChange={setDevices}
          error={over ? `超了,最多还能发 ${remaining} 台` : undefined}
        />
        <div>
          <div style={{ fontSize: 12, marginBottom: 6 }}>有效期</div>
          <div style={{ display: "flex", gap: 6, marginBottom: 8 }}>
            {[{ v: 0, t: "永久" }, { v: 7, t: "7 天" }, { v: 30, t: "30 天" }].map((x) => (
              <Button
                key={x.v}
                size="compact-sm"
                variant={Number(days) === x.v ? "filled" : "default"}
                onClick={() => setDays(x.v)}
              >
                {x.t}
              </Button>
            ))}
          </div>
          <NumberInput label="自定义天数" description="0 = 永久；也可直接填任意天数" min={0} value={days} onChange={setDays} />
        </div>
        {limited && (
          <p className="form-hint">
            总名额是<b>上级设定的</b>,你这边改不了。名额不够就吊销一张不用的卡,
            或者让上级加配额。
          </p>
        )}
        {err && <p className="form-err">{err}</p>}
        <div className="form-actions">
          <Button variant="default" onClick={onClose}>取消</Button>
          <Button loading={busy} disabled={over || (limited && remaining <= 0)} onClick={() => void submit()}>生成</Button>
        </div>
      </div>
    </Modal>
  )
}
