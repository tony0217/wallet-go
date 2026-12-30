import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it } from 'vitest'
import { ana, apiError, json, luis, renderWithApi, REQUEST_ID, stubApi } from '@/test/fakeApi'
import { AccountsScreen } from './AccountsScreen'

const movement = (id: number, fields: object) => ({ id, transfer_id: null, counterparty_account_id: null, created_at: '2026-12-30T10:00:00Z', ...fields })

it('invita a crear la primera cuenta y la guarda en centavos', async () => {
  const accounts: object[] = []
  const calls = stubApi((call) => {
    if (call.path.includes('/movements')) return json(200, { movements: [], next_cursor: null })
    if (call.method === 'GET') return json(200, { accounts })
    accounts.push(ana)
    return json(201, ana)
  })
  renderWithApi(<AccountsScreen />)

  expect(await screen.findByText(/Todavía no hay cuentas/)).toBeInTheDocument()
  await userEvent.type(screen.getByLabelText('Nombre'), 'Ana')
  await userEvent.clear(screen.getByLabelText('Saldo inicial en pesos'))
  await userEvent.type(screen.getByLabelText('Saldo inicial en pesos'), '1,000')
  await userEvent.click(screen.getByRole('button', { name: 'Guardar cuenta' }))

  expect(await screen.findByRole('heading', { name: 'Ana ···0001' })).toBeInTheDocument()
  expect(calls.find((call) => call.method === 'POST')?.body).toEqual({ name: 'Ana', initial_balance_cents: 100000 })
})

it('explica cada movimiento y trae la página siguiente', async () => {
  const calls = stubApi((call) => {
    if (call.path === '/v1/accounts') return json(200, { accounts: [ana, luis] })
    if (call.path.includes('cursor=2')) return json(200, { movements: [movement(1, { type: 'initial_deposit', amount_cents: 130000 })], next_cursor: null })
    return json(200, { movements: [movement(2, { type: 'transfer_debit', amount_cents: -30000, transfer_id: 't', counterparty_account_id: luis.id })], next_cursor: 2 })
  })
  renderWithApi(<AccountsScreen />)

  expect(await screen.findByText('Transferencia a Luis ···0002')).toBeInTheDocument()
  expect(screen.getByText('-$300.00')).toBeInTheDocument()
  await userEvent.click(screen.getByRole('button', { name: 'Ver más' }))

  expect(await screen.findByText('Saldo inicial')).toBeInTheDocument()
  expect(screen.getByText('Transferencia a Luis ···0002')).toBeInTheDocument()
  expect(screen.queryByRole('button', { name: 'Ver más' })).not.toBeInTheDocument()
  expect(calls.filter((call) => call.path.includes('/movements'))).toHaveLength(2)
})

it('muestra el request_id y permite reintentar si no carga', async () => {
  let isBroken = true
  stubApi((call) => {
    if (isBroken) return apiError(500, 'INTERNAL_ERROR', 'Ocurrió un error inesperado')
    return call.path === '/v1/accounts' ? json(200, { accounts: [ana] }) : json(200, { movements: [], next_cursor: null })
  })
  renderWithApi(<AccountsScreen />)

  expect(await screen.findByRole('alert')).toHaveTextContent(REQUEST_ID)
  isBroken = false
  await userEvent.click(screen.getByRole('button', { name: 'Reintentar' }))

  expect(await screen.findByRole('heading', { name: 'Ana ···0001' })).toBeInTheDocument()
})

it('reintenta crear la cuenta con la misma clave si no conoce el resultado', async () => {
  let attempts = 0
  const calls = stubApi((call) => {
    if (call.path.includes('/movements')) return json(200, { movements: [], next_cursor: null })
    if (call.method === 'GET') return json(200, { accounts: attempts > 1 ? [ana] : [] })
    return ++attempts === 1 ? Promise.reject(new TypeError('Failed to fetch')) : json(201, ana)
  })
  renderWithApi(<AccountsScreen />)
  await userEvent.type(await screen.findByLabelText('Nombre'), 'Ana')

  await userEvent.click(screen.getByRole('button', { name: 'Guardar cuenta' }))
  await userEvent.click(await screen.findByRole('button', { name: 'Reintentar' }))
  await screen.findByRole('heading', { name: 'Ana ···0001' })

  const keys = calls.filter((call) => call.method === 'POST').map((call) => call.headers.get('Idempotency-Key'))
  expect(keys).toHaveLength(2)
  expect(keys[0]).toMatch(/^[0-9a-f-]{36}$/)
  expect(keys[1]).toBe(keys[0])
})

it('distingue dos cuentas con el mismo nombre', async () => {
  const otherAna = { ...ana, id: 'cccccccc-0000-4000-8000-00000000abcd' }
  stubApi((call) => (call.path === '/v1/accounts' ? json(200, { accounts: [ana, otherAna] }) : json(200, { movements: [], next_cursor: null })))
  renderWithApi(<AccountsScreen />)

  expect(await screen.findByRole('button', { name: /Ana ···0001/ })).toBeInTheDocument()
  expect(screen.getByRole('button', { name: /Ana ···abcd/ })).toBeInTheDocument()
})
