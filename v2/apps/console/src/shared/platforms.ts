// 平台注册表 —— 加平台只改这里。
//
// 素材的【内容】是平台无关的(文案 + 图 + 标签),一条素材可以同时发小红书和抖音。
// 但两件事确实随平台变,所以也放在这张表里:
//
//   types  —— 这个平台能发什么(= 流程的「意图」)。小红书有图文/文字/视频,
//             闲鱼只有「闲置」。派发时 平台 + 类型 一起查流程库,
//             不再在前端写死一张 类型→流程名 的表(那张表让闲鱼素材去开了小红书)。
//   fields —— 内容之外还得填的字段。小红书没有;闲鱼要价格、成色这些【商品属性】。
//             它们存进 Material.extras,派发时摊平成变量槽,流程里写 "变量":"价格" 取用。
//
// 【字段名为什么用「价格」而不是「xianyu_price」】商品属性不是闲鱼独有的 ——
// 抖音小店、拼多多、转转都要价格和成色。用平台无关的语义名,同一条素材换个
// 电商平台就能直接复用,加平台不用动数据结构。

export interface PlatformField {
  key: string // 存进 extras 的键,同时也是流程里的变量名
  label: string
  placeholder?: string
  hint?: string
  /** 数字类字段(价格/库存)。目前只用于输入校验提示,不改变存储 —— extras 一律存字符串 */
  numeric?: boolean
}

export interface Platform {
  key: string
  label: string
  icon: string
  pkg: string // 安卓包名,派发时用来拉起 App
  types: string[] // 能发什么(流程的意图)
  fields?: PlatformField[] // 平台特有的素材字段(进 extras)
}

export const PLATFORMS: Platform[] = [
  { key: 'xhs', label: '小红书', icon: '📕', pkg: 'com.xingin.xhs', types: ['图文', '文字', '视频'] },
  { key: 'douyin', label: '抖音', icon: '🎵', pkg: 'com.ss.android.ugc.aweme', types: ['视频'] },
  {
    key: 'xianyu',
    label: '闲鱼',
    icon: '🐟',
    pkg: 'com.taobao.idlefish',
    types: ['闲置'],
    fields: [
      {
        key: '价格',
        label: '价格',
        placeholder: '例如 99',
        numeric: true,
        hint: '闲鱼的价格是 App 自带的九宫格键盘,发布时按位点进去 —— 只填数字,别带 ¥ 和单位',
      },
      { key: '成色', label: '成色', placeholder: '例如 9成新' },
    ],
  },
  { key: 'kuaishou', label: '快手', icon: '⚡', pkg: 'com.smile.gifmaker', types: ['视频'] },
]

export const platformOf = (key: string) => PLATFORMS.find((p) => p.key === key)
export const labelOf = (key: string) => platformOf(key)?.label ?? key

/// typesOf 这些平台合起来能发什么。
///
/// 一条素材可以同时标多个平台,取【交集】而不是并集:选了"图文"却发到只支持
/// 「闲置」的闲鱼,派发时会报"流程库里没有这条流程" —— 与其让人先选完再失败,
/// 不如一开始就只给能用的选项。交集为空(比如同时标了小红书和闲鱼)时退回并集,
/// 让人自己挑,总比一个选项都没有强。
export function typesOf(platformKeys: string[]): string[] {
  const lists = platformKeys.map((k) => platformOf(k)?.types ?? []).filter((l) => l.length)
  if (!lists.length) return []
  const inter = lists.reduce((a, b) => a.filter((t) => b.includes(t)))
  if (inter.length) return inter
  return [...new Set(lists.flat())]
}

/// fieldsOf 这些平台合起来要填哪些额外字段(按 key 去重)。
/// 取并集:标了闲鱼就得填价格,哪怕它同时也标了小红书。
export function fieldsOf(platformKeys: string[]): PlatformField[] {
  const out: PlatformField[] = []
  const seen = new Set<string>()
  for (const k of platformKeys) {
    for (const f of platformOf(k)?.fields ?? []) {
      if (!seen.has(f.key)) {
        seen.add(f.key)
        out.push(f)
      }
    }
  }
  return out
}
