// 平台注册表 —— 加平台只改这里。
//
// 素材本身是【平台无关】的(文案 + 图 + 标签),一条素材可以同时发小红书和抖音。
// 平台差异(图片比例、文案长度、必填字段)属于「流程」那一层,不影响素材怎么存。
// 所以这里的 key 只用于:侧边栏归类、素材上标记「适用于哪些平台」、派发时选流程。

export interface Platform {
  key: string
  label: string
  icon: string
  pkg: string // 安卓包名,派发时用来拉起 App
}

export const PLATFORMS: Platform[] = [
  { key: 'xhs', label: '小红书', icon: '📕', pkg: 'com.xingin.xhs' },
  { key: 'douyin', label: '抖音', icon: '🎵', pkg: 'com.ss.android.ugc.aweme' },
  { key: 'xianyu', label: '闲鱼', icon: '🐟', pkg: 'com.taobao.idlefish' },
  { key: 'kuaishou', label: '快手', icon: '⚡', pkg: 'com.smile.gifmaker' },
]

export const platformOf = (key: string) => PLATFORMS.find((p) => p.key === key)
export const labelOf = (key: string) => platformOf(key)?.label ?? key
