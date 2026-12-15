import { Comment, House, Plus } from '@gravity-ui/icons'
import { Link, useLocation } from 'react-router-dom'
import { useComposeAction } from '../hooks/useComposeAction'
import { classNames } from '../lib/format'
import { ThemeToggle } from './ThemeToggle'
import { Wordmark } from './Wordmark'

export function MobileHeader() {
  return (
    <header className="sticky top-0 z-30 flex h-14 items-center justify-between border-b border-line bg-paper px-4 lg:hidden">
      <Wordmark compact />
      <ThemeToggle compact />
    </header>
  )
}

export function MobileNav() {
  const location = useLocation()
  const goCompose = useComposeAction()
  const view = new URLSearchParams(location.search).get('view')
  const isHome = location.pathname === '/' && view !== 'yours'
  const isYours = location.pathname === '/' && view === 'yours'

  const linkClass = (active: boolean) =>
    classNames(
      'flex min-h-16 flex-col items-center justify-center gap-1 text-xs font-medium transition-colors',
      active ? 'text-ink' : 'text-muted hover:text-ink',
    )

  return (
    <nav
      aria-label="Mobile"
      className="fixed inset-x-0 bottom-0 z-40 border-t border-line bg-surface pb-[env(safe-area-inset-bottom)] lg:hidden"
    >
      <div className="mx-auto grid max-w-lg grid-cols-3">
        <Link to="/" aria-current={isHome ? 'page' : undefined} className={linkClass(isHome)}>
          <House width={21} height={21} aria-hidden="true" className={isHome ? 'text-accent' : undefined} />
          <span>Home</span>
        </Link>

        <button
          type="button"
          onClick={goCompose}
          className="flex min-h-16 flex-col items-center justify-center gap-1 text-xs font-semibold text-accent"
        >
          <span className="flex h-8 w-8 items-center justify-center rounded-full bg-accent text-on-accent">
            <Plus width={18} height={18} aria-hidden="true" />
          </span>
          <span>New</span>
        </button>

        <Link to="/?view=yours" aria-current={isYours ? 'page' : undefined} className={linkClass(isYours)}>
          <Comment width={21} height={21} aria-hidden="true" className={isYours ? 'text-accent' : undefined} />
          <span>Yours</span>
        </Link>
      </div>
    </nav>
  )
}
