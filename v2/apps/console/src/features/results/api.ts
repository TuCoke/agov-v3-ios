export type Destination = { enabled: boolean; categoryId: string; titleTemplate: string; subject: string; tags: string[] }
export const defaultDestination = (): Destination => ({ enabled: false, categoryId: '', titleTemplate: '{日期} · {业务对象} · {工作流名称}', subject: '', tags: [] })
export type ResultCategory = { id: string; name: string; version: number; archived: boolean; createdAt: number; updatedAt: number }
export type ResultItem = { key: string; kind: string; title: string; source: string; author: string; observedAt: number; markdown: string; data?: unknown }
export type ResultReport = { id: string; categoryId: string; title: string; subject: string; platform: string; tags: string[]; runId?: string; deviceId?: string; workflow?: string; state: string; executionState?: string; successBy?: string; version: number; createdAt: number; updatedAt: number; markdown: string; data?: unknown; items?: ResultItem[] }
export type ResultPage = { items: ResultReport[]; nextBefore?: number; nextId?: string; hasMore: boolean }
export async function resultRequest<T>(path: string, init?: RequestInit): Promise<T> {
  const r = await fetch(path, init)
  if (!r.ok) throw new Error((await r.text()) || `HTTP ${r.status}`)
  return r.json() as Promise<T>
}
export const STATE: Record<string, { label: string; color: string }> = { collecting: { label: '资料收集中', color: 'blue' }, ready: { label: '已归档', color: 'teal' }, failed: { label: '执行失败，保留已有资料', color: 'red' }, canceled: { label: '已取消，保留已有资料', color: 'gray' }, interrupted: { label: '中断，待核对', color: 'orange' } }

// 下载只在用户浏览器生成，不在服务端写 Markdown 文件。
export function downloadText(name: string, body: string, type = 'text/markdown;charset=utf-8') {
  const url = URL.createObjectURL(new Blob([body], { type }))
  const anchor = document.createElement('a'); anchor.href = url; anchor.download = name; anchor.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}
