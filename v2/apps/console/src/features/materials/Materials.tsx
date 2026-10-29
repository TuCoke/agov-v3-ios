import { useEffect, useMemo, useState } from 'react'
import { Button, Checkbox, Modal, Radio, Select, TagsInput, Textarea, TextInput } from '@mantine/core'
import { useStore, assetURL } from '../../app/store'
import { PLATFORMS, fieldsOf, labelOf, platformOf } from '../../shared/platforms'

// 内容管理 —— 素材库。
//
// 和浏览器方案(social-auto-upload / MatrixMedia 那类)最大的不同:
// 我们一台设备就是一个已登录的账号,不用管 cookie,device_id 天然是账号标识。
// 所以"派发给哪些账号" = "派发给哪些设备"。
//
// 卡片上的「已派发 N」来自发布记录,是判断这条素材还能不能再用的依据。
// 浏览器方案普遍不做这个:它们是"我的一条内容发到多个平台"(跨平台互不相通),
// 而我们是"一条素材发给同平台多个账号" —— 后者必须防重复,否则是最明显的机器特征。

// 与服务端 materials.Material 对应
interface Material {
  revision?: number
  id: string
  title: string
  body: string
  tags: string[]
  platforms: string[] // 适用平台(可多选)—— 素材本身平台无关,这只是标记它能发到哪
  images: string[] // 图片 URL(/materials/img/xxx.jpg)
  cover?: number // 主图下标(默认 0)。小红书取第一张当封面,所以要能指定
  // extras 商品属性(价格/成色…)。键用平台无关的语义名,派发时摊平成变量槽 —— 见 platforms.ts 的 fields
  extras?: Record<string, string>
  created?: number
  updated?: number
}

const FILTERS = ['全部', '未派发', '已派发'] as const

// 新建素材时的空白表单。平台默认带上当前侧边栏选中的那个,少一次勾选。
const blankDraft = (platform: string | null): Material => ({
  id: '',
  title: '',
  body: '',
  tags: [],
  platforms: platform ? [platform] : [],
  images: [],
})

