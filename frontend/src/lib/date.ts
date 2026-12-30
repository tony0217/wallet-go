const dateTime = new Intl.DateTimeFormat('es-MX', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })

export function formatDate(iso: string): string {
  return dateTime.format(new Date(iso))
}
