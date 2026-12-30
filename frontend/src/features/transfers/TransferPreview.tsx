import type { Account } from '@/api/types'
import { accountLabel } from '@/lib/account'
import { formatChange, formatMoney } from '@/lib/money'

export interface Preview {
  source: Account
  destination: Account
  amountCents: number
}

/** Es solo una ayuda visual. Quien decide si alcanza el saldo es la API. */
export function TransferPreview({ preview: { source, destination, amountCents }, isDone }: { preview: Preview; isDone: boolean }) {
  const isEnough = isDone || amountCents <= source.balance_cents
  const moved = isEnough ? amountCents : 0
  return (
    <>
      <h2 className="mb-2 text-lg font-semibold">
        {isDone ? 'Transferencia hecha' : isEnough ? 'Así quedarían los saldos' : 'No alcanza el saldo'}
      </h2>
      <Balance account={source} change={-moved} />
      <Balance account={destination} change={moved} />
    </>
  )
}

function Balance({ account, change }: { account: Account; change: number }) {
  return (
    <div className="border-b border-border py-4.5">
      <div className="flex flex-wrap justify-between gap-x-4 gap-y-1">
        <span className="min-w-0 wrap-anywhere">{accountLabel(account)}</span>
        <strong className={change > 0 ? 'text-success' : change === 0 ? 'text-muted-foreground' : undefined}>
          {change === 0 ? 'Sin cambio' : formatChange(change)}
        </strong>
      </div>
      <div className="flex flex-wrap items-baseline gap-x-3">
        <span className="text-muted-foreground">{change === 0 ? 'Se queda en' : `De ${formatMoney(account.balance_cents)} a`}</span>
        <span className="text-[26px] font-semibold font-stretch-[110%]">{formatMoney(account.balance_cents + change)}</span>
      </div>
    </div>
  )
}
