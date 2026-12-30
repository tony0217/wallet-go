import { useAccounts } from '@/api/queries'
import { ErrorNotice } from '@/components/ErrorNotice'
import { Loading } from '@/components/Loading'
import { TransferForm } from './TransferForm'

export function TransferScreen({ sourceId }: { sourceId?: string }) {
  const accounts = useAccounts()
  // Si solo falla una actualización, el formulario sigue en pantalla: guarda la clave del reintento.
  return (
    <>
      <h1 className="mb-5 text-[26px] leading-tight font-bold">Transferir</h1>
      {accounts.isPending ? (
        <Loading label="Cargando cuentas…" />
      ) : accounts.isLoadingError ? (
        <ErrorNotice error={accounts.error} onRetry={() => void accounts.refetch()} />
      ) : accounts.data.length < 2 ? (
        <p>
          Necesitas dos cuentas para transferir.{' '}
          <a className="font-semibold text-primary underline" href="#/cuentas">
            Crear una cuenta
          </a>
        </p>
      ) : (
        <TransferForm accounts={accounts.data} initialSourceId={sourceId} />
      )}
    </>
  )
}
