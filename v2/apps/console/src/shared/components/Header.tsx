import { useCallback, useEffect, useState } from 'react'
import { useStore, usePerm, visibleOf, inTauri, type DevStatus } from '../../app/store'
import { AccountChip } from '../../features/admin/AccountChip'
import { RemovedDevices } from '../../features/devices/RemovedDevices'
import { DeviceRemove } from '../../features/devices/DeviceRemove'
import type { DeviceInfo } from '../types'

// 顶栏。分两行:
//
//  第一行 = 页面身份(标题 + 在线/离线 + 主操作 + 全局图标),【所有页面都有】
//  第二行 = AI员工 的搜索/筛选/批量,【只在 AI员工 页出现】
//
// 【为什么要分开】。原来是一整行,而且不管在哪个页面都挂着"全选/键鼠同步/主页/返回/
// 缩放"这一串 —— 在「卡密」「成员」这些页面上,那些按钮点了没有任何意义,
// 却一直占着最显眼的位置。工具栏应该跟着内容走。
const TITLES: Record<string, string> = {
  devices: 'AI员工',
  flash: '接入AI员工',
  scripts: '工作流',
  content: '素材库',
  tasks: '任务',
  results: '成果中心',
  members: '成员',
  customers: '客户',
  tokens: '卡密',
  audit: '操作日志',
}

