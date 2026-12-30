import { Skeleton } from './ui/skeleton'

export function Loading({ label }: { label: string }) {
  return (
    <div role="status" className="space-y-3 py-3">
      <p className="text-muted-foreground">{label}</p>
      {[0, 1, 2].map((row) => (
        <Skeleton key={row} className="h-10" />
      ))}
    </div>
  )
}
