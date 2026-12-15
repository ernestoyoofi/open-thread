import { Moon, Sun } from '@gravity-ui/icons'
import { useTheme } from '../hooks/useTheme'
import { classNames } from '../lib/format'

export function ThemeToggle({ compact = false }: { compact?: boolean }) {
  const { theme, toggle } = useTheme()
  const dark = theme === 'dark'
  const label = dark ? 'Switch to light mode' : 'Switch to dark mode'

  return (
    <button
      type="button"
      onClick={toggle}
      aria-label={label}
      className={classNames(
        'inline-flex min-h-11 items-center justify-center gap-2.5 text-sm font-medium text-muted transition-colors hover:bg-surface hover:text-ink',
        compact ? 'h-11 w-11 rounded-full' : 'w-full rounded-full px-4',
      )}
    >
      {dark ? <Sun width={18} height={18} aria-hidden="true" /> : <Moon width={18} height={18} aria-hidden="true" />}
      {!compact && <span>{dark ? 'Switch to light' : 'Switch to dark'}</span>}
    </button>
  )
}
