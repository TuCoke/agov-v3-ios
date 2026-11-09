import { NumberInput, Select, Stack, Switch, Text, Textarea, TextInput } from '@mantine/core'
import { useEffect, useMemo, useRef, useState } from 'react'

export type ParameterSchema = {
  type?: string; title?: string; description?: string; default?: unknown; enum?: unknown[]; enumNames?: string[]
  minLength?: number; maxLength?: number; minimum?: number; maximum?: number
  properties?: Record<string, ParameterSchema>; required?: string[]; items?: ParameterSchema
  // 【条件显示】模板可以声明"只有另一个字段取某些值时我才出现"。
  // 例：taskMode=只在处理消息时才需要回复模板/上限/演练开关，
  // 选"只浏览选品"时这些框全都不该出现，否则表单会劝退用户。
  visibleWhen?: { field: string; equals?: unknown[] }
}
export type ScriptTemplate = {
  id: string; version: string; digest: string; name: string; description: string; timeoutSec: number
  inputSchema: ParameterSchema
}
export type TemplateCatalog = { available: boolean; items: ScriptTemplate[] }
export const templateKey = (t: ScriptTemplate) => `${t.id}@${t.version}`

// fieldVisible 判断某个字段在当前取值下是否应该显示。
export function fieldVisible(field: ParameterSchema, value: Record<string, unknown>): boolean {
  const rule = field.visibleWhen
  if (!rule) return true
  const wanted = rule.equals ?? []
  // 没写 equals 视为"只要那个字段有值就显示"。
  if (!wanted.length) { const current = value?.[rule.field]; return current !== undefined && current !== null && current !== '' }
  return wanted.includes(value?.[rule.field])
}

export function parameterDefaults(schema: ParameterSchema): Record<string, unknown> {
  return Object.fromEntries(Object.entries(schema.properties || {}).flatMap(([key, field]) => {
    if (field.default !== undefined) return [[key, field.default]]
    if (field.type === 'boolean') return [[key, false]]
    if (field.type === 'object') return [[key, parameterDefaults(field)]]
    return []
  }))
}

const sameValue = (a: unknown, b: unknown) => {
  if (a === b) return true
  if (typeof a !== 'object' || typeof b !== 'object' || a === null || b === null) return false
  try { return JSON.stringify(a) === JSON.stringify(b) } catch { return false }
}

// rangeHint 把清单里的取值范围写成一句人话（"范围 1 ~ 5"）。
const rangeHint = (field: ParameterSchema) => {
  const hasMin = field.minimum !== undefined
  const hasMax = field.maximum !== undefined
  if (!hasMin && !hasMax) return ''
  if (hasMin && hasMax) return `范围 ${field.minimum} ~ ${field.maximum}`
  return hasMin ? `不小于 ${field.minimum}` : `不大于 ${field.maximum}`
}

// validateParams 在提交前把"服务端一定会拒绝的参数"翻译成人话。
//
// 【为什么必须有】服务端对越界/类型不符只回一个裸 400，前端不校验的话用户只看到
// "400 Bad Request"，不知道是哪个字段错了。数字框现在不会再偷偷把值夹回范围
// （那样等于程序替人改参数），所以这条前端校验是配套的安全网。
export function validateParams(schema: ParameterSchema, value: Record<string, unknown>): string | null {
  for (const [key, field] of Object.entries(schema.properties || {})) {
    // 被 visibleWhen 藏起来的字段不参与校验：用户看不到的框不该拦提交。
    if (!fieldVisible(field, value)) continue
    const title = field.title || key
    const current = value[key]
    const required = schema.required?.includes(key)
    if (field.type === 'object') {
      const nested = validateParams(field, (current && typeof current === 'object') ? current as Record<string, unknown> : {})
      if (nested) return `${title}：${nested}`
      continue
    }
    if (field.enum) {
      if (current === undefined || current === null || current === '') {
        if (required) return `${title} 不能为空`
        continue
      }
      if (!field.enum.includes(current)) return `${title} 取值无效`
      continue
    }
    if (field.type === 'boolean') continue
    if (field.type === 'integer' || field.type === 'number') {
      if (current === undefined || current === null || current === '') {
        if (required) return `${title} 不能为空`
        continue
      }
      const number = Number(current)
      if (!Number.isFinite(number)) return `${title} 必须是数字`
      if (field.type === 'integer' && !Number.isInteger(number)) return `${title} 必须是整数`
      if (field.minimum !== undefined && number < field.minimum) return `${title} 不能小于 ${field.minimum}`
      if (field.maximum !== undefined && number > field.maximum) return `${title} 不能大于 ${field.maximum}`
      continue
    }
    if (field.type === 'array') continue
    if (required && (current === undefined || current === null || String(current).trim() === '')) return `${title} 不能为空`
    if (typeof current === 'string') {
      if (field.minLength !== undefined && Array.from(current).length < field.minLength) return `${title} 至少 ${field.minLength} 个字`
      if (field.maxLength !== undefined && Array.from(current).length > field.maxLength) return `${title} 最多 ${field.maxLength} 个字`
    }
  }
  return null
}

