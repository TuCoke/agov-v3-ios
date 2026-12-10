import React from 'react'

type Props = { size?: number; className?: string }

const base = (size = 15): React.SVGProps<SVGSVGElement> => ({
  width: size,
  height: size,
  viewBox: '0 0 24 24',
  fill: 'none',
  stroke: 'currentColor',
  strokeWidth: 1.8,
  strokeLinecap: 'round',
  strokeLinejoin: 'round',
})

export const IconGrid = ({ size }: Props) => (
  <svg {...base(size)}><rect x="3" y="3" width="7" height="7" rx="1.5" /><rect x="14" y="3" width="7" height="7" rx="1.5" /><rect x="3" y="14" width="7" height="7" rx="1.5" /><rect x="14" y="14" width="7" height="7" rx="1.5" /></svg>
)

export const IconCode = ({ size }: Props) => (
  <svg {...base(size)}><polyline points="16 18 22 12 16 6" /><polyline points="8 6 2 12 8 18" /></svg>
)

export const IconFolder = ({ size }: Props) => (
  <svg {...base(size)}><path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z" /></svg>
)

export const IconFile = ({ size }: Props) => (
  <svg {...base(size)}><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z" /><polyline points="14 2 14 8 20 8" /></svg>
)

export const IconTerminal = ({ size }: Props) => (
  <svg {...base(size)}><polyline points="4 17 10 11 4 5" /><line x1="12" y1="19" x2="20" y2="19" /></svg>
)

export const IconZap = ({ size }: Props) => (
  <svg {...base(size)}><polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2" /></svg>
)

export const IconRefresh = ({ size }: Props) => (
  <svg {...base(size)}><polyline points="23 4 23 10 17 10" /><path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10" /></svg>
)

export const IconSync = ({ size }: Props) => (
  <svg {...base(size)}><path d="M17 1l4 4-4 4" /><path d="M3 11V9a4 4 0 0 1 4-4h14" /><path d="M7 23l-4-4 4-4" /><path d="M21 13v2a4 4 0 0 1-4 4H3" /></svg>
)

export const IconPhone = ({ size }: Props) => (
  <svg {...base(size)}><rect x="6" y="2" width="12" height="20" rx="2.5" /><line x1="12" y1="18" x2="12.01" y2="18" /></svg>
)

export const IconHome = ({ size }: Props) => (
  <svg {...base(size)}><path d="M3 10.5L12 3l9 7.5" /><path d="M5 9.5V20h14V9.5" /></svg>
)

export const IconBack = ({ size }: Props) => (
  <svg {...base(size)}><polyline points="15 18 9 12 15 6" /></svg>
)

export const IconLayers = ({ size }: Props) => (
  <svg {...base(size)}><polygon points="12 2 2 7 12 12 22 7 12 2" /><polyline points="2 12 12 17 22 12" /><polyline points="2 17 12 22 22 17" /></svg>
)

export const IconPower = ({ size }: Props) => (
  <svg {...base(size)}><path d="M18.36 6.64a9 9 0 1 1-12.73 0" /><line x1="12" y1="2" x2="12" y2="12" /></svg>
)

export const IconMoon = ({ size }: Props) => (
  <svg {...base(size)}><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z" /></svg>
)

export const IconSun = ({ size }: Props) => (
  <svg {...base(size)}><circle cx="12" cy="12" r="4" /><path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41" /></svg>
)

export const IconStop = ({ size }: Props) => (
  <svg {...base(size)}><rect x="5" y="5" width="14" height="14" rx="2" /></svg>
)

export const IconPlay = ({ size }: Props) => (
  <svg {...base(size)}><polygon points="6 4 20 12 6 20 6 4" /></svg>
)

export const IconRecord = ({ size }: Props) => (
  <svg {...base(size)}><circle cx="12" cy="12" r="6" fill="currentColor" stroke="none" /></svg>
)

export const IconCheck = ({ size }: Props) => (
  <svg {...base(size)}><polyline points="20 6 9 17 4 12" /></svg>
)

export const IconClose = ({ size }: Props) => (
  <svg {...base(size)}><line x1="18" y1="6" x2="6" y2="18" /><line x1="6" y1="6" x2="18" y2="18" /></svg>
)

export const IconEdit = ({ size }: Props) => (
  <svg {...base(size)}><path d="M12 20h9" /><path d="M16.5 3.5a2.12 2.12 0 0 1 3 3L7 19l-4 1 1-4z" /></svg>
)

export const IconTrash = ({ size }: Props) => (
  <svg {...base(size)}><polyline points="3 6 5 6 21 6" /><path d="M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6" /><path d="M10 11v6M14 11v6" /></svg>
)

export const IconWifi = ({ size }: Props) => (
  <svg {...base(size)}><path d="M5 12.55a11 11 0 0 1 14.08 0" /><path d="M8.53 16.11a6 6 0 0 1 6.95 0" /><line x1="12" y1="20" x2="12.01" y2="20" /></svg>
)

export const IconExpand = ({ size }: Props) => (
  <svg {...base(size)}><polyline points="15 3 21 3 21 9" /><polyline points="9 21 3 21 3 15" /><line x1="21" y1="3" x2="14" y2="10" /><line x1="3" y1="21" x2="10" y2="14" /></svg>
)
