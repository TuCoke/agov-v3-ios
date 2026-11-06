import { Fragment, type ReactNode } from 'react'
import { Code, Table, Text, Title } from '@mantine/core'

// 受控 Markdown 子集：内容始终作为 React 文本渲染，不接收原始 HTML、脚本或远程图片。
function inline(text: string): ReactNode {
  const chunks = text.split(/(\*\*[^*]+\*\*|`[^`]+`|\[[^\]]+\]\(https?:\/\/[^\s)]+\))/g)
  return chunks.map((s, i) => {
    if (s.startsWith('**') && s.endsWith('**')) return <strong key={i}>{s.slice(2, -2)}</strong>
    if (s.startsWith('`') && s.endsWith('`')) return <Code key={i}>{s.slice(1, -1)}</Code>
    const link = /^\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)$/.exec(s)
    if (link) return <a key={i} href={link[2]} target="_blank" rel="noopener noreferrer">{link[1]}</a>
    return <Fragment key={i}>{s}</Fragment>
  })
}
export function MarkdownView({ value }: { value: string }) {
  const lines = value.replace(/\r\n/g, '\n').split('\n')
  const blocks: ReactNode[] = []
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i]
    if (!line.trim()) continue
    if (/^\s*(```|~~~)/.test(line)) {
      const fence = line.trim().slice(0, 3); const body: string[] = []
      while (++i < lines.length && !lines[i].trim().startsWith(fence)) body.push(lines[i])
      blocks.push(<Code block key={i} my="sm" style={{ whiteSpace: 'pre-wrap', overflowWrap: 'anywhere' }}>{body.join('\n')}</Code>); continue
    }
    const heading = /^(#{1,4})\s+(.*)$/.exec(line)
    if (heading) { blocks.push(<Title key={i} order={Math.min(heading[1].length + 1, 6) as 2 | 3 | 4 | 5} mt="md" mb="xs">{inline(heading[2])}</Title>); continue }
    if (line.includes('|') && i + 1 < lines.length && /^\s*\|?[\s:|-]+\|[\s:|-]*$/.test(lines[i + 1])) {
      const split = (s: string) => s.trim().replace(/^\||\|$/g, '').split('|').map(v => v.trim())
      const headers = split(line); i++; const rows: string[][] = []
      while (i + 1 < lines.length && lines[i + 1].includes('|') && lines[i + 1].trim()) rows.push(split(lines[++i]))
      blocks.push(<Table.ScrollContainer key={i} minWidth={360}><Table withTableBorder striped><Table.Thead><Table.Tr>{headers.map((h, k) => <Table.Th key={k}>{inline(h)}</Table.Th>)}</Table.Tr></Table.Thead><Table.Tbody>{rows.map((r, n) => <Table.Tr key={n}>{headers.map((_, k) => <Table.Td key={k}>{inline(r[k] || '')}</Table.Td>)}</Table.Tr>)}</Table.Tbody></Table></Table.ScrollContainer>); continue
    }
    if (/^\s*([-*]|\d+[.)])\s+/.test(line)) { blocks.push(<Text key={i} size="sm" my={4} pl="sm" style={{ overflowWrap: 'anywhere' }}>{inline(line)}</Text>); continue }
    blocks.push(<Text key={i} size="sm" my="xs" style={{ whiteSpace: 'pre-wrap', overflowWrap: 'anywhere', lineHeight: 1.8 }}>{inline(line)}</Text>)
  }
  return <div>{blocks}</div>
}
