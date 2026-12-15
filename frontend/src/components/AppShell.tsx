import { useEffect } from 'react'
import { Outlet, useLocation } from 'react-router-dom'
import { useAuth } from '../hooks/useAuth'
import { MobileHeader, MobileNav } from './MobileChrome'
import { RightPanel } from './RightPanel'
import { Sidebar } from './Sidebar'
import { Wordmark } from './Wordmark'

function AuthSplash() {
  return (
    <div className="grid min-h-dvh place-items-center px-5 py-10">
      <h1 className="sr-only">Open Thread</h1>
      <div className="flex flex-col items-center text-center">
        <Wordmark />
        <p role="status" aria-live="polite" className="mt-5 flex items-center gap-2.5 text-sm text-muted">
          <span
            aria-hidden="true"
            className="h-4 w-4 animate-spin rounded-full border-2 border-line border-t-accent"
          />
          Setting up your anonymous space...
        </p>
      </div>
    </div>
  )
}

function AuthFailure({ message, onRetry }: { message: string | null; onRetry: () => void }) {
  return (
    <div className="grid min-h-dvh place-items-center px-5 py-10">
      <div className="w-full max-w-md rounded-2xl border border-line bg-surface p-6 sm:p-8">
        <Wordmark />
        <h1 className="mt-6 text-2xl font-bold leading-tight tracking-[-0.03em] text-ink">We could not open the app</h1>
        <p role="alert" className="mt-3 text-sm leading-relaxed text-muted">
          {message ?? 'The API did not answer. Check that the Go server is running, then try again.'}
        </p>
        <button
          type="button"
          onClick={onRetry}
          className="mt-6 inline-flex min-h-11 items-center justify-center rounded-full bg-accent px-5 text-sm font-semibold text-on-accent transition-colors hover:bg-accent-strong"
        >
          Try again
        </button>
      </div>
    </div>
  )
}

export function AppShell() {
  const auth = useAuth()
  const location = useLocation()

  useEffect(() => {
    if (location.hash !== '#composer') {
      window.scrollTo(0, 0)
    }
  }, [location.pathname, location.search, location.hash])

  if (auth.status === 'loading') {
    return <AuthSplash />
  }
  if (auth.status === 'error') {
    return <AuthFailure message={auth.error} onRetry={auth.retry} />
  }

  return (
    <div className="mx-auto min-h-dvh w-full max-w-[1280px] lg:grid lg:grid-cols-[220px_minmax(0,680px)] lg:justify-center xl:grid-cols-[240px_minmax(0,640px)_308px] xl:gap-8">
      <Sidebar />

      <div className="mx-auto w-full min-w-0 pb-20 md:max-w-[680px] lg:mx-0 lg:max-w-none lg:border-x lg:border-line lg:pb-0">
        <MobileHeader />
        <main className="min-w-0">
          <Outlet />
        </main>
        <footer className="border-t border-line px-5 py-5 text-xs leading-relaxed text-muted">
          <span className="mr-1.5 font-sans text-sm font-bold tracking-[-0.04em] text-ink">
            open<span className="font-normal italic text-accent">/</span>thread
          </span>
          Anonymous by default. Your session stays in this browser.
        </footer>
      </div>

      <RightPanel />
      <MobileNav />
    </div>
  )
}
