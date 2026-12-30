import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render } from '@testing-library/react'
import type { ReactNode } from 'react'
import { vi } from 'vitest'

export const REQUEST_ID = '7be1c9a4-20d3-4f86-9c1e-5a8d3b7f6e02'

export interface ApiCall {
  method: string
  path: string
  headers: Headers
  body: unknown
}

type Reply = Response | Promise<Response>

export function json(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), { status, headers: { 'X-Request-ID': REQUEST_ID } })
}

export function apiError(status: number, code: string, message: string): Response {
  return json(status, { error: { code, message } })
}

/** Reemplaza fetch y guarda cada llamada para poder revisarla. */
export function stubApi(reply: (call: ApiCall) => Reply): ApiCall[] {
  const calls: ApiCall[] = []
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    const { pathname, search } = new URL(url)
    const call = {
      method: init.method ?? 'GET',
      path: pathname + search,
      headers: new Headers(init.headers),
      body: typeof init.body === 'string' ? (JSON.parse(init.body) as unknown) : undefined,
    }
    calls.push(call)
    return reply(call)
  })
  return calls
}

export function renderWithApi(ui: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(<QueryClientProvider client={client}>{ui}</QueryClientProvider>)
}

export const ana = { id: 'aaaaaaaa-0000-4000-8000-000000000001', name: 'Ana', balance_cents: 100000, created_at: '2026-12-30T10:00:00Z' }
export const luis = { id: 'bbbbbbbb-0000-4000-8000-000000000002', name: 'Luis', balance_cents: 0, created_at: '2026-12-30T10:01:00Z' }
