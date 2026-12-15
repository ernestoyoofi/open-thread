import { classNames, initials } from '../lib/format'
import type { User } from '../types'

export function Avatar({
  user,
  size = 'md',
  ring = false,
}: {
  user: User
  size?: 'sm' | 'md' | 'lg'
  ring?: boolean
}) {
  return (
    <span
      aria-hidden="true"
      className={classNames(
        'inline-flex shrink-0 select-none items-center justify-center rounded-full bg-ink font-sans font-semibold uppercase tracking-[0.02em] text-paper',
        size === 'sm' && 'h-8 w-8 text-[11px]',
        size === 'md' && 'h-10 w-10 text-[13px]',
        size === 'lg' && 'h-14 w-14 text-lg',
        ring && 'ring-4 ring-paper',
      )}
    >
      {initials(user.display_name)}
    </span>
  )
}
