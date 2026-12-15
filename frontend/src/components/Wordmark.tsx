import { Link } from 'react-router-dom'
import { classNames } from '../lib/format'

export function Wordmark({ compact = false }: { compact?: boolean }) {
  return (
    <Link
      to="/"
      aria-label="Open Thread home"
      className={classNames(
        'inline-flex items-baseline rounded-md font-sans font-bold leading-none tracking-[-0.055em] text-ink',
        compact ? 'text-[1.35rem]' : 'text-[1.6rem]',
      )}
    >
      <span>open</span>
      <span className="mx-[1px] font-medium text-accent">/</span>
      <span>thread</span>
    </Link>
  )
}
