// 时间表单转换集中管理，编辑时保留不能被可视化控件准确表达的规则。
export type Repeat = 'now' | 'once' | 'daily' | 'weekly' | 'monthly' | 'interval'

export function localDateTime(ms: number): string {
  const date = new Date(ms)
  if (!Number.isFinite(date.getTime())) return ''
  const part = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${part(date.getMonth() + 1)}-${part(date.getDate())}T${part(date.getHours())}:${part(date.getMinutes())}:${part(date.getSeconds())}`
}

export function readTiming(schedule: { cron?: string; timeZone?: string; nextAt: number; everySeconds: number }) {
  const base = { repeat: 'once' as Repeat, clock: '08:00', weekdays: [1], monthDay: '1', intervalValue: 60, advancedCron: '', timeZone: schedule.timeZone || 'UTC', onceAt: localDateTime(schedule.nextAt) }
  if (schedule.everySeconds > 0) return { ...base, repeat: 'interval' as Repeat, intervalValue: schedule.everySeconds / 60 }
  if (!schedule.cron) return base
  const [minute, hour, day, month, weekday] = schedule.cron.trim().split(/\s+/)
  if (/^\d+$/.test(minute) && /^\d+$/.test(hour) && month === '*') {
    const clock = `${hour.padStart(2, '0')}:${minute.padStart(2, '0')}`
    if (day === '*' && weekday === '*') return { ...base, clock, repeat: 'daily' as Repeat }
    if (day === '*' && /^[0-7](,[0-7])*$/.test(weekday)) return { ...base, clock, repeat: 'weekly' as Repeat, weekdays: [...new Set(weekday.split(',').map(v => Number(v) % 7))] }
    if (/^\d+$/.test(day) && weekday === '*') return { ...base, clock, repeat: 'monthly' as Repeat, monthDay: day }
  }
  return { ...base, repeat: 'daily' as Repeat, advancedCron: schedule.cron }
}

export function capabilityLabel(name?: string) {
  if (name === 'automation.dispatch') return '设备批次'
  if (name === 'ai.task') return 'AI 任务'
  if (name === 'workflow.dispatch') return '工作流'
  if (name?.startsWith('device.')) return '设备动作'
  return name ? '工具调用' : '—'
}
