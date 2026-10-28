import { useEffect, useState } from 'react'
import { Button, Modal, SegmentedControl, TextInput } from '@mantine/core'
import { assetURL } from '../../app/store'
import { platformOf, typesOf } from '../../shared/platforms'

// 发布类型 —— 【在挑素材时就让用户定死】发图文 / 文字 / 闲置…… 这样入口路径由用户选定,
// AI 不用在岔路口猜(之前 AI 把"发图文"点成了"写想法")。
//
// 【为什么从固定的联合类型改成 string】类型是【随平台变】的:小红书有图文/文字/视频,
// 闲鱼只有「闲置」。写死成联合类型就意味着加一个平台要回来改类型定义,
// 而选项本身已经在平台注册表里了(platforms.ts 的 types)。
// 它同时也是流程的「意图」—— 派发时 平台 + 类型 一起查流程库。
export type PubType = string

// 末尾动作 —— 存草稿(存草稿箱,可删,不公开)/ 直接发布(公开到账号,不可逆)。默认存草稿更稳。
export type PubFinish = '草稿' | '发布'

// 类型的小图标。纯装饰,查不到就不显示 —— 不能因为加了个新类型没配图标就显示成空白。
const TYPE_ICON: Record<string, string> = { 图文: '📷 ', 文字: '📝 ', 视频: '🎬 ', 闲置: '🐟 ' }

// 对话里「从素材库挑内容」的选择器。缩略图网格 + 多选 + 选流程,
// 照 ChatGPT/Claude 挂附件那套:选完关掉,选中的素材以缩略图小卡挂回输入框。
//
// 【为什么不复用 Materials.tsx 的派发弹窗】那个是"素材库页 → 多设备派发",
// 带设备勾选/配对方式/差异化一整套;这里是"当前这一台"的轻量挂载,只要挑素材 + 定流程。
// 两个场景 UI 诉求不同,硬合一个组件会互相将就。派发的执行仍走同一个 /api/dispatch。

export interface PickMaterial {
  id: string
  title: string
  images: string[]
  platforms: string[]
}

export function MaterialPicker({
  opened,
  onClose,
  onConfirm,
}: {
  opened: boolean
  onClose: () => void
  onConfirm: (materials: PickMaterial[], type: PubType, finish: PubFinish) => void
}) {
  const [items, setItems] = useState<PickMaterial[]>([])
  const [sel, setSel] = useState<Set<string>>(new Set())
  const [kw, setKw] = useState('')
  const [pub, setPub] = useState<PubType>('图文')
  const [finish, setFinish] = useState<PubFinish>('草稿')
  const [loading, setLoading] = useState(false)
  const [err, setErr] = useState('')

  // 打开时才拉素材,关掉不占请求。不再挑流程 —— 挂了素材就交给 AI 学/回放(见 ChatPanel.doDispatch)。
  useEffect(() => {
    if (!opened) return
    setLoading(true)
    setErr('')
    fetch('/api/materials')
      .then((r) => (r.ok ? r.json() : Promise.reject(new Error('HTTP ' + r.status))))
      .then((m) => setItems(m.items || []))
      .catch((e) => setErr(String(e.message || e)))
      .finally(() => setLoading(false))
  }, [opened])

  const list = items.filter((m) => !kw || m.title.includes(kw))
  const toggle = (id: string) =>
    setSel((p) => {
      const n = new Set(p)
      n.has(id) ? n.delete(id) : n.add(id)
      return n
    })

  // 可选的发布类型由【选中素材的平台】决定,不是一张写死的表。
  // 一条素材都没选时给出全部类型,免得那一栏空着看着像坏了。
  const picked = items.filter((m) => sel.has(m.id))
  const platformKeys = [...new Set(picked.flatMap((m) => m.platforms || []))]
  const availTypes = typesOf(platformKeys)
  const typeOptions = availTypes.length ? availTypes : typesOf(['xhs'])

  // 选中的素材换了平台,原来选的类型可能已经不在选项里(小红书的「图文」换到闲鱼就没有)。
  // 【必须跟着切】—— 留着一个不在选项里的值,SegmentedControl 会显示成没选中任何项,
  // 而派发时照样把那个值发出去,服务端报"流程库里没有这条流程",看着像后端的问题。
  useEffect(() => {
    if (typeOptions.length && !typeOptions.includes(pub)) setPub(typeOptions[0])
  }, [typeOptions.join(','), pub])

  const confirm = () => {
    if (!sel.size) return
    onConfirm(items.filter((m) => sel.has(m.id)), pub, finish)
    setSel(new Set())
    setKw('')
  }

  return (
    <Modal opened={opened} onClose={onClose} title="从素材库挑内容" size="lg" centered>
      <div className="mpick">
        <div className="mpick-top">
          {/* 发布类型:开头就定死走哪条路,不让 AI 猜。选项跟着选中素材的平台走 */}
          <SegmentedControl
            size="xs"
            value={pub}
            onChange={(v) => setPub(v as PubType)}
            data={typeOptions.map((t) => ({ label: (TYPE_ICON[t] ?? '') + t, value: t }))}
          />
          {/* 末尾动作:默认存草稿(可删、不公开),更稳;要真发才选发布 */}
          <SegmentedControl
            size="xs"
            value={finish}
            onChange={(v) => setFinish(v as PubFinish)}
            data={[
              { label: '💾 存草稿', value: '草稿' },
              { label: '🚀 发布', value: '发布' },
            ]}
          />
          <TextInput
            size="xs"
            placeholder="搜索标题"
            value={kw}
            onChange={(e) => setKw(e.currentTarget.value)}
            style={{ flex: 1 }}
          />
        </div>

        {err && <div className="mat-err">加载失败:{err}</div>}

        {loading ? (
          <div className="empty" style={{ padding: 30 }}>加载中…</div>
        ) : list.length === 0 ? (
          <div className="empty" style={{ padding: 30 }}>
            {items.length === 0 ? '素材库还是空的,先去「素材库」建一条' : '没有符合条件的素材'}
          </div>
        ) : (
          <div className="mpick-grid">
            {list.map((m) => (
              <div
                key={m.id}
                className={'mpick-card' + (sel.has(m.id) ? ' on' : '')}
                onClick={() => toggle(m.id)}
                title={m.title}
              >
                <div className="mpick-thumb">
                  {m.images?.length ? <img src={assetURL(m.images[0])} alt="" /> : <div className="mat-noimg">无图</div>}
                  <span className="mpick-tick">{sel.has(m.id) ? '✓' : ''}</span>
                  {m.images?.length > 0 && <span className="mat-imgs">{m.images.length} 图</span>}
                </div>
                <div className="mpick-name">{m.title}</div>
                <div className="mpick-plats">{m.platforms.map((k) => platformOf(k)?.icon).join('')}</div>
              </div>
            ))}
          </div>
        )}

        <div className="mat-actions">
          <Button variant="default" size="xs" onClick={onClose}>
            取消
          </Button>
          <Button size="xs" disabled={!sel.size} onClick={confirm}>
            选好 ({sel.size})
          </Button>
        </div>
      </div>
    </Modal>
  )
}