export function Header() {
  const {
    filter, setFilter, status, setStatus, onlineFirst, setOnlineFirst,
    selected, selectAll, syncKM, setSyncKM, send, devices, view, setView,
    setSettingsOpen, setKernelOpen, setShellOpen,
  } = useStore()
  const canControl = usePerm('device:control')
  const canAdmin = usePerm('device:admin')
  const canSettings = usePerm('settings:edit')

  const vis = visibleOf(devices, filter, status, onlineFirst)
  const allSel = vis.length > 0 && vis.every((d) => selected.has(d.id))
  const online = devices.filter((d) => d.online).length
  const isDevices = view === 'devices'

  // 已移除的员工(可恢复)。列表拿在这一层,是因为筛选条上要显示【数量】——
  // 数字为 0 时整个入口不出现,不给正常使用的人添一个永远是空的按钮。
  //
  // 【为什么用 devices.length 当刷新触发器】:移除成功后服务端会重广播设备列表,
  // devices.length 随之变化 —— 顺着这条已有的信号刷新,不用另开一路推送。
  // 恢复那条路不会让 devices.length 变(设备要等自己重连才上线),
  // 所以 RemovedDevices 里恢复完会主动调 reload。
  const [removed, setRemoved] = useState<DeviceInfo[]>([])
  const [showRemoved, setShowRemoved] = useState(false)
  const [removing, setRemoving] = useState(false) // 批量移除确认框
  // 手机上筛选条默认收起(见 styles.css 的 .toolbar:not(.open))。
  //
  // 【为什么状态在这里、显隐交给 CSS】:桌面上筛选条【永远显示】,不该受这个开关影响。
  // 用 JS 判断宽度的话,窗口一缩到 720 以下筛选条就凭空消失,而用户什么也没点 ——
  // 而且 JS 首帧拿不到正确宽度,会先显示再收起、闪一下。
  // 交给媒体查询:桌面根本不看这个 class,手机才看。
  const [toolOpen, setToolOpen] = useState(false)
  const canRemove = usePerm('device:remove')
  const reloadRemoved = useCallback(() => {
    if (!canRemove) return // 没权限的人看不到这个入口,也就不用查
    fetch('/api/devices?removed=1')
      .then((r) => (r.ok ? r.json() : []))
      .then((l) => setRemoved(Array.isArray(l) ? l : []))
      .catch(() => setRemoved([]))
  }, [canRemove])
  useEffect(() => {
    if (isDevices) reloadRemoved()
  }, [isDevices, devices.length, reloadRemoved])

  const batchKey = (key: number) => {
    const ids = [...selected]
    if (!ids.length) {
      alert('先在网格里勾选 AI员工')
      return
    }
    send({ type: 'batch', deviceIds: ids, cmd: { cmd: 'key', key } })
  }
  const setZoom = (v: number) => document.documentElement.style.setProperty('--cell', v + 'px')

  return (
    <>
      <header>
        <span className="page-name">{TITLES[view] || '云控台'}</span>
        {/* 在线/离线摆在标题边上:这是进来第一眼要知道的事(有几台能干活),
            原来只能自己数网格里的绿点。 */}
        {isDevices && (
          <>
            <span className="stat on"><i className="dot" />{online} 在线</span>
            <span className="stat off"><i className="dot" />{devices.length - online} 离线</span>
          </>
        )}
        <span className="spacer" />
        {/* 主操作:接入新 AI员工。装机要 adb,只有客户端壳里做得了 ——
            浏览器里给一句能照着做的话,而不是一个点了没反应的按钮。 */}
        {inTauri() ? (
          <button className="btn primary" onClick={() => setView('flash')}>＋ 接入新AI员工</button>
        ) : (
          <span className="hint-inline" title="装机要用 adb,浏览器里做不到">
            接入新员工请用桌面客户端
          </span>
        )}
        {/* 手机上筛选条默认收起,这是它的开关。桌面看不到它(筛选条常驻)。
            图标用 🔍 而不是"筛选"两个字:顶栏在手机上寸土必争,而放大镜是通用符号。 */}
        {isDevices && (
          <button
            className={'btn only-narrow' + (toolOpen ? ' primary' : '')}
            title="搜索和筛选"
            onClick={() => setToolOpen(!toolOpen)}
          >
            🔍
          </button>
        )}
        {/* 按钮文字包在 .btxt 里:手机上只留图标(见 styles.css)。
            功能一个没少,只是不写字 —— 顶栏原来横向放不下,要横滑才够得着「设置」。 */}
        <button className="btn" disabled={!canAdmin}
          title={canAdmin ? '远程执行:把一段 shell 脚本下发到选中的 AI员工 并回传输出' : '需要设备管理权限'}
          onClick={() => setShellOpen(true)}>$<span className="btxt"> 执行</span></button>
        <button className="btn" disabled={!canAdmin}
          title={canAdmin ? '内核更新:把新的 agent+so 推给 AI员工(自行下载→校验→切槽→重启,失败自动回滚)' : '需要设备管理权限'}
          onClick={() => setKernelOpen(true)}>⬆<span className="btxt"> 内核</span></button>
        <button className="btn" disabled={!canSettings}
          title={canSettings ? '系统设置(公网 frpc 地址等)' : '当前角色无权修改设置'}
          onClick={() => setSettingsOpen(true)}>⚙<span className="btxt"> 设置</span></button>
        <AccountChip />
      </header>

      {/* 勾了设备就自动展开。
          【为什么】筛选条上有「移除」,而它【没勾选就是禁用的】—— 所以没勾选时收起来
          一点功能都不损失;一旦勾了,那一行立刻带着可用的「移除」和「全选」出现,
          不用先想起来去点 🔍。这条也顺带回答了"移除会不会被藏起来找不到"。 */}
      {isDevices && (
        <div className={'toolbar' + (toolOpen || selected.size ? ' open' : '')}>
          <input
            className="search"
            placeholder="搜索名称、ID、型号或分组"
            value={filter}
            onChange={(e) => setFilter(e.target.value)}
          />
          <span className="chips">
            {([['all', '全部'], ['online', '在线'], ['offline', '离线']] as [DevStatus, string][]).map(
              ([k, label]) => (
                <button
                  key={k}
                  className={'chip' + (status === k ? ' on' : '')}
                  onClick={() => setStatus(k)}
                >
                  {label}
                </button>
              ),
            )}
          </span>
          <button
            className={'chip' + (onlineFirst ? ' on' : '')}
            title="把离线的排到后面"
            onClick={() => setOnlineFirst(!onlineFirst)}
          >
            ● 在线优先
          </button>
          {/* 「已移除」只在真有的时候出现。移除是可恢复的,但看不到这个入口的话,
              "可恢复"对用户等于不存在 —— 点错一下就只能扛 USB 线去手机跟前重装。 */}
          {!!removed.length && (
            <button
              className="chip warn"
              title="移除掉的AI员工还留着档案,可以恢复接入"
              onClick={() => setShowRemoved(true)}
            >
              🗑 已移除 {removed.length}
            </button>
          )}
          <span className="sep" />
          <label className="chk">
            <input type="checkbox" checked={allSel} onChange={(e) => selectAll(e.target.checked)} />
            全选{vis.length ? `(${vis.length})` : ''}
          </label>
          <label className="chk">
            <input type="checkbox" checked={syncKM} onChange={(e) => setSyncKM(e.target.checked)} />
            键鼠同步
          </label>
          {/* 移除放在「全选」旁边、常驻可见。
              【为什么不只放在批量条里】批量条要先勾选设备才出现,而"这台不用了/要换机"
              的人第一反应是找一个叫"移除"的东西 —— 找不到就以为做不到(这功能原来
              就藏在侧栏悬停出来的 ✏ 弹窗里,等于不存在)。
              常驻但【没勾选就禁用】:既看得见,又点不着,不会误删。 */}
          {canRemove && (
            <button
              className="btn danger"
              disabled={!selected.size}
              title={selected.size ? `移除已选的 ${selected.size} 台(可选择是否清空手机)` : '先在网格里勾选AI员工'}
              onClick={() => setRemoving(true)}
            >
              🗑 移除{selected.size ? `(${selected.size})` : ''}
            </button>
          )}
          <span className="sep" />
          {/* 按权限禁用而不是隐藏 —— 布局稳定,也让人知道有这功能、只是自己没权限 */}
          <button className="btn" disabled={!canControl} onClick={() => batchKey(3)}>主页</button>
          <button className="btn" disabled={!canControl} onClick={() => batchKey(4)}>返回</button>
          <button className="btn" disabled={!canControl} onClick={() => batchKey(187)}>多任务</button>
          <span className="spacer" />
          <span className="zoom">
            缩放 <input type="range" min={110} max={260} defaultValue={150} onChange={(e) => setZoom(+e.target.value)} />
          </span>
        </div>
      )}
      {showRemoved && (
        <RemovedDevices
          list={removed}
          onClose={() => setShowRemoved(false)}
          onChanged={reloadRemoved}
        />
      )}
      {removing && (
        <DeviceRemove
          devs={devices.filter((d) => selected.has(d.id))}
          onClose={() => setRemoving(false)}
          onDone={() => {
            selectAll(false) // 移掉的那些已经不在了,勾选状态留着只会误导
            reloadRemoved()
          }}
        />
      )}
    </>
  )
}