export function Materials() {
  const matPlatform = useStore((s) => s.matPlatform)
  const devices = useStore((s) => s.devices) // 真实在线设备 = 账号
  const [items, setItems] = useState<Material[]>([])
  const [sent, setSent] = useState<Record<string, number>>({}) // 素材 → 已派发账号数
  const [sentTo, setSentTo] = useState<Record<string, string[]>>({}) // 素材 → 已发过的设备
  const [loading, setLoading] = useState(true)
  const [err, setErr] = useState('')
  const [draft, setDraft] = useState<Material | null>(null) // 非空 = 新建/编辑弹窗打开
  const [saving, setSaving] = useState(false)
  const [sel, setSel] = useState<Set<string>>(new Set())
  const [filter, setFilter] = useState<(typeof FILTERS)[number]>('全部')
  const [tag, setTag] = useState<string | null>(null)
  const [kw, setKw] = useState('')
  const [dispatchOpen, setDispatchOpen] = useState(false)
  const [detail, setDetail] = useState<Material | null>(null)

  // 派发面板状态
  const [pairMode, setPairMode] = useState('each') // 默认多对多:多选素材发给多台设备,同设备内排队
  const [devSel, setDevSel] = useState<Set<string>>(new Set())
  const [diff, setDiff] = useState(true)
  const [skipDup, setSkipDup] = useState(false) // 默认不跳过:重发是正常需求,只做提示
  // 流程列表从服务端拉,不写死 —— 写死的选项选了也跑不起来(库里根本没这条流程)
  const [flowNames, setFlowNames] = useState<string[]>([])
  const [flow, setFlow] = useState<string | null>(null)
  const [dispatching, setDispatching] = useState(false)
  const [dispatchErr, setDispatchErr] = useState('')

  useEffect(() => {
    fetch('/api/flows')
      .then((r) => (r.ok ? r.json() : Promise.reject(new Error('HTTP ' + r.status))))
      .then((d: { 名称: string }[]) => {
        const names = (d || []).map((f) => f.名称)
        setFlowNames(names)
        setFlow((cur) => cur ?? names[0] ?? null)
      })
      .catch(() => setFlowNames([]))
  }, [])

  // 标签选项从现有素材里汇总,不写死 —— 用户自己加的标签也能拿来筛选
  const allTags = useMemo(() => {
    const s = new Set<string>()
    items.forEach((m) => m.tags?.forEach((t) => s.add(t)))
    return [...s]
  }, [items])

  const load = () => {
    setLoading(true)
    fetch('/api/materials' + (matPlatform ? '?platform=' + encodeURIComponent(matPlatform) : ''))
      .then((r) => (r.ok ? r.json() : Promise.reject(new Error('HTTP ' + r.status))))
      .then((d) => {
        setItems(d.items || [])
        setSent(d.sent || {})
        setSentTo(d.sentTo || {})
        setErr('')
      })
      .catch((e) => setErr(String(e.message || e)))
      .finally(() => setLoading(false))
  }
  useEffect(load, [matPlatform])

  // 默认全选在线设备 —— 群控场景下逐个勾太累
  useEffect(() => {
    setDevSel(new Set(devices.filter((d) => d.online).map((d) => d.id)))
  }, [devices])

  const list = useMemo(() => {
    return items.filter((m) => {
      // 平台过滤已由服务端按 ?platform= 做掉,这里只处理本地筛选
      const n = sent[m.id] || 0
      if (filter === '未派发' && n > 0) return false
      if (filter === '已派发' && n === 0) return false
      if (tag && !m.tags?.includes(tag)) return false
      if (kw && !m.title.includes(kw)) return false
      return true
    })
  }, [items, sent, filter, tag, kw])

  // 保存草稿 → 服务端
  const saveDraft = async () => {
    if (!draft || !draft.title.trim() || !draft.platforms.length) return
    setSaving(true)
    try {
      const r = await fetch('/api/materials', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(draft),
      })
      if (!r.ok) throw new Error(await r.text())
      const saved: Material = await r.json()
      setDraft(null)
      // 新建完直接选中,接着就能派发
      if (!draft.id) setSel(new Set([...sel, saved.id]))
      load()
    } catch (e: any) {
      setErr(String(e.message || e))
    } finally {
      setSaving(false)
    }
  }

  const removeMaterial = async (id: string) => {
    try {
      const material = items.find(item => item.id === id)
      if (!material?.revision) throw new Error('素材版本不可用，请刷新后重试')
      const query = new URLSearchParams({ id, revision: String(material.revision) })
      const response = await fetch('/api/materials?' + query, { method: 'DELETE' })
      if (!response.ok) throw new Error(await response.text())
      setDetail(null)
      load()
    } catch (reason) { setErr(String(reason)) }
  }

  // 派发:素材 + 流程 + 设备 → 服务端展开插槽(图片有几张就展开几步)→ 下发。
  //
  // 展开【在服务端做】,不在这里拼步骤:同一套展开逻辑前后端各写一遍,
  // 迟早会不一致 —— 而这套逻辑里全是真机上踩出来的细节(固定目录、勾选圈、
  // 按钮文字带计数),写两遍就是错两遍。
  const doDispatch = async () => {
    if (!flow) return
    setDispatching(true)
    setDispatchErr('')
    try {
      const r = await fetch('/api/dispatch', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json; charset=utf-8' },
        body: JSON.stringify({
          materialIds: [...sel],
          flow,
          deviceIds: [...devSel].filter((id) => !(skipDup && isDup(id))),
          pair: pairMode,
        }),
      })
      // 服务端把校验失败的原因写在响应体里(素材比设备多、插槽没数据……),
      // 直接显示出来 —— 只说"派发失败"等于让人去翻服务端日志
      if (!r.ok) throw new Error((await r.text()).trim() || 'HTTP ' + r.status)
      setDispatchOpen(false)
      setSel(new Set())
      load() // 刷新「已派发」计数
    } catch (e: any) {
      setDispatchErr(String(e.message || e))
    } finally {
      setDispatching(false)
    }
  }

  // 上传图片:多选,返回 URL 后填进草稿
  const uploadImages = async (files: FileList | null) => {
    if (!draft || !files?.length) return
    const fd = new FormData()
    Array.from(files).forEach((f) => fd.append('file', f))
    try {
      const r = await fetch('/api/materials/upload', { method: 'POST', body: fd })
      if (!r.ok) throw new Error(await r.text())
      const d = await r.json()
      setDraft({ ...draft, images: [...draft.images, ...(d.urls || [])] })
    } catch (e: any) {
      setErr(String(e.message || e))
    }
  }

  const toggle = (id: string) => {
    const next = new Set(sel)
    next.has(id) ? next.delete(id) : next.add(id)
    setSel(next)
  }

  // 某设备是否已收到过【当前所选的全部素材】。
  // 判据来自服务端的发布记录,不是让人自己记。默认只用来提示,不拦人 ——
  // 同一条素材再发一次是正常需求(改过图、隔了些天、上次没发成)。
  const isDup = (deviceId: string) =>
    sel.size > 0 && [...sel].every((mid) => (sentTo[mid] || []).includes(deviceId))

  const pickedDevices = devices.filter((d) => devSel.has(d.id) && d.online && !(skipDup && isDup(d.id)))
  // 选中的设备里有几台是重发 —— 数出来告诉用户,免得他没注意那几个小标记
  const dupPicked = devices.filter((d) => devSel.has(d.id) && d.online && isDup(d.id)).length
  const taskCount = pairMode === 'one' ? Math.min(sel.size, pickedDevices.length) : sel.size * pickedDevices.length

  return (
    <main className="mat">
      <div className="mat-head">
        <div>
          <div className="mat-title">
            素材库
            {matPlatform && <span className="mat-scope">{platformOf(matPlatform)?.icon} {labelOf(matPlatform)}</span>}
          </div>
          <div className="hint">
            {matPlatform
              ? `仅显示适用于${labelOf(matPlatform)}的素材 · 一条素材可同时适用多个平台`
              : '一条素材可派发到多台设备 · 每台设备 = 一个账号'}
          </div>
        </div>
        <div className="spacer" />
        <Button variant="default" size="xs">批量导入</Button>
        <Button size="xs" onClick={() => setDraft(blankDraft(matPlatform))}>+ 新建素材</Button>
      </div>

      <div className="mat-filters">
        {FILTERS.map((f) => (
          <button key={f} className={'chip' + (filter === f ? ' on' : '')} onClick={() => setFilter(f)}>
            {f}
          </button>
        ))}
        <span className="sep" />
        {allTags.map((t) => (
          <button key={t} className={'chip' + (tag === t ? ' on' : '')} onClick={() => setTag(tag === t ? null : t)}>
            {t}
          </button>
        ))}
        <div className="spacer" />
        <TextInput size="xs" placeholder="搜索标题" value={kw} onChange={(e) => setKw(e.currentTarget.value)} style={{ width: 160 }} />
      </div>

      {err && <div className="tip" style={{ borderColor: 'var(--off)' }}>加载失败:{err}</div>}

      {loading ? (
        <div className="empty" style={{ marginTop: 40 }}>加载中…</div>
      ) : list.length === 0 ? (
        <div className="empty" style={{ marginTop: 40 }}>
          {items.length === 0 ? '素材库还是空的,点右上角「+ 新建素材」开始' : '没有符合条件的素材'}
        </div>
      ) : (
        <div className="matgrid">
          {list.map((m) => {
            const n = sent[m.id] || 0
            return (
              <div
                key={m.id}
                className={'matcard' + (sel.has(m.id) ? ' on' : '')}
                onClick={() => toggle(m.id)}
                onDoubleClick={() => setDetail(m)}
                title="单击选择 · 双击查看详情"
              >
                <div className="mat-thumb">
                  {m.images?.length ? (
                    <img src={assetURL(m.images[0])} alt="" />
                  ) : (
                    <div className="mat-noimg">无图</div>
                  )}
                  <span className="mat-tick">{sel.has(m.id) ? '✓' : ''}</span>
                  {m.images?.length > 0 && <span className="mat-imgs">{m.images.length} 图</span>}
                  {/* 编辑入口直接摆在卡片上。原先只能"双击卡片→详情弹窗→编辑",
                      而双击是个没有任何提示的隐藏交互 —— 等于没有编辑功能。
                      stopPropagation 是必须的:不拦住的话点编辑会顺带把卡片选中。 */}
                  <button
                    className="mat-edit"
                    title="编辑素材"
                    onClick={(e) => { e.stopPropagation(); setDraft(m) }}
                  >
                    编辑
                  </button>
                  {/* 删除也摆在卡片上:原先只能进详情弹窗才能删,而进详情要双击 ——
                      一个没提示的隐藏交互后面藏着另一个功能,等于没有。
                      带确认:删素材会连图片一起删掉,误点没法撤销。 */}
                  <button
                    className="mat-del"
                    title="删除素材"
                    onClick={(e) => {
                      e.stopPropagation()
                      if (confirm(`删除「${m.title}」?图片也会一并删除,不可恢复。`)) removeMaterial(m.id)
                    }}
                  >
                    删除
                  </button>
                </div>
                <div className="mat-meta">
                  <div className="mat-name">{m.title}</div>
                  <div className="mat-state">
                    {n > 0 ? <span className="mat-pill sent">已派发 {n}</span> : <span className="mat-pill new">未派发</span>}
                    {/* 适用平台:一眼看出这条素材还能投哪儿 */}
                    <span className="mat-plats" title={m.platforms.map(labelOf).join(' / ')}>
                      {m.platforms.map((k) => platformOf(k)?.icon).join('')}
                    </span>
                  </div>
                </div>
              </div>
            )
          })}
        </div>
      )}

      {/* 底部操作栏:批量场景下选择状态与主操作要始终可见 */}
      <div className="matbar">
        <b>已选 {sel.size} 条</b>
        <span className="hint">{sel.size ? `已选 ${sel.size} 条,可发给多台设备(同设备内排队依次发)` : '选择素材后可批量派发'}</span>
        <div className="spacer" />
        <Button variant="default" size="xs" disabled={!sel.size} onClick={() => setSel(new Set())}>取消选择</Button>
        <Button size="xs" disabled={!sel.size} onClick={() => setDispatchOpen(true)}>派发到设备 →</Button>
      </div>

      <Modal opened={dispatchOpen} onClose={() => setDispatchOpen(false)} title={`派发 ${sel.size} 条素材`} size="lg" centered>
        <div className="mat-form">
          <div className="mat-field">
            <label>平台</label>
            <Select
              size="xs"
              data={PLATFORMS.map((p) => ({ value: p.key, label: `${p.icon} ${p.label}` }))}
              defaultValue={matPlatform ?? PLATFORMS[0].key}
              allowDeselect={false}
            />
          </div>
          <div className="mat-field">
            <label>流程</label>
            <Select
              size="xs"
              data={flowNames}
              value={flow}
              onChange={setFlow}
              placeholder={flowNames.length ? '选择流程' : '还没有可用流程'}
              allowDeselect={false}
            />
          </div>

          <div className="mat-field">
            <label>设备(账号)</label>
            <div className="mat-devs">
              {devices.length === 0 && <div className="mat-dev"><span className="hint">还没有设备上线</span></div>}
              {devices.map((d) => {
                const dup = isDup(d.id)
                // 「发过这条」只是提示,不拦人:同一条素材再发一次是正常需求
                // (改过图、隔了些天、上次没发好)。真正发不了的只有离线。
                const blocked = !d.online
                return (
                  <div key={d.id} className={'mat-dev' + (blocked ? ' dis' : '')}>
                    <Checkbox
                      size="xs"
                      disabled={blocked}
                      checked={devSel.has(d.id) && !blocked}
                      onChange={() => {
                        const n = new Set(devSel)
                        n.has(d.id) ? n.delete(d.id) : n.add(d.id)
                        setDevSel(n)
                      }}
                    />
                    <span className={'dot' + (d.online ? ' on' : '')} />
                    <b>{d.name || d.id}</b>
                    <span className="hint">{d.group || d.model || d.id}</span>
                    <div className="spacer" />
                    {dup && <span className="mat-pill dup" title="这台设备发过这条素材,仍可再发">发过这条</span>}
                    {!d.online ? <span className="hint">离线</span> : <span className="hint">在线</span>}
                  </div>
                )
              })}
            </div>
          </div>

          <div className="mat-field">
            <label>派发方式</label>
            <Radio.Group value={pairMode} onChange={setPairMode}>
              <div className="mat-opt">
                <Radio size="xs" value="each" label={`每台都发全部(${sel.size} 条 × ${pickedDevices.length} 台 = ${sel.size * pickedDevices.length} 个任务)`} />
                <div className="hint">
                  选中的每条素材都发给每台设备。<b>同一台设备上排队依次发</b>(一条发完再发下一条,
                  绝不让两条流程同时操作一块屏幕);不同设备之间并行。
                </div>
              </div>
              <div className="mat-opt">
                <Radio size="xs" value="one" label="一对一(第 i 条 → 第 i 台)" />
                <div className="hint">每个号发不同内容,养号铺量用。素材条数不能多于设备台数。</div>
              </div>
            </Radio.Group>
          </div>

          <div className="mat-field">
            <label>发布前处理</label>
            <div className="mat-opt">
              <Checkbox size="xs" checked={diff} onChange={(e) => setDiff(e.currentTarget.checked)} label="图片差异化" />
              <div className="hint">随机水印位置 + 微裁剪 + 重写 EXIF。同一张图发给多个账号会被平台判定重复,建议保持开启</div>
            </div>
            <div className="mat-opt">
              <Checkbox size="xs" checked={skipDup} onChange={(e) => setSkipDup(e.currentTarget.checked)} label="跳过已发过的组合" />
              <div className="hint">
                默认<b>不跳过</b> —— 同一条素材再发一次是正常需求(改过图、隔了些天、上次没发成)。
                勾上才按发布记录自动排除;不勾也会在设备后面标「发过这条」提醒你。
              </div>
            </div>
          </div>

          <div className="tip">
            将产生 <b>{taskCount}</b> 个任务。图片需先下载到设备再发布,单条约 3–8 秒;派发后可在设备页查看每台的执行进度。
            {dupPicked > 0 && (
              <>
                {' '}其中 <b>{dupPicked}</b> 台以前发过这条素材,会<b>再发一次</b>。
              </>
            )}
          </div>

          {dispatchErr && <div className="mat-err">{dispatchErr}</div>}

          <div className="mat-actions">
            <Button variant="default" size="xs" onClick={() => setDispatchOpen(false)}>取消</Button>
            <Button size="xs" loading={dispatching} disabled={taskCount === 0 || !flow} onClick={doDispatch}>
              立即派发
            </Button>
          </div>
        </div>
      </Modal>

      <Modal
        opened={!!draft}
        onClose={() => setDraft(null)}
        title={draft?.id ? '编辑素材' : '新建素材'}
        size="lg"
        centered
      >
        {draft && (
          <div className="mat-form">
            <div className="mat-field">
              <label>标题</label>
              <TextInput
                size="xs"
                placeholder="如:红烧肉的家常做法"
                value={draft.title}
                onChange={(e) => setDraft({ ...draft, title: e.currentTarget.value })}
              />
            </div>

            <div className="mat-field">
              <label>正文</label>
              <Textarea
                size="xs"
                autosize
                minRows={3}
                maxRows={8}
                placeholder="发布时作为笔记正文;可留占位符,派发时按设备替换"
                value={draft.body}
                onChange={(e) => setDraft({ ...draft, body: e.currentTarget.value })}
              />
            </div>

            <div className="mat-field">
              <label>图片(点「设为主图」选封面)</label>
              <div className="mat-shots">
                {draft.images.map((src, i) => {
                  const isCover = (draft.cover ?? 0) === i
                  return (
                    <div key={src} className={'mat-shot' + (isCover ? ' cover' : '')}>
                      <img src={assetURL(src)} alt="" />
                      {/* 移除改成角标按钮:原先整张图都是"点击移除",
                          想设主图就没法点了,而且误删概率高 */}
                      <span
                        className="mat-shotx"
                        title="移除这张"
                        onClick={() => {
                          const images = draft.images.filter((_, k) => k !== i)
                          // 删掉的图在主图前面的话,主图下标要跟着往前挪,否则封面会串到别的图上
                          let cover = draft.cover ?? 0
                          if (i < cover) cover--
                          else if (i === cover) cover = 0
                          setDraft({ ...draft, images, cover: Math.max(0, Math.min(cover, images.length - 1)) })
                        }}
                      >×</span>
                      {isCover ? (
                        <span className="mat-cover-tag">主图</span>
                      ) : (
                        <span className="mat-setcover" onClick={() => setDraft({ ...draft, cover: i })}>设为主图</span>
                      )}
                    </div>
                  )
                })}
                <label className="mat-addshot">
                  ＋
                  <input type="file" accept="image/*" multiple hidden
                         onChange={(e) => { uploadImages(e.currentTarget.files); e.currentTarget.value = '' }} />
                </label>
              </div>
              <div className="hint" style={{ marginTop: 6 }}>
                主图会作为笔记<b>封面</b>(小红书取第一张)。派发时按账号做差异化(随机水印位置 + 微裁剪 + 重写 EXIF),原图只存一份。
              </div>
            </div>

            {/* 平台多选 —— 一条素材建一次,能投多个平台 */}
            <div className="mat-field">
              <label>适用平台(可多选)</label>
              <div className="mat-plsel">
                {PLATFORMS.map((p) => {
                  const on = draft.platforms.includes(p.key)
                  return (
                    <button
                      key={p.key}
                      className={'mat-plchip' + (on ? ' on' : '')}
                      onClick={() =>
                        setDraft({
                          ...draft,
                          platforms: on
                            ? draft.platforms.filter((k) => k !== p.key)
                            : [...draft.platforms, p.key],
                        })
                      }
                    >
                      <span className="ic">{p.icon}</span>
                      {p.label}
                      {on && <span className="tk">✓</span>}
                    </button>
                  )
                })}
              </div>
              <div className="hint" style={{ marginTop: 6 }}>
                素材本身与平台无关。这里只标记它能投哪些平台;各平台的图片比例、文案长度等差异由「流程」处理
              </div>
            </div>

            {/* 商品属性 —— 只在勾了需要它的平台时出现。
                内容(标题/正文/图)是平台无关的,但闲鱼这类要发「商品」的平台还得填价格、成色。
                字段定义在 platforms.ts 的 fields 里,加平台不用改这段。 */}
            {fieldsOf(draft.platforms).length > 0 && (
              <div className="mat-field">
                <label>商品属性</label>
                {fieldsOf(draft.platforms).map((f) => (
                  <div key={f.key} style={{ marginBottom: 8 }}>
                    <input
                      value={draft.extras?.[f.key] ?? ''}
                      placeholder={f.label + (f.placeholder ? ' · ' + f.placeholder : '')}
                      inputMode={f.numeric ? 'decimal' : undefined}
                      onChange={(e) =>
                        setDraft({
                          ...draft,
                          extras: { ...(draft.extras ?? {}), [f.key]: e.currentTarget.value },
                        })
                      }
                    />
                    {f.hint && <div className="hint" style={{ marginTop: 4 }}>{f.hint}</div>}
                  </div>
                ))}
                <div className="hint" style={{ marginTop: 6 }}>
                  这些是<b>发布时要填进 App 的字段</b>,派发时直接送进流程(流程里写「变量」取用)。
                  字段名用通用叫法(价格 / 成色),换个电商平台同一条素材能直接复用
                </div>
              </div>
            )}

            <div className="mat-field">
              <label>标签</label>
              <TagsInput
                size="xs"
                placeholder="回车添加"
                data={allTags}
                value={draft.tags}
                onChange={(v) => setDraft({ ...draft, tags: v })}
              />
            </div>

            {(!draft.title.trim() || !draft.platforms.length) && (
              <div className="tip">标题和至少一个适用平台是必填的</div>
            )}

            <div className="mat-actions">
              <Button variant="default" size="xs" onClick={() => setDraft(null)}>取消</Button>
              <Button size="xs" loading={saving} disabled={!draft.title.trim() || !draft.platforms.length} onClick={saveDraft}>
                {draft.id ? '保存' : '创建并选中'}
              </Button>
            </div>
          </div>
        )}
      </Modal>

      <Modal opened={!!detail} onClose={() => setDetail(null)} title={detail?.title} size="md" centered>
        {detail && (
          <div className="mat-form">
            <div className="mat-shots">
              {detail.images?.length
                ? detail.images.map((src) => <div key={src} className="mat-shot"><img src={assetURL(src)} alt="" /></div>)
                : <span className="hint">没有图片</span>}
            </div>
            <div className="mat-field">
              <label>正文</label>
              <div className="hint">{detail.body}</div>
            </div>
            <div className="mat-field">
              <label>适用平台</label>
              <div className="mat-plsel">
                {detail.platforms.map((k) => (
                  <span key={k} className="mat-plchip on">
                    <span className="ic">{platformOf(k)?.icon}</span>
                    {labelOf(k)}
                  </span>
                ))}
              </div>
            </div>
            <div className="mat-field">
              <label>发布记录</label>
              {!(sentTo[detail.id] || []).length ? (
                <div className="hint">还没有派发过</div>
              ) : (
                <div className="mat-recs">
                  {(sentTo[detail.id] || []).map((did) => {
                    const d = devices.find((x) => x.id === did)
                    return (
                      <div key={did} className="mat-rec">
                        <b>{d?.name || did}</b>
                        <span className="hint">{d?.group || ''}</span>
                        <div className="spacer" />
                        <span className="c-ok">已发</span>
                      </div>
                    )
                  })}
                </div>
              )}
            </div>
            <div className="mat-actions">
              <Button variant="default" size="xs" color="red" onClick={() => removeMaterial(detail.id)}>删除</Button>
              <div className="spacer" />
              <Button variant="default" size="xs" onClick={() => setDetail(null)}>关闭</Button>
              <Button size="xs" onClick={() => { setDraft(detail); setDetail(null) }}>编辑</Button>
            </div>
          </div>
        )}
      </Modal>
    </main>
  )
}
