import { useEffect, useState } from 'react'
import { Button, Modal, NumberInput, PasswordInput, Select, TagsInput, TextInput } from '@mantine/core'
import { useStore } from '../../app/store'

// 成员管理:加人、改角色、分设备组、移除。
//
// 只有拿到 member:manage 的角色才看得到这一页(菜单由服务端算),
// 但这里【不重复做权限判断】—— 前端判断只是体验,真正拦人的是服务端。
// 多写一层反而会出现"前端说不行、后端说行"的分歧。

type Member = {
  id: string
  username: string
  role: string
  roleName: string
  scope: string
  groups?: string[]
  lastLoginAt?: number
  isSelf?: boolean
  // 平台管理员看全量列表时才有；租户内成员列表不带这两个字段。
  tenantId?: string
  tenantName?: string
  // 试用租户行：没有账号（username 为空），只有租户与发放时间。
  createdAt?: number
  // 试用行：最新一张有效卡的指纹与到期时间（用于「延长试用」）。
  tokenId?: string
  tokenExpiry?: number
  // 在线：lastSeenAt 是最近一次活动（秒），online 由服务端按 5 分钟窗口算好
  lastSeenAt?: number
  online?: boolean
}

const ROLES = [
  { value: 'tenant_owner', label: '管理员 · 全部权限' },
  { value: 'tenant_operator', label: '操作员 · 能操作设备,不能删设备/发卡/改设置' },
  { value: 'tenant_viewer', label: '只读 · 只能看,连点屏幕都不行' },
]

