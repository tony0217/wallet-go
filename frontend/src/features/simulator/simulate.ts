import { ApiError, createAccount, createTransfer, getAccount, listMovements } from '@/api/client'

export const BILL_CENTS = 10_000

// Es lo que pide la API en Retry-After cuando está ocupada.
const RETRY_AFTER_MS = 1_000

export interface SimulationResult {
  /** Posición de cada persona que recibió dinero, en el orden en que la atendió la base. */
  servedOrder: number[]
  refused: number
  failed: number
  finalBalanceCents: number
}

type Outcome = { transferId: string } | 'refused' | 'failed'

/** Crea dos cuentas de prueba y lanza una transferencia real por persona, sin esperar entre ellas. */
export async function simulate(people: number, bills: number): Promise<SimulationResult> {
  const label = `Simulador ${new Date().toLocaleTimeString('es-MX', { hour12: false })}`
  const [box, destination] = await Promise.all([
    createAccount(`${label}: caja`, bills * BILL_CENTS, crypto.randomUUID()),
    createAccount(`${label}: personas`, 0, crypto.randomUUID()),
  ])

  const outcomes = await Promise.all(Array.from({ length: people }, () => askForBill(box.id, destination.id)))
  const [account, { movements }] = await Promise.all([getAccount(box.id), listMovements(box.id, { limit: 100 })])

  const personByTransfer = new Map(outcomes.flatMap((outcome, person) => (typeof outcome === 'object' ? [[outcome.transferId, person] as const] : [])))
  return {
    // La API entrega primero lo más nuevo.
    servedOrder: movements.toReversed().flatMap(({ transfer_id }) => personByTransfer.get(transfer_id ?? '') ?? []),
    refused: outcomes.filter((outcome) => outcome === 'refused').length,
    failed: outcomes.filter((outcome) => outcome === 'failed').length,
    finalBalanceCents: account.balance_cents,
  }
}

async function askForBill(sourceId: string, destinationId: string): Promise<Outcome> {
  const idempotencyKey = crypto.randomUUID()
  const send = () =>
    createTransfer({ source_account_id: sourceId, destination_account_id: destinationId, amount_cents: BILL_CENTS }, idempotencyKey)
  try {
    const transfer = await send().catch(async (error: unknown) => {
      if (!(error instanceof ApiError && error.isUncertain)) throw error
      await new Promise((resolve) => setTimeout(resolve, RETRY_AFTER_MS))
      return send()
    })
    return { transferId: transfer.id }
  } catch (error) {
    return error instanceof ApiError && error.code === 'INSUFFICIENT_FUNDS' ? 'refused' : 'failed'
  }
}
