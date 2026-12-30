// Acepta "150", "150.5" y "1,000.00".
const MONEY = /^\$?(\d+|\d{1,3}(?:,\d{3})+)(?:\.(\d{1,2}))?$/

/** Convierte pesos escritos a centavos sin usar decimales, o devuelve null si no es un monto. */
export function parseMoney(text: string): number | null {
  const match = MONEY.exec(text.trim())
  if (!match?.[1]) return null
  const pesos = match[1].replaceAll(',', '')
  const cents = Number(pesos + (match[2] ?? '').padEnd(2, '0'))
  return Number.isSafeInteger(cents) ? cents : null
}

const pesos = new Intl.NumberFormat('es-MX', { style: 'currency', currency: 'MXN' })

export function formatMoney(cents: number): string {
  return pesos.format(cents / 100)
}

export function formatChange(cents: number): string {
  return (cents < 0 ? '-' : '+') + formatMoney(Math.abs(cents))
}
