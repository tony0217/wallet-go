import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it } from 'vitest'
import { ana, apiError, type ApiCall, json, luis, renderWithApi, REQUEST_ID, stubApi } from '@/test/fakeApi'
import { TransferScreen } from './TransferScreen'

const done = (call: ApiCall) => json(201, { id: 'tttttttt', created_at: '2026-12-30T10:02:00Z', ...(call.body as object) })

function stubTransfers(...replies: ((call: ApiCall) => Response | Promise<Response>)[]) {
  const calls = stubApi((call) => {
    if (call.path === '/v1/accounts') return json(200, { accounts: [ana, luis] })
    const reply = replies.shift()
    if (!reply) throw new Error('transferencia inesperada')
    return reply(call)
  })
  return () => calls.filter((call) => call.path === '/v1/transfers')
}

async function writeAmount(amount: string) {
  const input = await screen.findByLabelText('Monto en pesos')
  await userEvent.clear(input)
  await userEvent.type(input, amount)
}

const button = (name: RegExp) => screen.getByRole('button', { name })
const keys = (calls: ApiCall[]) => calls.map((call) => call.headers.get('Idempotency-Key'))

it('muestra cómo quedarían los saldos y envía centavos', async () => {
  const transfers = stubTransfers(done)
  renderWithApi(<TransferScreen />)
  await writeAmount('150.50')

  expect(screen.getByText('$849.50')).toBeInTheDocument()
  await userEvent.click(button(/Transferir \$150\.50/))

  expect(await screen.findByText('Transferencia hecha')).toBeInTheDocument()
  expect(transfers()[0]?.body).toEqual({ source_account_id: ana.id, destination_account_id: luis.id, amount_cents: 15050 })
})

it('reintenta con la misma clave cuando no conoce el resultado', async () => {
  const transfers = stubTransfers(
    () => Promise.reject(new TypeError('Failed to fetch')),
    () => apiError(503, 'TEMPORARILY_UNAVAILABLE', 'El servicio está ocupado'),
    done,
  )
  renderWithApi(<TransferScreen />)
  await writeAmount('100')

  await userEvent.click(button(/Transferir/))
  await userEvent.click(await screen.findByRole('button', { name: /Reintentar/ }))
  expect(await screen.findByText(new RegExp(REQUEST_ID))).toBeInTheDocument()
  await userEvent.click(button(/Reintentar/))
  await screen.findByText('Transferencia hecha')

  const [first, ...others] = keys(transfers())
  expect(first).toMatch(/^[0-9a-f-]{36}$/)
  expect(others).toEqual([first, first])
})

it('usa una clave nueva para cada operación terminada', async () => {
  const transfers = stubTransfers(() => apiError(409, 'INSUFFICIENT_FUNDS', 'Saldo insuficiente'), done, done)
  renderWithApi(<TransferScreen />)
  await writeAmount('100')

  await userEvent.click(button(/Transferir/))
  expect(await screen.findByText('Saldo insuficiente')).toBeInTheDocument()
  await userEvent.click(button(/Transferir/))
  await screen.findByText('Transferencia hecha')
  await userEvent.click(button(/Transferir/))
  await waitFor(() => expect(transfers()).toHaveLength(3))

  expect(new Set(keys(transfers())).size).toBe(3)
})

it('usa otra clave si cambian los datos después de un fallo', async () => {
  const transfers = stubTransfers(() => apiError(500, 'INTERNAL_ERROR', 'Ocurrió un error inesperado'), done)
  renderWithApi(<TransferScreen />)
  await writeAmount('100')
  await userEvent.click(button(/Transferir/))
  await screen.findByRole('button', { name: /Reintentar/ })

  await writeAmount('200')
  await userEvent.click(button(/Transferir/))
  await screen.findByText('Transferencia hecha')

  expect(new Set(keys(transfers())).size).toBe(2)
})

it('bloquea el botón mientras envía', async () => {
  let finish: (response: Response) => void = () => {}
  const transfers = stubTransfers(() => new Promise((resolve) => (finish = resolve)))
  renderWithApi(<TransferScreen />)
  await writeAmount('100')

  await userEvent.dblClick(button(/Transferir/))

  expect(button(/Transfiriendo/)).toBeDisabled()
  expect(transfers()).toHaveLength(1)
  finish(json(201, { id: 'tttttttt' }))
  await screen.findByText('Transferencia hecha')
})

it('no envía un monto inválido', async () => {
  stubTransfers()
  renderWithApi(<TransferScreen />)
  await writeAmount('0')

  expect(button(/Transferir/)).toBeDisabled()
  expect(screen.getByText(/mayor que cero/)).toBeInTheDocument()
})

it('conserva el formulario y la clave si la API se cae por completo', async () => {
  let isDown = false
  const calls = stubApi((call) => {
    if (isDown) return Promise.reject(new TypeError('Failed to fetch'))
    return call.path === '/v1/accounts' ? json(200, { accounts: [ana, luis] }) : done(call)
  })
  renderWithApi(<TransferScreen />)
  await writeAmount('100')

  isDown = true
  await userEvent.click(button(/Transferir/))
  await screen.findByRole('alert')
  // Espera a que también falle la actualización de los saldos.
  await waitFor(() => expect(calls.filter((call) => call.path === '/v1/accounts')).toHaveLength(2))
  isDown = false
  await userEvent.click(button(/Reintentar \$100\.00/))
  await screen.findByText('Transferencia hecha')

  const sent = keys(calls.filter((call) => call.path === '/v1/transfers'))
  expect(sent).toHaveLength(2)
  expect(sent[1]).toBe(sent[0])
})

it('muestra el resultado sin esperar a que se refresquen los saldos', async () => {
  let loads = 0
  stubApi((call) => {
    if (call.path !== '/v1/accounts') return done(call)
    return loads++ === 0 ? json(200, { accounts: [ana, luis] }) : new Promise<Response>(() => {})
  })
  renderWithApi(<TransferScreen />)
  await writeAmount('100')

  await userEvent.click(button(/Transferir/))

  expect(await screen.findByText('Transferencia hecha')).toBeInTheDocument()
})
