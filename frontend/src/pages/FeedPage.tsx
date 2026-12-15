import { TriangleExclamation } from '@gravity-ui/icons'
import { AnimatePresence, motion } from 'framer-motion'
import { useCallback, useEffect, useRef, useState } from 'react'
import { Link, useLocation, useSearchParams } from 'react-router-dom'
import { Composer } from '../components/Composer'
import { LoadingBlock } from '../components/LoadingBlock'
import { PostItem } from '../components/PostItem'
import { usePageTitle } from '../hooks/usePageTitle'
import { errorMessage, listThreads } from '../lib/api'
import { classNames } from '../lib/format'
import type { Post } from '../types'

function FeedTab({ to, active, children }: { to: string; active: boolean; children: string }) {
  return (
    <Link
      to={to}
      aria-current={active ? 'page' : undefined}
      className={classNames(
        'relative flex min-h-11 flex-1 items-center justify-center text-sm transition-colors hover:bg-surface',
        active ? 'font-semibold text-ink' : 'font-medium text-muted hover:text-ink',
      )}
    >
      {children}
      {active && (
        <motion.span
          layoutId="feed-tab-underline"
          className="absolute inset-x-0 bottom-0 mx-auto h-[3px] w-16 rounded-full bg-accent"
          transition={{ duration: 0.2, ease: [0.22, 1, 0.36, 1] }}
        />
      )}
    </Link>
  )
}

