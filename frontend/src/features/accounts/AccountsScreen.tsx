import { useState } from 'react'
import { useAccounts } from '@/api/queries'
import { ErrorNotice } from '@/components/ErrorNotice'
import { Loading } from '@/components/Loading'
import { Button } from '@/components/ui/button'
import { accountLabel } from '@/lib/account'
import { formatMoney } from '@/lib/money'
import { AccountDetail } from './AccountDetail'
import { CreateAccountForm } from './CreateAccountForm'

export function AccountsScreen() {
  const accounts = useAccounts()
  const [selectedId, setSelectedId] = useState<string>()
  const [isCreating, setIsCreating] = useState(false)

  if (accounts.isPending) return <Loading label="Cargando cuentas…" />
  if (accounts.isLoadingError) return <ErrorNotice error={accounts.error} onRetry={() => void accounts.refetch()} />

  const list = accounts.data
  const isEmpty = list.length === 0
  const selected = list.find((account) => account.id === selectedId) ?? list[0]
  const total = list.reduce((sum, account) => sum + account.balance_cents, 0)

  return (
    <div className="grid gap-8 md:grid-cols-[minmax(0,1fr)_minmax(0,2fr)]">
      {accounts.isRefetchError && (
        <div className="md:col-span-2">
          <ErrorNotice error={accounts.error} hint="Estos saldos pueden no estar al día." onRetry={() => void accounts.refetch()} />
        </div>
      )}
      <section>
        <div className="mb-3 flex items-center justify-between gap-4">
          <h1 className="text-[26px] leading-tight font-bold">Cuentas</h1>
          {!isEmpty && (
            <Button variant="outline" aria-expanded={isCreating} onClick={() => setIsCreating(!isCreating)}>
              {isCreating ? 'Cancelar' : 'Crear cuenta'}
            </Button>
          )}
        </div>
        {isEmpty && <p>Todavía no hay cuentas. Crea la primera para empezar a transferir.</p>}
        {(isEmpty || isCreating) && (
          <CreateAccountForm
            onCreated={(account) => {
              setSelectedId(account.id)
              setIsCreating(false)
            }}
          />
        )}
        {!isEmpty && (
          <>
            <ul className="max-h-80 md:max-h-[60vh] overflow-y-auto border-y border-border">
              {list.map((account) => (
                <li key={account.id} className="border-b border-border last:border-0">
                  <button
                    type="button"
                    aria-pressed={account.id === selected?.id}
                    onClick={() => setSelectedId(account.id)}
                    className="flex min-h-16 w-full items-center justify-between gap-4 px-3.5 py-2.5 text-left -outline-offset-2 aria-pressed:bg-accent aria-pressed:font-semibold"
                  >
                    <span className="min-w-0 wrap-anywhere">{accountLabel(account)}</span>
                    <span className="font-semibold whitespace-nowrap">{formatMoney(account.balance_cents)}</span>
                  </button>
                </li>
              ))}
            </ul>
            <p className="mt-3.5 flex justify-between px-3.5 text-muted-foreground">
              <span>Total</span>
              <span>{formatMoney(total)}</span>
            </p>
          </>
        )}
      </section>
      {selected && <AccountDetail account={selected} accounts={list} />}
    </div>
  )
}
