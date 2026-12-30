import { type FormEvent, useState } from 'react'
import { useCreateTransfer } from '@/api/queries'
import type { Account } from '@/api/types'
import { ErrorNotice } from '@/components/ErrorNotice'
import { Button } from '@/components/ui/button'
import { Input, Select } from '@/components/ui/input'
import { accountLabel } from '@/lib/account'
import { isUncertain, useIdempotencyKey } from '@/lib/idempotencyKey'
import { formatMoney, parseMoney } from '@/lib/money'
import { type Preview, TransferPreview } from './TransferPreview'

export function TransferForm({ accounts, initialSourceId }: { accounts: Account[]; initialSourceId?: string }) {
  const [sourceId, setSourceId] = useState(initialSourceId)
  const [destinationId, setDestinationId] = useState<string>()
  const [amount, setAmount] = useState('')
  const [sent, setSent] = useState<Preview>()
  const transfer = useCreateTransfer()
  const idempotencyKey = useIdempotencyKey()

  const source = accounts.find((account) => account.id === sourceId) ?? accounts[0]
  const destinations = accounts.filter((account) => account.id !== source?.id)
  const destination = destinations.find((account) => account.id === destinationId) ?? destinations[0]
  const amountCents = parseMoney(amount)
  const isValid = amountCents !== null && amountCents > 0
  const canRetry = isUncertain(transfer.error)

  if (!source || !destination) return null
  const preview: Preview = { source, destination, amountCents: amountCents ?? 0 }

  function edit(change: () => void) {
    idempotencyKey.discard()
    transfer.reset()
    change()
  }

  function submit(event: FormEvent) {
    event.preventDefault()
    if (!isValid || transfer.isPending) return
    setSent(preview)
    transfer.mutate(
      {
        data: { source_account_id: preview.source.id, destination_account_id: preview.destination.id, amount_cents: amountCents },
        idempotencyKey: idempotencyKey.get(),
      },
      { onSettled: (_transfer, error) => idempotencyKey.settle(error) },
    )
  }

  const action = transfer.isPending ? 'Transfiriendo' : canRetry ? 'Reintentar' : 'Transferir'

  return (
    <div className="grid items-start gap-8 md:grid-cols-[minmax(0,1fr)_minmax(0,2fr)]">
      <form onSubmit={submit}>
        <fieldset disabled={transfer.isPending} className="flex min-w-0 flex-col gap-4.5">
          <label className="flex flex-col gap-1.5 font-semibold">
            Desde
            <Select value={source.id} onChange={(event) => edit(() => setSourceId(event.target.value))}>
              <Options accounts={accounts} />
            </Select>
          </label>
          <label className="flex flex-col gap-1.5 font-semibold">
            Hacia
            <Select value={destination.id} onChange={(event) => edit(() => setDestinationId(event.target.value))}>
              <Options accounts={destinations} />
            </Select>
          </label>
          <label className="flex flex-col gap-1.5 font-semibold">
            Monto en pesos
            <Input
              value={amount}
              onChange={(event) => edit(() => setAmount(event.target.value))}
              inputMode="decimal"
              placeholder="0.00"
              aria-invalid={amount !== '' && !isValid}
              className="min-h-14 text-2xl font-semibold"
            />
          </label>
          {amount !== '' && !isValid && <p className="-mt-2 text-destructive">Escribe un monto mayor que cero, por ejemplo 150.00</p>}
          <Button type="submit" disabled={!isValid || transfer.isPending}>
            {isValid ? `${action} ${formatMoney(amountCents)}` : action}
          </Button>
        </fieldset>
      </form>

      <section aria-live="polite" className="rounded-[10px] bg-card px-[clamp(18px,4vw,36px)] py-7">
        <TransferPreview preview={transfer.isSuccess && sent ? sent : preview} isDone={transfer.isSuccess} />
        {transfer.isSuccess && (
          <p className="mt-5 rounded-md bg-success-soft px-4 py-4 text-sm wrap-anywhere text-success">Comprobante: {transfer.data.id}</p>
        )}
        {transfer.isError && (
          <div className="mt-5">
            <ErrorNotice
              error={transfer.error}
              isRejection={!canRetry}
              hint={canRetry ? 'No sabemos si se completó. Reintenta con tranquilidad: no se cobrará dos veces.' : 'No se movió dinero.'}
            />
          </div>
        )}
      </section>
    </div>
  )
}

function Options({ accounts }: { accounts: Account[] }) {
  return accounts.map((account) => (
    <option key={account.id} value={account.id}>
      {accountLabel(account)}
    </option>
  ))
}
