import { useEffect } from 'react'
import { useStore, inTauri } from './store'
import { Header } from '../shared/components/Header'
import { Sidebar } from '../shared/components/Sidebar'
import { BatchBar } from '../features/control/BatchBar'
import { DeviceGrid } from '../features/devices/DeviceGrid'
import { GlobalChat } from '../features/ai/GlobalChat'
import { Automation } from '../features/workflows/Automation'
import { LogPanel } from '../shared/components/LogPanel'
import { Footer } from '../shared/components/Footer'
import { DeviceDetail } from '../features/control/DeviceDetail'
import { Settings } from '../features/admin/Settings'
import { Members } from '../features/admin/Members'
import { Customers } from '../features/admin/Customers'
import { Tokens } from '../features/admin/Tokens'
import { Audit } from '../features/admin/Audit'
import { Ops } from '../features/admin/Ops'
import { Flash } from '../features/devices/Flash'
import { KernelUpdate } from '../features/devices/KernelUpdate'
import { ShellRun } from '../features/control/ShellRun'
import { Materials } from '../features/materials/Materials'
import { Tasks } from '../features/runs/Tasks'
import { Models } from '../features/ai/Models'
import { TokenGate } from '../features/admin/TokenGate'
import { Results } from '../features/results/Results'

export function App() {
  const connect = useStore((s) => s.connect)
  const view = useStore((s) => s.view)
  const resultIdentity = useStore(s => `${s.me?.tenant || ''}:${s.me?.username || s.me?.name || ''}`)
  const openId = useStore((s) => s.openId)
  const settingsOpen = useStore((s) => s.settingsOpen)
  const kernelOpen = useStore((s) => s.kernelOpen)
  const shellOpen = useStore((s) => s.shellOpen)
  const setShellOpen = useStore((s) => s.setShellOpen)
  const setKernelOpen = useStore((s) => s.setKernelOpen)

  const loadIdentity = useStore((s) => s.loadIdentity)

  useEffect(() => {
    connect()
    void loadIdentity() // 菜单和按钮显隐都依赖它,进来先拉一次
  }, [connect, loadIdentity])

  return (
    <TokenGate>
    <div className="app-shell">
      <Sidebar />
      <div className="main-col">
        <Header />
        {view === 'devices' && (
          <>
            <BatchBar />
            <DeviceGrid />
            {/* 群发指令坞放在网格【下面、日志上面】:勾选在上、说话在下,
                视线和操作顺序一致(先挑人再派活)。它自己可收起,不占地方。 */}
            <GlobalChat />
            <LogPanel />
          </>
        )}
        {view === 'scripts' && <Automation />}
        {view === 'content' && <Materials />}
        {view === 'tasks' && <Tasks />}
        {view === 'results' && <Results key={resultIdentity} />}
        {view === 'members' && <Members />}
        {view === 'customers' && <Customers />}
        {view === 'tokens' && <Tokens />}
        {view === 'models' && <Models />}
        {view === 'audit' && <Audit />}
        {/* 运营看板：仅平台管理员可见（菜单由后端按 PlatformAdmin 下发） */}
        {view === 'ops' && <Ops />}
        {/* 【装机页切走时只隐藏,不卸载】。
            卸载会把这一批的进度、日志、事件监听全清掉,而 Rust 那边【还在装】——
            切回来看到的是"插上手机"第一屏,人会以为没在跑,于是又点一次装同一台。
            其它页面无所谓,它们的状态丢了重新拉一次就有。 */}
        {inTauri() && (
          <div style={{ display: view === 'flash' ? 'contents' : 'none' }}>
            <Flash />
          </div>
        )}
        <Footer />
      </div>
      {openId && <DeviceDetail />}
      {settingsOpen && <Settings />}
      {kernelOpen && <KernelUpdate onClose={() => setKernelOpen(false)} />}
      {shellOpen && <ShellRun onClose={() => setShellOpen(false)} />}
    </div>
    </TokenGate>
  )
}
