import { cn } from 'cn'
import { useMovements } from '@/api/queries'
import type { Account, Movement } from '@/api/types'
import { ErrorNotice } from '@/components/ErrorNotice'
import { Loading } from '@/components/Loading'
import { Button } from '@/components/ui/button'
import { accountLabel } from '@/lib/account'
import { formatDate } from '@/lib/date'
import { formatChange, formatMoney } from '@/lib/money'
import { transferPath } from '@/lib/route'

export function AccountDetail({ account, accounts }: { account: Account; accounts: Account[] }) {
  return (
    <section className="rounded-[10px] bg-card px-[clamp(18px,4vw,36px)] py-7">
      <div className="flex flex-wrap items-end justify-between gap-5">
        <div className="min-w-0">
          <h2 className="text-lg font-semibold wrap-anywhere">{accountLabel(account)}</h2>
          <p className="mt-1 text-[clamp(30px,8vw,42px)] leading-tight font-semibold font-stretch-[112%]">
            {formatMoney(account.balance_cents)} <span className="text-base font-normal text-muted-foreground">MXN</span>
          </p>
        </div>
        <Button onClick={() => (window.location.hash = transferPath(account.id))}>Transferir</Button>
      </div>
      <h3 className="mt-8 mb-1.5 font-semibold">Movimientos</h3>
      <Movements accountId={account.id} accounts={accounts} />
    </section>
  )
}

function Movements({ accountId, accounts }: { accountId: string; accounts: Account[] }) {
  const movements = useMovements(accountId)

  if (movements.isPending) return <Loading label="Cargando movimientos…" />
  if (movements.isLoadingError) return <ErrorNotice error={movements.error} onRetry={() => void movements.refetch()} />

  const list = movements.data.pages.flatMap((page) => page.movements)
  if (list.length === 0) return <p className="text-muted-foreground">Esta cuenta todavía no tiene movimientos.</p>

  return (
    <>
      {movements.isError && <ErrorNotice error={movements.error} hint="La lista puede estar incompleta." onRetry={() => void movements.refetch()} />}
      <ul>
        {list.map((movement) => (
          <li key={movement.id} className="flex justify-between gap-4 border-t border-border py-3.5">
            <div className="min-w-0">
              <p className="wrap-anywhere">{describe(movement, accounts)}</p>
              <p className="text-sm text-muted-foreground">{formatDate(movement.created_at)}</p>
            </div>
            <span className={cn('font-semibold whitespace-nowrap', movement.amount_cents > 0 && 'text-success')}>
              {formatChange(movement.amount_cents)}
            </span>
          </li>
        ))}
      </ul>
      {movements.hasNextPage ? (
        <Button variant="outline" disabled={movements.isFetchingNextPage} onClick={() => void movements.fetchNextPage()}>
          {movements.isFetchingNextPage ? 'Cargando…' : 'Ver más'}
        </Button>
      ) : (
        <p className="flex justify-between gap-4 border-t border-foreground pt-3.5">
          <span>Los movimientos suman</span>
          <strong className="whitespace-nowrap">{formatMoney(list.reduce((sum, movement) => sum + movement.amount_cents, 0))}</strong>
        </p>
      )}
    </>
  )
}

function describe(movement: Movement, accounts: Account[]): string {
  if (movement.type === 'initial_deposit') return 'Saldo inicial'
  const counterparty = accounts.find((account) => account.id === movement.counterparty_account_id)
  const other = counterparty ? accountLabel(counterparty) : 'otra cuenta'
  return movement.type === 'transfer_debit' ? `Transferencia a ${other}` : `Transferencia de ${other}`
}
