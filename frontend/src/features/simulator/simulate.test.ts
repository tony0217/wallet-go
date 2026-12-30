import { expect, it } from 'vitest'
import { apiError, json, stubApi } from '@/test/fakeApi'
import { simulate } from './simulate'

const box = { id: 'box', name: 'caja', balance_cents: 0, created_at: '' }

/** API mínima: atiende las primeras transferencias y rechaza el resto. */
function stubBox(bills: number, failFirstTry = false) {
  const served: string[] = []
  const seen = new Set<string>()
  let requests = 0
  const calls = stubApi((call) => {
    if (call.method === 'POST' && call.path === '/v1/accounts') return json(201, box)
    if (call.path === '/v1/transfers') {
      const key = call.headers.get('Idempotency-Key') ?? ''
      if (failFirstTry && !seen.has(key)) {
        seen.add(key)
        return apiError(503, 'TEMPORARILY_UNAVAILABLE', 'Ocupado')
      }
      if (served.length === bills) return apiError(409, 'INSUFFICIENT_FUNDS', 'Saldo insuficiente')
      const id = `t${requests++}`
      served.push(id)
      return json(201, { id })
    }
    if (call.path.includes('/movements')) {
      // La base atendió en orden inverso al de las respuestas; la API devuelve lo más nuevo primero.
      return json(200, { movements: [...served.map((id) => ({ type: 'transfer_debit', transfer_id: id })), { type: 'initial_deposit', transfer_id: null }], next_cursor: null })
    }
    return json(200, box)
  })
  return calls
}

it('ordena a las personas como las atendió la base, no como llegaron las respuestas', async () => {
  const calls = stubBox(5)

  const result = await simulate(20, 5)

  expect(result).toEqual({ servedOrder: [4, 3, 2, 1, 0], refused: 15, failed: 0, finalBalanceCents: 0 })
  const created = calls.filter((call) => call.path === '/v1/accounts').map((call) => call.headers.get('Idempotency-Key'))
  expect(new Set(created).size).toBe(2)
  const transfers = calls.filter((call) => call.path === '/v1/transfers')
  expect(new Set(transfers.map((call) => call.headers.get('Idempotency-Key'))).size).toBe(20)
})

it('reintenta una vez con la misma clave si el servicio está ocupado', async () => {
  const calls = stubBox(5, true)

  const result = await simulate(20, 5)

  expect(result).toMatchObject({ refused: 15, failed: 0 })
  const keys = calls.filter((call) => call.path === '/v1/transfers').map((call) => call.headers.get('Idempotency-Key'))
  expect(keys).toHaveLength(40)
  expect(new Set(keys).size).toBe(20)
})
