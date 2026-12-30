import { type FormEvent, useState } from 'react'
import { useCreateAccount } from '@/api/queries'
import type { Account } from '@/api/types'
import { ErrorNotice } from '@/components/ErrorNotice'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { isUncertain, useIdempotencyKey } from '@/lib/idempotencyKey'
import { parseMoney } from '@/lib/money'

const MAX_NAME_LENGTH = 100

export function CreateAccountForm({ onCreated }: { onCreated: (account: Account) => void }) {
  const [name, setName] = useState('')
  const [balance, setBalance] = useState('0.00')
  const creation = useCreateAccount()
  const idempotencyKey = useIdempotencyKey()
  const balanceCents = parseMoney(balance)
  const canRetry = isUncertain(creation.error)

  function edit(change: () => void) {
    idempotencyKey.discard()
    creation.reset()
    change()
  }

  function submit(event: FormEvent) {
    event.preventDefault()
    if (balanceCents === null || creation.isPending) return
    creation.mutate(
      { name: name.trim(), balanceCents, idempotencyKey: idempotencyKey.get() },
      { onSuccess: onCreated, onSettled: (_account, error) => idempotencyKey.settle(error) },
    )
  }

  return (
    <form onSubmit={submit} className="px-3.5 py-4">
      <fieldset disabled={creation.isPending} className="flex min-w-0 flex-col gap-3.5">
        <label className="flex flex-col gap-1.5 font-semibold">
          Nombre
          <Input value={name} onChange={(event) => edit(() => setName(event.target.value))} maxLength={MAX_NAME_LENGTH} required />
        </label>
        <label className="flex flex-col gap-1.5 font-semibold">
          Saldo inicial en pesos
          <Input value={balance} onChange={(event) => edit(() => setBalance(event.target.value))} inputMode="decimal" aria-invalid={balanceCents === null} />
        </label>
        {balanceCents === null && <p className="text-destructive">Escribe un monto, por ejemplo 150.00</p>}
        {creation.isError && <ErrorNotice error={creation.error} hint={canRetry ? 'No sabemos si se creó. Reintenta con tranquilidad: no se creará dos veces.' : undefined} />}
        <Button type="submit" disabled={creation.isPending || balanceCents === null || name.trim() === ''}>
          {creation.isPending ? 'Guardando…' : canRetry ? 'Reintentar' : 'Guardar cuenta'}
        </Button>
      </fieldset>
    </form>
  )
}
