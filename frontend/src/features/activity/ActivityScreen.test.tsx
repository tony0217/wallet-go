import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it } from 'vitest'
import { ana, json, luis, renderWithApi, stubApi } from '@/test/fakeApi'
import { ActivityScreen } from './ActivityScreen'

const event = (id: number, fields: object) => ({
  id, created_at: '2026-12-30T10:00:00Z', request_id: `request-${id}`, session_id: null, action: 'transfer.create',
  resource_type: 'transfer', resource_id: null, result: 'success', error_code: null, duration_ms: 3,
  metadata: { source_account_id: ana.id, destination_account_id: luis.id, amount_cents: 30000, attempts: 1 }, ...fields,
})

it('cuenta lo que pasó y filtra los errores en el servidor', async () => {
  const failure = event(4, { result: 'error', error_code: 'TEMPORARILY_UNAVAILABLE' })
  const calls = stubApi((call) => {
    if (call.path === '/v1/accounts') return json(200, { accounts: [ana, luis] })
    if (call.path.includes('result=error')) return json(200, { audit_events: [failure], next_cursor: null })
    return json(200, {
      audit_events: [
        failure,
        event(3, { result: 'rejected', error_code: 'INSUFFICIENT_FUNDS' }),
        event(2, { metadata: { ...event(0, {}).metadata, idempotent_replay: true } }),
        event(1, { action: 'account.create', resource_type: 'account', resource_id: ana.id, metadata: { initial_balance_cents: 100000 } }),
      ],
      next_cursor: null,
    })
  })
  renderWithApi(<ActivityScreen />)

  expect(await screen.findByText('Cuenta de Ana ···0001 creada con $1,000.00')).toBeInTheDocument()
  expect(screen.getAllByText(/Transferencia de Ana ···0001 a Luis ···0002 por \$300\.00/)).toHaveLength(3)
  expect(screen.getByText(/no cambió nada/)).toBeInTheDocument()
  expect(screen.getByText(/Saldo insuficiente/)).toBeInTheDocument()

  await userEvent.click(screen.getByRole('button', { name: 'Errores' }))

  await waitFor(() => expect(screen.getAllByRole('listitem')).toHaveLength(1))
  expect(screen.getByText(/request-4/)).toBeInTheDocument()
  expect(calls.some((call) => call.path.includes('result=error'))).toBe(true)
})