export function FeedPage() {
  const [searchParams] = useSearchParams()
  const isYours = searchParams.get('view') === 'yours'
  const location = useLocation()

  const [threads, setThreads] = useState<Post[]>([])
  const [nextCursor, setNextCursor] = useState<string | null>(null)
  const [status, setStatus] = useState<'loading' | 'ready' | 'error'>('loading')
  const [error, setError] = useState<string | null>(null)
  const [loadingMore, setLoadingMore] = useState(false)
  const [moreError, setMoreError] = useState<string | null>(null)
  const requestRef = useRef(0)

  usePageTitle(isYours ? 'Your threads' : 'Home')

  const loadFirst = useCallback(async () => {
    const requestId = ++requestRef.current
    setStatus('loading')
    setError(null)
    setMoreError(null)
    setLoadingMore(false)
    try {
      const page = await listThreads(isYours ? { author: 'me' } : {})
      if (requestId !== requestRef.current) return
      setThreads(page.threads)
      setNextCursor(page.next_cursor)
      setStatus('ready')
    } catch (caught) {
      if (requestId !== requestRef.current) return
      setError(errorMessage(caught, 'Could not load threads. Check your connection and try again.'))
      setStatus('error')
    }
  }, [isYours])

  useEffect(() => {
    void loadFirst()
    return () => {
      requestRef.current += 1
    }
  }, [loadFirst])

  useEffect(() => {
    if (location.hash !== '#composer') return
    const frame = window.requestAnimationFrame(() => {
      const input = document.getElementById('composer-input')
      if (input instanceof HTMLTextAreaElement) {
        const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches
        input.scrollIntoView({ behavior: reduceMotion ? 'auto' : 'smooth', block: 'center' })
        input.focus({ preventScroll: true })
      }
    })
    return () => window.cancelAnimationFrame(frame)
  }, [location.hash, location.key])

  async function loadMore() {
    if (!nextCursor || loadingMore) return
    const requestId = requestRef.current
    setLoadingMore(true)
    setMoreError(null)
    try {
      const page = await listThreads({ cursor: nextCursor, ...(isYours ? { author: 'me' as const } : {}) })
      if (requestId !== requestRef.current) return
      setThreads((previous) => {
        const seen = new Set(previous.map((thread) => thread.id))
        return [...previous, ...page.threads.filter((thread) => !seen.has(thread.id))]
      })
      setNextCursor(page.next_cursor)
    } catch (caught) {
      if (requestId === requestRef.current) {
        setMoreError(errorMessage(caught, 'Could not load more threads. Try again.'))
      }
    } finally {
      setLoadingMore(false)
    }
  }

  return (
    <>
      <div className="sticky top-14 z-20 border-b border-line bg-paper lg:top-0">
        <header className="px-5 pb-1 pt-4">
          <h1 className="text-[1.35rem] font-bold leading-tight tracking-[-0.03em] text-ink">
            {isYours ? 'Your threads' : 'Home'}
          </h1>
          <p className="mt-0.5 text-[13px] leading-relaxed text-muted">
            {isYours
              ? 'Threads you started with this anonymous identity.'
              : 'Fresh threads from everyone here. No likes, no reposts, just the writing.'}
          </p>
        </header>

        <nav aria-label="Feed view" className="flex">
          <FeedTab to="/" active={!isYours}>
            All threads
          </FeedTab>
          <FeedTab to="/?view=yours" active={isYours}>
            Yours
          </FeedTab>
        </nav>
      </div>

      {!isYours && (
        <Composer
          onCreated={(thread) => {
            setThreads((previous) => [thread, ...previous.filter((item) => item.id !== thread.id)])
          }}
        />
      )}

      <section aria-label={isYours ? 'Your threads' : 'All threads'} aria-busy={status === 'loading'} className="min-h-[260px]">
        {status === 'loading' && (
          <>
            <LoadingBlock label="Loading threads" rows={3} />
            <LoadingBlock label="Loading threads" rows={2} />
          </>
        )}

        {status === 'error' && (
          <div role="alert" className="px-5 py-12 text-center">
            <TriangleExclamation width={24} height={24} aria-hidden="true" className="mx-auto text-danger" />
            <h2 className="mt-3 text-xl font-bold tracking-[-0.02em] text-ink">The feed did not load</h2>
            <p className="mx-auto mt-2 max-w-sm text-sm leading-relaxed text-muted">{error}</p>
            <button
              type="button"
              onClick={() => void loadFirst()}
              className="mt-5 inline-flex min-h-11 items-center justify-center rounded-full bg-accent px-5 text-sm font-semibold text-on-accent transition-colors hover:bg-accent-strong"
            >
              Try again
            </button>
          </div>
        )}

        {status === 'ready' && threads.length === 0 && (
          <div className="px-5 py-12 text-center">
            <p className="text-xl font-bold tracking-[-0.02em] text-ink">
              {isYours ? 'No threads from you yet' : 'The feed is quiet'}
            </p>
            <p className="mx-auto mt-2 max-w-sm text-sm leading-relaxed text-muted">
              {isYours
                ? 'You have not started a thread with this identity. Your posts will show up here.'
                : 'Start a thread above and give people something to reply to.'}
            </p>
            {isYours && (
              <Link
                to="/#composer"
                className="mt-5 inline-flex min-h-11 items-center justify-center rounded-full bg-accent px-5 text-sm font-semibold text-on-accent transition-colors hover:bg-accent-strong"
              >
                Start a thread
              </Link>
            )}
          </div>
        )}

        {status === 'ready' && threads.length > 0 && (
          <>
            <div>
              <AnimatePresence initial={false}>
                {threads.map((thread) => (
                  <PostItem
                    key={thread.id}
                    post={thread}
                    variant="feed-thread"
                    onUpdated={(updated) => {
                      setThreads((previous) => previous.map((item) => (item.id === updated.id ? updated : item)))
                    }}
                    onDeleted={() => {
                      setThreads((previous) => previous.filter((item) => item.id !== thread.id))
                    }}
                  />
                ))}
              </AnimatePresence>
            </div>

            {moreError && (
              <p role="alert" className="flex items-start justify-center gap-1.5 px-5 pt-4 text-sm font-medium text-danger">
                <TriangleExclamation width={16} height={16} aria-hidden="true" className="mt-0.5 shrink-0" />
                <span>{moreError}</span>
              </p>
            )}

            {nextCursor && (
              <div className="border-t border-line px-5 py-5 text-center">
                <button
                  type="button"
                  onClick={() => void loadMore()}
                  disabled={loadingMore}
                  className="inline-flex min-h-11 items-center justify-center rounded-full border border-line bg-surface px-5 text-sm font-semibold text-ink transition-colors hover:border-muted disabled:opacity-60"
                >
                  {loadingMore ? 'Loading...' : 'Load more threads'}
                </button>
              </div>
            )}
          </>
        )}
      </section>
    </>
  )
}
