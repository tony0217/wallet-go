import type { Account, AuditPage, AuditResult, MovementPage, Transfer, TransferData } from './types'

const API_URL = import.meta.env.VITE_API_URL

// Mayor que el límite de la API (10 s), para que normalmente responda ella primero.
const TIMEOUT_MS = 15_000

const SESSION_KEY = 'session_id'

export class ApiError extends Error {
  readonly code: string
  readonly requestId: string | null
  /** No se sabe si la operación se hizo: hay que reintentar con la misma clave. */
  readonly isUncertain: boolean

  constructor(message: string, code: string, requestId: string | null, isUncertain: boolean) {
    super(message)
    this.name = 'ApiError'
    this.code = code
    this.requestId = requestId
    this.isUncertain = isUncertain
  }
}

/** Identifica la pestaña de forma anónima. No es un usuario ni un inicio de sesión. */
function sessionId(): string {
  const saved = sessionStorage.getItem(SESSION_KEY)
  if (saved) return saved
  const created = crypto.randomUUID()
  sessionStorage.setItem(SESSION_KEY, created)
  return created
}

interface ErrorBody {
  error?: { code?: string; message?: string }
}

async function request<T>(path: string, post?: { body: unknown; idempotencyKey: string }): Promise<T> {
  const headers = new Headers({ 'X-Session-ID': sessionId() })
  if (post) {
    headers.set('Content-Type', 'application/json')
    headers.set('Idempotency-Key', post.idempotencyKey)
  }

  let response: Response
  let body: unknown
  try {
    response = await fetch(API_URL + path, {
      method: post ? 'POST' : 'GET',
      headers,
      body: post ? JSON.stringify(post.body) : undefined,
      signal: AbortSignal.timeout(TIMEOUT_MS),
    })
    const text = await response.text()
    body = parseJson(text)
  } catch {
    throw new ApiError('No hay conexión con el servidor', 'NETWORK_ERROR', null, true)
  }

  if (response.ok && body !== undefined) return body as T

  const detail = (body as ErrorBody | undefined)?.error
  throw new ApiError(
    detail?.message ?? 'El servidor respondió con un error',
    detail?.code ?? 'UNKNOWN',
    response.headers.get('X-Request-ID'),
    response.ok || response.status >= 500,
  )
}

function parseJson(text: string): unknown {
  try {
    return JSON.parse(text)
  } catch {
    return undefined
  }
}

export async function listAccounts(): Promise<Account[]> {
  return (await request<{ accounts: Account[] }>('/v1/accounts')).accounts
}

export function getAccount(id: string): Promise<Account> {
  return request(`/v1/accounts/${id}`)
}

export function createAccount(name: string, initialBalanceCents: number, idempotencyKey: string): Promise<Account> {
  return request('/v1/accounts', { body: { name, initial_balance_cents: initialBalanceCents }, idempotencyKey })
}

export function listMovements(accountId: string, options: { cursor?: number | null; limit?: number } = {}): Promise<MovementPage> {
  return request(`/v1/accounts/${accountId}/movements${query(options)}`)
}

export function createTransfer(data: TransferData, idempotencyKey: string): Promise<Transfer> {
  return request('/v1/transfers', { body: data, idempotencyKey })
}

export function listAuditEvents(options: { result?: AuditResult; cursor?: number | null }): Promise<AuditPage> {
  return request(`/v1/audit-events${query(options)}`)
}

function query(options: Record<string, string | number | null | undefined>): string {
  const params = new URLSearchParams()
  for (const [name, value] of Object.entries(options)) {
    if (value != null) params.set(name, String(value))
  }
  return params.size > 0 ? `?${params}` : ''
}
