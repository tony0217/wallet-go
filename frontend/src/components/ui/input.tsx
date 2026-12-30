import { cn } from 'cn'
import type { ComponentProps } from 'react'

const field =
  'min-h-12 w-full min-w-0 rounded-md border border-input bg-card px-3 font-normal outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 aria-invalid:border-destructive disabled:opacity-60'

export function Input({ className, ...props }: ComponentProps<'input'>) {
  return <input autoComplete="off" className={cn(field, className)} {...props} />
}

export function Select({ className, ...props }: ComponentProps<'select'>) {
  return <select className={cn(field, className)} {...props} />
}
