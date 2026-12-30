import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { createAccount, createTransfer, listAccounts, listAuditEvents, listMovements } from './client'
import type { AuditResult, TransferData } from './types'

export function useAccounts() {
  return useQuery({ queryKey: ['accounts'], queryFn: listAccounts })
}

export function useMovements(accountId: string) {
  return useInfiniteQuery({
    queryKey: ['movements', accountId],
    queryFn: ({ pageParam }) => listMovements(accountId, { cursor: pageParam }),
    initialPageParam: null as number | null,
    getNextPageParam: (page) => page.next_cursor,
  })
}

export function useAuditEvents(result?: AuditResult) {
  return useInfiniteQuery({
    queryKey: ['audit-events', result],
    queryFn: ({ pageParam }) => listAuditEvents({ result, cursor: pageParam }),
    initialPageParam: null as number | null,
    getNextPageParam: (page) => page.next_cursor,
  })
}

export function useCreateAccount() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: ({ name, balanceCents, idempotencyKey }: { name: string; balanceCents: number; idempotencyKey: string }) =>
      createAccount(name, balanceCents, idempotencyKey),
    // Espera la lista nueva para poder seleccionar la cuenta creada.
    onSuccess: () => client.invalidateQueries(),
  })
}

export function useCreateTransfer() {
  const client = useQueryClient()
  return useMutation({
    mutationFn: ({ data, idempotencyKey }: { data: TransferData; idempotencyKey: string }) => createTransfer(data, idempotencyKey),
    // También después de un error: si no sabemos el resultado, los saldos pudieron cambiar.
    // No devuelve la promesa: el resultado se muestra sin esperar a que se refresquen.
    onSettled: () => {
      void client.invalidateQueries()
    },
  })
}
