import { cn } from 'cn'
import { ApiError } from '@/api/client'
import { Button } from './ui/button'

interface Props {
  error: Error
  /** Un rechazo del negocio, como saldo insuficiente, no es una falla del sistema. */
  isRejection?: boolean
  hint?: string
  onRetry?: () => void
}

export function ErrorNotice({ error, isRejection = false, hint, onRetry }: Props) {
  const requestId = error instanceof ApiError ? error.requestId : null
  return (
    <div
      role="alert"
      className={cn('rounded-md px-4 py-4', isRejection ? 'bg-warning-soft text-warning' : 'bg-destructive-soft text-destructive')}
    >
      <p className="font-semibold">{error instanceof ApiError ? error.message : 'Ocurrió un error inesperado'}</p>
      {hint && <p className="mt-1">{hint}</p>}
      {requestId && <p className="mt-2 text-sm wrap-anywhere">Código de la petición: {requestId}</p>}
      {onRetry && (
        <Button variant="outline" className="mt-3" onClick={onRetry}>
          Reintentar
        </Button>
      )}
    </div>
  )
}