export function Members() {
  const devices = useStore((s) => s.devices)
  const me = useStore((s) => s.me)
  // 平台管理员：/api/members 返回全部租户的用户（带 tenantId/tenantName）。
  const isAdmin = !!me?.perms?.includes('platform:*')
  const [tenantFilter, setTenantFilter] = useState<string | null>(null)
  const [list, setList] = useState<Member[]>([])
  const [err, setErr] = useState('')
  const [adding, setAdding] = useState(false)
  const [editing, setEditing] = useState<Member | null>(null)
  // 试用延长：{ 行, 加多少天 }
  const [extending, setExtending] = useState<Member | null>(null)
  const [extDays, setExtDays] = useState<number | string>(7)
  const [extBusy, setExtBusy] = useState(false)
  const [extErr, setExtErr] = useState('')
  // 试用转正式：开一个登录账号，设备与卡都留在原租户。
  const [promoting, setPromoting] = useState<Member | null>(null)
  const [pUser, setPUser] = useState('')
  const [pPass, setPPass] = useState('')
  const [pQuota, setPQuota] = useState<number | string>(5)
  const [pPermanent, setPPermanent] = useState(true)
  const [pBusy, setPBusy] = useState(false)
  const [pErr, setPErr] = useState('')
  const [pDone, setPDone] = useState<{ username: string; password: string } | null>(null)

  const load = () =>
    fetch('/api/members')
      .then((r) => (r.ok ? r.json() : Promise.reject(new Error('HTTP ' + r.status))))
      .then((d) => { setList(d || []); setErr('') })
      .catch((e) => setErr(String(e.message || e)))

  useEffect(() => { void load() }, [])

  const remove = async (m: Member) => {
    // 移除会立刻踢掉他的登录态,所以要确认一次 —— 这是个有后果的动作。
    if (!confirm(`移除成员「${m.username}」?\n他会立刻被踢下线,名下设备不受影响。`)) return
    const r = await fetch('/api/members?id=' + encodeURIComponent(m.id), { method: 'DELETE' })
    if (!r.ok) { setErr((await r.text()).trim() || '移除失败'); return }
    void load()
  }

  const submitExtend = async () => {
    if (!extending?.tokenId) { setExtErr('这一行没有可续期的卡'); return }
    const d = Number(extDays) || 0
    if (d <= 0) { setExtErr('天数要大于 0'); return }
    setExtBusy(true); setExtErr('')
    try {
      const r = await fetch('/api/tokens/extend', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ id: extending.tokenId, days: d, tenantId: extending.tenantId }),
      })
      if (!r.ok) { setExtErr((await r.text()).trim() || '延长失败'); return }
      setExtending(null)
      void load()
    } catch (e) {
      setExtErr(String((e as Error).message || e))
    } finally { setExtBusy(false) }
  }

  const submitPromote = async () => {
    if (!promoting) return
    if (pPass.length < 6) { setPErr('密码至少 6 位'); return }
    setPBusy(true); setPErr('')
    try {
      const r = await fetch('/api/trials/promote', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          tenantId: promoting.tenantId,
          username: pUser.trim(),
          password: pPass,
          maxDevices: Number(pQuota) || 0,
          permanent: pPermanent,
        }),
      })
      if (!r.ok) { setPErr((await r.text()).trim() || '转正失败'); return }
      setPDone({ username: pUser.trim(), password: pPass })
      void load()
    } catch (e) {
      setPErr(String((e as Error).message || e))
    } finally { setPBusy(false) }
  }

  // 设备分组从现有设备里推出来,不用手打 —— 打错一个字这个人就什么都看不到,
  // 而且界面上完全看不出哪里错了。
  const knownGroups = [...new Set(devices.map((d) => d.group?.trim()).filter(Boolean) as string[])]

  // 管理员可按租户筛；普通租户管理员拿到的是同一租户的列表，没有这个筛选。
  const tenants = isAdmin
    ? [...new Map(list.filter((m) => m.tenantId).map((m) => [m.tenantId!, (m.tenantName || m.tenantId!)])).entries()]
        .map(([value, label]) => ({ value, label }))
    : []
  const shown = tenantFilter ? list.filter((m) => m.tenantId === tenantFilter) : list

  return (
    <div className="page">
      <div className="page-head">
        <div>
          <h2 className="page-title">成员</h2>
          <p className="page-sub">
            成员是<b>你团队里的人</b>，和你共享同一批设备和卡密
          </p>
          <p className="page-sub">{shown.length} 人 · 角色决定能做什么,设备范围决定能操作哪些手机</p>
        </div>
        <div style={{ display: "flex", gap: 8, alignItems: "center" }}>
          {isAdmin && tenants.length > 0 && (
            <Select
              size="xs"
              placeholder="按租户筛选"
              data={tenants}
              value={tenantFilter}
              onChange={setTenantFilter}
              clearable
              searchable
              style={{ width: 220 }}
            />
          )}
          <Button size="xs" onClick={() => setAdding(true)}>+ 添加成员</Button>
        </div>
      </div>

      {err && <div className="page-err">{err}</div>}

      <div className="tablewrap">
        <table className="dtable">
          <thead>
            <tr><th style={{ width: 78 }}>状态</th>{isAdmin && <th style={{ width: 180 }}>租户</th>}<th>账号</th><th>角色</th><th>设备范围</th><th>最近登录</th><th style={{ width: 150 }}>操作</th></tr>
          </thead>
          <tbody>
            {shown.map((m) => (
              <tr key={m.id}>
                {isAdmin && <td className="dim" title={m.tenantId}>{m.tenantName || m.tenantId}</td>}
                <td>
                  {m.role === 'trial'
                    ? <span className="dim">—</span>
                    : <span title={m.lastSeenAt ? '最近活动 ' + new Date(m.lastSeenAt * 1000).toLocaleString() : '从未活动'}>
                        <span style={{
                          display: 'inline-block', width: 7, height: 7, borderRadius: '50%', marginRight: 6,
                          background: m.online ? 'var(--ok)' : 'var(--dim)',
                        }} />
                        <span style={{ color: m.online ? 'var(--ok)' : 'var(--dim)' }}>{m.online ? '在线' : '离线'}</span>
                      </span>}
                </td>
                <td>
                  {m.role === 'trial'
                    ? <span className="dim">（试用，无登录账号）</span>
                    : <><b>{m.username}</b>{m.isSelf && <span className="minipill">你自己</span>}</>}
                </td>
                <td><span className="pill role">{m.roleName || m.role}</span></td>
                <td>{m.scope === 'GROUP' ? (m.groups?.join('、') || <span className="dim">未分配任何组</span>) : '全部设备'}</td>
                <td className="mono dim">
                  {m.role === 'trial'
                    ? '到期 ' + (m.tokenExpiry ? new Date(m.tokenExpiry * 1000).toLocaleString() : '未记录')
                    : (m.lastLoginAt ? new Date(m.lastLoginAt * 1000).toLocaleString() : '从未登录')}
                </td>
                <td>
                  {m.role === 'trial' ? (
                    <>
                      <Button size="compact-xs" variant="default" disabled={!m.tokenId}
                        onClick={() => { setExtending(m); setExtDays(7); setExtErr('') }}>
                        延长试用
                      </Button>
                      <Button size="compact-xs" ml={6}
                        onClick={() => {
                          setPromoting(m)
                          setPUser((m.tenantName || '').replace(/^试用·/, '').replace(/\(.*$/, ''))
                          setPPass('')
                          setPQuota(5)
                          setPPermanent(true)
                          setPErr('')
                          setPDone(null)
                        }}>
                        转为正式
                      </Button>
                    </>
                  ) : m.isSelf ? (
                    // 不能改自己:唯一的管理员把自己降级之后,这个租户就再没人能管成员和卡密了。
                    <span className="dim">—</span>
                  ) : (
                    <>
                      <Button size="compact-xs" variant="default" onClick={() => setEditing(m)}>改角色</Button>
                      <Button size="compact-xs" variant="default" color="red" ml={6} onClick={() => void remove(m)}>移除</Button>
                    </>
                  )}
                </td>
              </tr>
            ))}
            {!list.length && <tr><td colSpan={isAdmin ? 7 : 6} className="dim" style={{ textAlign: 'center', padding: 28 }}>还没有其他成员</td></tr>}
          </tbody>
        </table>
      </div>

      {/* 【指路,防误用】。"加人"有两个入口,产出的东西完全不同,
          而界面上原来一个字都没说 —— 想给客户开账号的人只看得见"添加成员",
          于是新人一登录就看到了别人的全部设备(真发生过)。 */}
      <p className="page-note">
        成员和你<b>共享同一批设备和卡密</b>，适合自己团队里的人。
        <br />
        要给<b>客户</b>开号（他自己的设备和卡，双方互不可见）—— 去侧栏的
        <b>「客户」</b>页，那里开通时能顺手把卡一起发了。
      </p>

      {extending && (
        <Modal opened onClose={() => setExtending(null)} title={"延长试用 · " + (extending.tenantName || extending.tenantId)} zIndex={90}>
          <div className="form">
            <p className="form-hint">
              当前到期：{extending.tokenExpiry ? new Date(extending.tokenExpiry * 1000).toLocaleString() : "未记录"}
              <br />续期从「当前到期时间」往后加；已过期则从现在开始算。
            </p>
            <div style={{ display: "flex", gap: 6, marginBottom: 8 }}>
              {[7, 30].map((x) => (
                <Button key={x} size="compact-sm" variant={Number(extDays) === x ? "filled" : "default"}
                  onClick={() => setExtDays(x)}>+{x} 天</Button>
              ))}
            </div>
            <NumberInput label="自定义天数" min={1} value={extDays} onChange={setExtDays} />
            {extErr && <p className="form-err">{extErr}</p>}
            <div className="form-actions">
              <Button variant="default" onClick={() => setExtending(null)}>取消</Button>
              <Button loading={extBusy} onClick={() => void submitExtend()}>确认延长</Button>
            </div>
          </div>
        </Modal>
      )}
      {promoting && (
        <Modal opened onClose={() => setPromoting(null)} title={'转为正式账号 · ' + (promoting.tenantName || promoting.tenantId)} zIndex={90}>
          {pDone ? (
            <div className="form">
              <p className="form-hint">已转正。把下面这组账号密码发给客户：</p>
              <p className="form-ok">账号：{pDone.username}<br />密码：{pDone.password}</p>
              <p className="form-hint">原有的设备、卡密都保留在这个租户里，客户登录就能看到。</p>
              <div className="form-actions">
                <Button variant="default" onClick={() => { navigator.clipboard?.writeText(`账号：${pDone.username}\n密码：${pDone.password}`) }}>复制</Button>
                <Button onClick={() => setPromoting(null)}>完成</Button>
              </div>
            </div>
          ) : (
            <div className="form">
              <p className="form-hint">
                会在<b>原租户</b>下建一个登录账号；设备、卡密、分组全部保留，不用重装。
              </p>
              <TextInput label="登录账号" value={pUser} onChange={(e) => setPUser(e.currentTarget.value)} />
              <PasswordInput label="密码" description="至少 6 位" value={pPass} onChange={(e) => setPPass(e.currentTarget.value)} />
              <NumberInput label="设备配额" description="卖给他几台就填几台；0 = 不限" min={0} value={pQuota} onChange={setPQuota} />
              <Select
                label="现有卡密"
                data={[{ value: 'keep', label: '改成永久（推荐）' }, { value: 'keep-date', label: '保留原到期时间' }]}
                value={pPermanent ? 'keep' : 'keep-date'}
                onChange={(v) => setPPermanent(v !== 'keep-date')}
              />
              {pErr && <p className="form-err">{pErr}</p>}
              <div className="form-actions">
                <Button variant="default" onClick={() => setPromoting(null)}>取消</Button>
                <Button loading={pBusy} disabled={!pUser.trim() || pPass.length < 6} onClick={() => void submitPromote()}>确认转正</Button>
              </div>
            </div>
          )}
        </Modal>
      )}
      {adding && <MemberForm groups={knownGroups} onClose={() => setAdding(false)} onDone={() => { setAdding(false); void load() }} />}
      {editing && <MemberForm member={editing} groups={knownGroups} onClose={() => setEditing(null)} onDone={() => { setEditing(null); void load() }} />}
    </div>
  )
}

