import type { Account } from '@/api/types'

const VISIBLE_ID_CHARS = 4

/** El nombre puede repetirse: el final del ID distingue a dos cuentas con el mismo nombre. */
export function accountLabel({ id, name }: Account): string {
  return `${name} ···${id.slice(-VISIBLE_ID_CHARS)}`
}
