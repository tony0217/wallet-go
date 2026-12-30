import { cva, type VariantProps } from 'class-variance-authority'
import { cn } from 'cn'
import type { ComponentProps } from 'react'

const buttonVariants = cva(
  'inline-flex min-h-12 items-center justify-center rounded-md px-5 font-semibold outline-none transition-colors focus-visible:ring-[3px] focus-visible:ring-ring/50 disabled:cursor-not-allowed',
  {
    variants: {
      variant: {
        default: 'bg-primary text-primary-foreground hover:bg-primary/90 disabled:bg-muted-foreground',
        outline: 'border border-input bg-card text-primary hover:bg-accent disabled:text-muted-foreground',
        choice:
          'border border-input bg-card px-4 font-normal hover:bg-accent aria-pressed:border-primary aria-pressed:bg-accent aria-pressed:text-primary disabled:text-muted-foreground',
      },
    },
    defaultVariants: { variant: 'default' },
  },
)

export function Button({ className, variant, type = 'button', ...props }: ComponentProps<'button'> & VariantProps<typeof buttonVariants>) {
  return <button type={type} className={cn(buttonVariants({ variant }), className)} {...props} />
}
