import { expect, it, vi } from 'vitest'
import { apiError, json, REQUEST_ID, stubApi } from '@/test/fakeApi'
import { ApiError, createTransfer, listAccounts } from './client'

const transfer = { source_account_id: 'a', destination_account_id: 'b', amount_cents: 100 }

async function failureOf(promise: Promise<unknown>): Promise<ApiError> {
  const error = await promise.then(() => null, (reason: unknown) => reason)
  if (!(error instanceof ApiError)) throw new Error(`se esperaba un ApiError y llegó ${String(error)}`)
  return error
}

it('envía la clave de idempotencia y una sesión anónima que no cambia', async () => {
  const calls = stubApi(() => json(201, {}))

  await createTransfer(transfer, 'key-1')
  await createTransfer(transfer, 'key-2')

  expect(calls.map((call) => call.headers.get('Idempotency-Key'))).toEqual(['key-1', 'key-2'])
  const sessions = calls.map((call) => call.headers.get('X-Session-ID'))
  expect(sessions[0]).toMatch(/^[0-9a-f-]{36}$/)
  expect(sessions[1]).toBe(sessions[0])
})

it('conserva el código, el mensaje y el request_id del error', async () => {
  stubApi(() => apiError(409, 'INSUFFICIENT_FUNDS', 'Saldo insuficiente'))

  const error = await failureOf(createTransfer(transfer, 'key'))

  expect(error).toMatchObject({ code: 'INSUFFICIENT_FUNDS', message: 'Saldo insuficiente', requestId: REQUEST_ID, isUncertain: false })
})

it('no da por fallida una operación cuyo resultado no conoce', async () => {
  stubApi(() => apiError(503, 'TEMPORARILY_UNAVAILABLE', 'Ocupado'))
  expect((await failureOf(createTransfer(transfer, 'key'))).isUncertain).toBe(true)

  vi.stubGlobal('fetch', () => Promise.reject(new TypeError('Failed to fetch')))
  expect(await failureOf(createTransfer(transfer, 'key'))).toMatchObject({ isUncertain: true, requestId: null })
})

it('explica una respuesta que no es JSON', async () => {
  stubApi(() => new Response('<html>Bad gateway</html>', { status: 502 }))

  expect((await failureOf(listAccounts())).message).toBe('El servidor respondió con un error')
})
