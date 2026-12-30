import '@fontsource-variable/archivo/wdth.css'
import './index.css'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { App } from './App'

const root = document.getElementById('root')
if (!root) throw new Error('falta el elemento #root')

// Solo se reintentan solas las lecturas. Las transferencias las reintenta la persona.
const client = new QueryClient({ defaultOptions: { queries: { retry: 1 } } })

createRoot(root).render(
  <StrictMode>
    <QueryClientProvider client={client}>
      <App />
    </QueryClientProvider>
  </StrictMode>,
)
