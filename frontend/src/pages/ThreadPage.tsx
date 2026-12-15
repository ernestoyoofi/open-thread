import { ArrowLeft, TriangleExclamation } from '@gravity-ui/icons'
import { AnimatePresence } from 'framer-motion'
import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { LoadingBlock } from '../components/LoadingBlock'
import { PostItem } from '../components/PostItem'
import { ReplyComposer } from '../components/ReplyComposer'
import { usePageTitle } from '../hooks/usePageTitle'
import { ApiError, errorMessage, getThread } from '../lib/api'
import type { ThreadDetail } from '../types'

export function ThreadPage() {
  const { threadId } = useParams()
  const navigate = useNavigate()
  const parsed = Number(threadId)
  const validId = typeof threadId === 'string' && /^[1-9]\d*$/.test(threadId) && Number.isSafeInteger(parsed)
  const id = validId ? parsed : 0

  const [detail, setDetail] = useState<ThreadDetail | null>(null)
  const [status, setStatus] = useState<'loading' | 'ready' | 'error' | 'not_found'>('loading')
  const [error, setError] = useState<string | null>(null)
  const [reloadKey, setReloadKey] = useState(0)

  usePageTitle(
    status === 'ready' && detail
      ? `Thread by ${detail.thread.author.display_name}`
      : status === 'not_found'
        ? 'Thread not found'
        : status === 'error'
          ? 'Thread unavailable'
          : 'Thread',
  )

  useEffect(() => {
    if (!validId) {
      setDetail(null)
      setStatus('not_found')
      return
    }
    let active = true
    setStatus('loading')
    setError(null)
    getThread(id)
      .then((data) => {
        if (!active) return
        setDetail(data)
        setStatus('ready')
      })
      .catch((caught: unknown) => {
        if (!active) return
        setDetail(null)
        if (caught instanceof ApiError && caught.status === 404) {
          setStatus('not_found')
          return
        }
        setError(errorMessage(caught, 'Could not load this thread. Check your connection and try again.'))
        setStatus('error')
      })
    return () => {
      active = false
    }
  }, [id, validId, reloadKey])

  if (status === 'not_found') {
    return (
      <div className="px-5 py-14">
        <p className="text-sm font-semibold text-accent">Thread</p>
        <h1 className="mt-2 text-2xl font-bold leading-tight tracking-[-0.03em] text-ink">This thread is not here</h1>
        <p className="mt-3 max-w-md text-sm leading-relaxed text-muted">
          It may have been deleted by its author, or the link may be mistyped.
        </p>
        <Link
          to="/"
          className="mt-6 inline-flex min-h-11 items-center justify-center gap-2 rounded-full bg-accent px-5 text-sm font-semibold text-on-accent transition-colors hover:bg-accent-strong"
        >
          <ArrowLeft width={17} height={17} aria-hidden="true" />
          Back to home
        </Link>
      </div>
    )
  }

  return (
    <>
      <header className="sticky top-14 z-20 flex items-center gap-2 border-b border-line bg-paper px-3 py-2 lg:top-0 lg:px-4">
        <Link
          to="/"
          aria-label="Back to feed"
          className="inline-flex h-11 w-11 shrink-0 items-center justify-center rounded-full text-ink transition-colors hover:bg-surface"
        >
          <ArrowLeft width={19} height={19} aria-hidden="true" />
        </Link>
        <h1 className="text-lg font-bold tracking-[-0.02em] text-ink">Thread</h1>
      </header>

      {status === 'loading' && <LoadingBlock label="Loading thread" rows={4} />}

      {status === 'error' && (
        <div role="alert" className="px-5 py-12 text-center">
          <TriangleExclamation width={24} height={24} aria-hidden="true" className="mx-auto text-danger" />
          <h2 className="mt-3 text-xl font-bold tracking-[-0.02em] text-ink">The thread did not load</h2>
          <p className="mx-auto mt-2 max-w-sm text-sm leading-relaxed text-muted">{error}</p>
          <div className="mt-5 flex flex-wrap items-center justify-center gap-3">
            <button
              type="button"
              onClick={() => setReloadKey((value) => value + 1)}
              className="inline-flex min-h-11 items-center justify-center rounded-full bg-accent px-5 text-sm font-semibold text-on-accent transition-colors hover:bg-accent-strong"
            >
              Try again
            </button>
            <Link
              to="/"
              className="inline-flex min-h-11 items-center justify-center rounded-full border border-line bg-surface px-5 text-sm font-semibold text-ink transition-colors hover:border-muted"
            >
              Back to home
            </Link>
          </div>
        </div>
      )}

      {status === 'ready' && detail && (
        <>
          <PostItem
            post={detail.thread}
            variant="thread-detail"
            onUpdated={(updated) => {
              setDetail((previous) =>
                previous ? { ...previous, thread: { ...updated, reply_count: previous.replies.length } } : previous,
              )
            }}
            onDeleted={() => navigate('/', { replace: true })}
          />

          <ReplyComposer
            threadId={detail.thread.id}
            onCreated={(reply) => {
              setDetail((previous) =>
                previous
                  ? {
                      ...previous,
                      replies: [...previous.replies, reply],
                      thread: { ...previous.thread, reply_count: previous.thread.reply_count + 1 },
                    }
                  : previous,
              )
            }}
          />

          <section aria-labelledby="replies-heading">
            <div className="flex items-baseline justify-between border-b border-line px-5 py-3.5">
              <h2 id="replies-heading" className="text-base font-bold tracking-[-0.01em] text-ink">
                Replies
              </h2>
              <span className="text-sm tabular-nums text-muted">
                {detail.replies.length} {detail.replies.length === 1 ? 'reply' : 'replies'}
              </span>
            </div>

            {detail.replies.length === 0 ? (
              <div className="px-5 py-10 text-center">
                <p className="text-lg font-bold tracking-[-0.02em] text-ink">No replies yet</p>
                <p className="mt-1.5 text-sm text-muted">Be the first to add to this thread.</p>
              </div>
            ) : (
              <ol aria-labelledby="replies-heading">
                <AnimatePresence initial={false}>
                  {detail.replies.map((reply) => (
                    <li key={reply.id}>
                      <PostItem
                        post={reply}
                        variant="reply"
                        onUpdated={(updated) => {
                          setDetail((previous) =>
                            previous
                              ? {
                                  ...previous,
                                  replies: previous.replies.map((item) => (item.id === updated.id ? updated : item)),
                                }
                              : previous,
                          )
                        }}
                        onDeleted={() => {
                          setDetail((previous) =>
                            previous
                              ? {
                                  ...previous,
                                  replies: previous.replies.filter((item) => item.id !== reply.id),
                                  thread: {
                                    ...previous.thread,
                                    reply_count: Math.max(0, previous.thread.reply_count - 1),
                                  },
                                }
                              : previous,
                          )
                        }}
                      />
                    </li>
                  ))}
                </AnimatePresence>
              </ol>
            )}
          </section>
        </>
      )}
    </>
  )
}