function MemberForm({ member, groups, onClose, onDone }: {
  member?: Member; groups: string[]; onClose: () => void; onDone: () => void
}) {
  const isEdit = !!member
  const [username, setUsername] = useState(member?.username || '')
  const [password, setPassword] = useState('')
  const [role, setRole] = useState(member?.role || 'tenant_operator')
  const [scope, setScope] = useState(member?.scope || 'ALL')
  const [sel, setSel] = useState<string[]>(member?.groups || [])
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)

  const submit = async () => {
    setBusy(true); setErr('')
    try {
      const body = isEdit
        ? { id: member!.id, role, scope, groups: sel }
        : { username: username.trim(), password, role, scope, groups: sel }
      const r = await fetch('/api/members', {
        method: isEdit ? 'PUT' : 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(body),
      })
      if (!r.ok) { setErr((await r.text()).trim() || '保存失败'); return }
      onDone()
    } catch (e) {
      setErr(String((e as Error).message || e))
    } finally { setBusy(false) }
  }

  return (
    <Modal opened onClose={onClose} title={isEdit ? `修改「${member!.username}」` : '添加成员'} zIndex={90}>
      <div className="form">
        {!isEdit && (
          <>
            {/* 【建之前就说清后果】。这一步最容易被误用成"给客户开账号" ——
                而成员和客户是两回事,建错了对方一登录就看到你全部设备。 */}
            <p className="form-hint">
              建的是<b>你团队里的人</b>：默认能看到你名下<b>全部设备</b>（下面可以限制到某几个分组）。
              <br />
              要给<b>客户</b>开独立账号（他有自己的设备和卡，双方互不可见）——
              取消这个弹窗，用页面底部的<b>邀请链接</b>。
            </p>
            <TextInput label="用户名" value={username} onChange={(e) => setUsername(e.currentTarget.value)} />
            <PasswordInput label="初始密码" description="至少 6 位。没有找回途径,忘了只能由你重置" value={password} onChange={(e) => setPassword(e.currentTarget.value)} />
          </>
        )}
        <Select label="角色" data={ROLES} value={role} onChange={(v) => setRole(v || 'tenant_operator')} allowDeselect={false} />
        <Select
          label="设备范围"
          description="决定他能看到并操作哪些设备"
          data={[{ value: 'ALL', label: '全部设备' }, { value: 'GROUP', label: '仅指定分组' }]}
          value={scope} onChange={(v) => setScope(v || 'ALL')} allowDeselect={false}
        />
        {scope === 'GROUP' && (
          <TagsInput
            label="允许的分组"
            description="从现有设备的分组里选,或直接输入新分组名"
            data={groups} value={sel} onChange={setSel}
          />
        )}
        {scope === 'GROUP' && !sel.length && (
          <p className="form-warn">没选任何分组 = 他看不到任何设备。</p>
        )}
        {isEdit && <p className="form-hint">保存后他的登录态会被清掉,需要重新登录 —— 这样新权限才会立刻生效。</p>}
        {err && <p className="form-err">{err}</p>}
        <div className="form-actions">
          <Button variant="default" onClick={onClose}>取消</Button>
          <Button loading={busy} disabled={!isEdit && (!username.trim() || password.length < 6)} onClick={() => void submit()}>
            {isEdit ? '保存' : '创建'}
          </Button>
        </div>
      </div>
    </Modal>
  )
}
