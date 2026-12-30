import { cn } from 'cn'
import { useState } from 'react'
import { useAccounts, useAuditEvents } from '@/api/queries'
import type { Account, AuditEvent, AuditResult } from '@/api/types'
import { ErrorNotice } from '@/components/ErrorNotice'
import { Loading } from '@/components/Loading'
import { Button } from '@/components/ui/button'
import { accountLabel } from '@/lib/account'
import { formatDate } from '@/lib/date'
import { formatMoney } from '@/lib/money'

const FILTERS: { label: string; result?: AuditResult }[] = [
  { label: 'Todos' },
  { label: 'Hechas', result: 'success' },
  { label: 'Rechazadas', result: 'rejected' },
  { label: 'Errores', result: 'error' },
]

const RESULTS: Record<AuditResult, { label: string; className: string }> = {
  success: { label: 'Hecha', className: 'bg-success-soft text-success' },
  rejected: { label: 'Rechazada', className: 'bg-warning-soft text-warning' },
  error: { label: 'Error', className: 'bg-destructive text-white' },
}

const REASONS: Record<string, string> = {
  INSUFFICIENT_FUNDS: 'Saldo insuficiente',
  ACCOUNT_NOT_FOUND: 'La cuenta no existe',
  INVALID_DATA: 'Datos inválidos',
  IDEMPOTENCY_KEY_REUSED: 'La clave ya se usó con otros datos',
  REQUEST_CANCELED: 'Se cortó la conexión antes de terminar',
  TEMPORARILY_UNAVAILABLE: 'El servicio estaba ocupado',
}

export function ActivityScreen() {
  const [filter, setFilter] = useState<AuditResult>()
  return (
    <>
      <div className="mb-5 flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-[26px] leading-tight font-bold">Actividad</h1>
        <div role="group" aria-label="Filtrar por resultado" className="flex flex-wrap gap-2">
          {FILTERS.map(({ label, result }) => (
            <Button key={label} variant="choice" aria-pressed={filter === result} onClick={() => setFilter(result)}>
              {label}
            </Button>
          ))}
        </div>
      </div>
      <Timeline result={filter} />
    </>
  )
}

function Timeline({ result }: { result?: AuditResult }) {
  const accounts = useAccounts()
  const events = useAuditEvents(result)

  if (events.isLoadingError) return <ErrorNotice error={events.error} onRetry={() => void events.refetch()} />
  if (events.isPending || accounts.isPending) return <Loading label="Cargando actividad…" />

  const list = events.data.pages.flatMap((page) => page.audit_events)
  if (list.length === 0) return <p>No hay actividad de este tipo.</p>

  return (
    <>
      {events.isError && <ErrorNotice error={events.error} hint="La lista puede estar incompleta." onRetry={() => void events.refetch()} />}
      <ol className="mb-5 rounded-[10px] bg-card px-[clamp(18px,4vw,36px)] py-2">
        {list.map((event) => (
          <li key={event.id} className="flex flex-wrap gap-x-6 gap-y-1 border-t border-border py-4.5 first:border-0">
            <time dateTime={event.created_at} className="w-28 text-muted-foreground">
              {formatDate(event.created_at)}
            </time>
            <div className="min-w-0 flex-[1_1_260px]">
              <p className="wrap-anywhere">{describe(event, accounts.data ?? [])}</p>
              <p className="text-sm wrap-anywhere text-muted-foreground">
                {explain(event)}Petición {event.request_id}
              </p>
            </div>
            <div className="w-26">
              <span className={cn('inline-block rounded px-2.5 py-0.5 text-sm font-semibold', RESULTS[event.result].className)}>
                {RESULTS[event.result].label}
              </span>
            </div>
          </li>
        ))}
      </ol>
      {events.hasNextPage && (
        <Button variant="outline" disabled={events.isFetchingNextPage} onClick={() => void events.fetchNextPage()}>
          {events.isFetchingNextPage ? 'Cargando…' : 'Ver más'}
        </Button>
      )}
    </>
  )
}

function describe({ action, resource_id, result, metadata }: AuditEvent, accounts: Account[]): string {
  const nameOf = (id?: string | null) => {
    const account = accounts.find((candidate) => candidate.id === id)
    return account ? accountLabel(account) : 'una cuenta desconocida'
  }
  const amountOf = (cents?: number) => (cents === undefined ? 'un monto desconocido' : formatMoney(cents))

  if (action === 'transfer.create') {
    return `Transferencia de ${nameOf(metadata.source_account_id)} a ${nameOf(metadata.destination_account_id)} por ${amountOf(metadata.amount_cents)}`
  }
  if (result !== 'success') return 'Intento de crear una cuenta'
  return `Cuenta de ${nameOf(resource_id)} creada con ${amountOf(metadata.initial_balance_cents)}`
}

function explain({ error_code, metadata }: AuditEvent): string {
  const reason = error_code ? `${REASONS[error_code] ?? 'Error inesperado'}. ` : ''
  return metadata.idempotent_replay ? `${reason}Petición repetida: no cambió nada. ` : reason
}
