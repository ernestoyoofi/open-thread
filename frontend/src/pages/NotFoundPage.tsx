import { Link } from 'react-router-dom'
import { usePageTitle } from '../hooks/usePageTitle'

export function NotFoundPage() {
  usePageTitle('Page not found')

  return (
    <div className="px-5 py-14">
      <p className="text-sm font-semibold text-accent">404</p>
      <h1 className="mt-2 text-2xl font-bold leading-tight tracking-[-0.03em] text-ink">This page is not part of the thread</h1>
      <p className="mt-3 max-w-md text-sm leading-relaxed text-muted">
        The address may be mistyped, or the page never existed. The feed is still where you left it.
      </p>
      <Link
        to="/"
        className="mt-6 inline-flex min-h-11 items-center justify-center rounded-full bg-accent px-5 text-sm font-semibold text-on-accent transition-colors hover:bg-accent-strong"
      >
        Back to home
      </Link>
    </div>
  )
}