// 参数表单只负责"收集输入"，最终校验始终由服务端完成。
//
// 【为什么表单自己持有一份草稿】原来完全受控于父组件：输入一个字 → 父组件 setState →
// 重新渲染 → 把 value 再传回来。只要父组件在这期间因为别的原因（设备列表心跳、
// 模板列表刷新、编辑数据回填）重建了一次 params，正在输入的值就会被打回默认值 ——
// 真机表现就是"换到下一个文本框，上一个框刚填的数又回去了"。
//
// 现在改成：表单内部维护 draft，用户输入只写 draft 并向上汇报；只有当"外部值"
// 与"我们最后汇报出去的值"不一致时（切换模板、编辑已有任务回填）才重置草稿。
export function TemplateParameters({ schema, value, onChange }: {
  schema: ParameterSchema; value: Record<string, unknown>; onChange: (v: Record<string, unknown>) => void
}) {
  const schemaKey = useMemo(() => JSON.stringify(schema ?? null), [schema])
  const [draft, setDraft] = useState<Record<string, unknown>>(() => ({ ...parameterDefaults(schema), ...value }))
  const emitted = useRef<Record<string, unknown> | null>(null)

  // 外部值变化才回灌：自己刚汇报出去的那一份不算"变化"，否则会把正在编辑的输入冲掉。
  useEffect(() => {
    if (emitted.current && sameValue(value, emitted.current)) return
    setDraft({ ...parameterDefaults(schema), ...value })
  }, [schemaKey, value, schema])

  const commit = (next: Record<string, unknown>) => {
    setDraft(next)
    emitted.current = next
    onChange(next)
  }

  return <Stack gap="sm">
    {Object.entries(schema.properties || {}).map(([key, field]) => {
      // 【按当前模式显示相关字段】选"只浏览选品"时不显示回复模板/演练开关，
      // 选"只处理消息"时不显示关键词/浏览数量/停留时间 —— 表单只留当前模式用得上的项。
      if (!fieldVisible(field, draft)) return null
      const label = field.title || key
      const required = schema.required?.includes(key)
      const current = draft[key]
      const set = (next: unknown) => commit({ ...draft, [key]: next })
      const common = { label, description: field.description, required }
      if (field.enum) return <Select key={key} {...common} clearable={!required}
        // 有 enumNames 就显示人话（"回到桌面（推荐）"），否则只能显示机器值（"home"）。
        data={field.enum.map((item, index) => ({ value: String(index), label: String(field.enumNames?.[index] ?? item) }))}
        value={current === undefined ? null : String(field.enum.findIndex(item => item === current))}
        onChange={index => set(index === null ? undefined : field.enum?.[Number(index)])} />
      if (field.type === 'boolean') return <Switch key={key} {...common} checked={current === true} onChange={e => set(e.currentTarget.checked)} />
      if (field.type === 'integer' || field.type === 'number') return <NumberInput key={key} {...common}
        min={field.minimum} max={field.maximum} allowDecimal={field.type !== 'integer'}
        // 【把允许范围写在字段下方】用户看不到 1~5 就很容易填 12、13，最后只收到一句
        // "不能大于 5"。范围直接摆出来，比事后报错有用。
        description={[field.description, rangeHint(field)].filter(Boolean).join(' · ') || undefined}
        // 【聚焦即全选】数字框默认把光标放在末尾：用户想填 1，结果在默认值 2 后面追加成
        // "21"，失焦又被夹到上限 5 —— 用户看到的就是"我填的值不见了/变成别的数"。
        // 只写 onFocus 不够：鼠标点击会在 focus 之后重新定位光标；放到下一帧再选，
        // 才能盖过这次默认定位（数字框不需要拖选文字）。
        onFocus={event => { const input = event.currentTarget; requestAnimationFrame(() => input.select()) }}
        // 【步进器与打字都必须守住范围】之前为了让越界值"原样保留"关掉了钳制，结果上下
        // 箭头能一路点到 12、13，提交时才报错。实时钳制（strict）让输入框永远停在
        // 1~5 之间：改不了非法值，也就不会有后面的 400。
        clampBehavior="strict"
        value={typeof current === 'number' ? current : current === '' || current === undefined ? '' : Number(current)}
        // 输入过程中 Mantine 可能给出字符串（"1." 这种中间态）：立刻归一成数字，
        // 否则提交时服务端会按类型不符回 400。
        onChange={event => {
          if (typeof event === 'number') { set(event); return }
          const text = String(event ?? '').trim()
          if (text === '') { set(''); return }
          const number = Number(text)
          set(Number.isFinite(number) ? number : text)
        }} />
      if (field.type === 'object') return <Stack key={key} gap="xs" pl="sm" style={{ borderLeft: '2px solid var(--mantine-color-dark-4)' }}>
        <Text size="sm" fw={500}>{label}</Text>
        <TemplateParameters schema={field} value={current && typeof current === 'object' && !Array.isArray(current) ? current as Record<string, unknown> : {}}
          onChange={next => set(next)} />
      </Stack>
      // 【数组字段默认按"一行一条"编辑】回复模板这类字段写成 JSON 数组太反人类：
      // 用户要么忘了引号，要么把整段粘进一个元素里。这里改成每行一个值，
      // 显示时把数组按行展开；只有整段是合法 JSON 数组（历史写法）时才按 JSON 解析。
      // 字段下方实时显示"共 N 条"，让"一行一条"这件事在界面上说得明白。
      if (field.type === 'array') {
        const rows = Array.isArray(current) ? current : []
        const countHint = Array.isArray(current) ? `共 ${rows.length} 条，每行一条，轮换使用` : '每行一条'
        return <Textarea key={key} {...common} minRows={4} autosize maxRows={10}
          description={[field.description, countHint].filter(Boolean).join(' · ') || undefined}
          placeholder={'一行一条，例如：\n在的，商品还在，可以直接拍下。\n价格已经是实价了。'}
          value={Array.isArray(current) ? current.map(String).join('\n')
            : typeof current === 'string' ? current : current === undefined ? '' : JSON.stringify(current)}
          onChange={e => {
            const raw = e.currentTarget.value
            if (raw.trim() === '') { set([]); return }
            if (/^\s*\[/.test(raw)) {
              try {
                const parsed = JSON.parse(raw)
                if (Array.isArray(parsed)) { set(parsed); return }
              } catch { /* 不是合法 JSON，落到按行处理 */ }
            }
            set(raw.split(/\r?\n/).map(item => item.trim()).filter(Boolean))
          }} />
      }
      return <TextInput key={key} {...common} minLength={field.minLength} maxLength={field.maxLength}
        value={typeof current === 'string' ? current : ''} onChange={e => set(e.currentTarget.value)} />
    })}
    {!Object.keys(schema.properties || {}).length && <Text size="sm" c="dimmed">此模板无需填写参数。</Text>}
  </Stack>
}
