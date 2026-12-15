import { Comment, House, Plus } from '@gravity-ui/icons'
import type { ReactNode } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { useAuth } from '../hooks/useAuth'
import { useComposeAction } from '../hooks/useComposeAction'
import { classNames } from '../lib/format'
import { Avatar } from './Avatar'
import { ThemeToggle } from './ThemeToggle'
import { Wordmark } from './Wordmark'

function SidebarLink({
  to,
  active,
  icon,
  children,
}: {
  to: string
  active: boolean
  icon: ReactNode
  children: ReactNode
}) {
  return (
    <Link
      to={to}
      aria-current={active ? 'page' : undefined}
      className={classNames(
        'inline-flex min-h-12 items-center gap-3 rounded-full border px-4 text-[0.95rem] transition-colors',
        active
          ? 'border-line bg-surface font-semibold text-ink'
          : 'border-transparent font-medium text-muted hover:bg-surface hover:text-ink',
      )}
    >
      <span className={active ? 'text-accent' : 'text-muted'}>{icon}</span>
      {children}
    </Link>
  )
}

export function Sidebar() {
  const { user } = useAuth()
  const location = useLocation()
  const goCompose = useComposeAction()
  if (!user) return null

  const view = new URLSearchParams(location.search).get('view')
  const isHome = location.pathname === '/' && view !== 'yours'
  const isYours = location.pathname === '/' && view === 'yours'

  return (
    <aside className="hidden lg:block">
      <div className="sticky top-0 flex h-dvh flex-col px-5 py-7">
        <header>
          <Wordmark />
        </header>

        <nav aria-label="Primary" className="mt-10 flex flex-col gap-1">
          <SidebarLink to="/" active={isHome} icon={<House width={19} height={19} aria-hidden="true" />}>
            Home
          </SidebarLink>
          <SidebarLink to="/?view=yours" active={isYours} icon={<Comment width={19} height={19} aria-hidden="true" />}>
            Your threads
          </SidebarLink>
        </nav>

        <button
          type="button"
          onClick={goCompose}
          className="mt-5 inline-flex min-h-12 w-full items-center justify-center gap-2 rounded-full bg-accent px-4 text-sm font-semibold text-on-accent transition-colors hover:bg-accent-strong"
        >
          <Plus width={18} height={18} aria-hidden="true" />
          New thread
        </button>

        <div className="mt-auto space-y-3">
          <div className="rounded-3xl border border-line bg-surface p-3.5">
            <div className="flex items-center gap-2.5">
              <Avatar user={user} size="sm" />
              <div className="min-w-0">
                <p className="truncate text-sm font-semibold text-ink">{user.display_name}</p>
                <p className="truncate text-xs text-muted">@{user.handle}</p>
              </div>
            </div>
            <p className="mt-2.5 text-xs leading-relaxed text-muted">Anonymous session, kept in this browser.</p>
          </div>
          <ThemeToggle />
        </div>
      </div>
    </aside>
  )
}
