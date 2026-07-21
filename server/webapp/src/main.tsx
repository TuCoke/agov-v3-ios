import React from 'react'
import ReactDOM from 'react-dom/client'
import { MantineProvider, createTheme } from '@mantine/core'
import '@mantine/core/styles.css'
import { App } from './App'
import './styles.css' // 自定义样式在 Mantine 之后引入,需要时可覆盖

// 暗色主题,主色蓝(与现有控制台一致)。
const theme = createTheme({ primaryColor: 'blue' })

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <MantineProvider defaultColorScheme="dark" theme={theme}>
      <App />
    </MantineProvider>
  </React.StrictMode>,
)
