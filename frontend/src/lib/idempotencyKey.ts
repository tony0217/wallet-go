import { useRef } from 'react'
import { ApiError } from '@/api/client'

export function isUncertain(error: unknown): boolean {
  return error instanceof ApiError && error.isUncertain
}

/**
 * Clave de la operación que se está enviando. Nace al enviar y vive hasta conocer el resultado,
 * así un reintento usa la misma. Está en un ref porque cambiarla no debe redibujar la pantalla.
 */
export function useIdempotencyKey() {
  const key = useRef<string>(null)
  return {
    get: () => (key.current ??= crypto.randomUUID()),
    /** Datos distintos son otra operación: necesitan otra clave. */
    discard: () => {
      key.current = null
    },
    settle: (error: unknown) => {
      if (!isUncertain(error)) key.current = null
    },
  }
}
