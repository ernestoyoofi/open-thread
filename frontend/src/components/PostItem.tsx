import { Comment, Pencil, TrashBin, TriangleExclamation } from '@gravity-ui/icons'
import { AnimatePresence, motion } from 'framer-motion'
import { useCallback, useId, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import { deleteReply, deleteThread, errorMessage } from '../lib/api'
import { classNames, formatAbsoluteTime, formatRelativeTime } from '../lib/format'
import type { Post } from '../types'
import { Avatar } from './Avatar'
import { EditPostForm } from './EditPostForm'
import { MediaGrid } from './MediaGrid'

type Variant = 'feed-thread' | 'reply' | 'thread-detail'

const actionButton =
  'inline-flex min-h-11 items-center gap-1.5 rounded-full px-3 text-[13px] font-medium text-muted transition-colors hover:bg-surface hover:text-ink disabled:opacity-60'

export function PostItem({
  post,
  variant,
  onUpdated,
  onDeleted,
}: {
  post: Post
  variant: Variant
  onUpdated: (updated: Post) => void
  onDeleted: () => void
}) {
  const [editing, setEditing] = useState(false)
  const [confirming, setConfirming] = useState(false)
  const [deleting, setDeleting] = useState(false)
  const [deleteError, setDeleteError] = useState<string | null>(null)
  const keepButtonRef = useRef<HTMLButtonElement>(null)
  const deleteButtonRef = useRef<HTMLButtonElement>(null)
  const restoreFocusRef = useRef(false)
  const confirmTextId = useId()

  const isFeed = variant === 'feed-thread'
  const isReply = variant === 'reply'
  const isDetail = variant === 'thread-detail'
  const noun = isReply ? 'reply' : 'thread'
  const detailPath = `/t/${post.id}`
  const hasActions = (isFeed && !editing) || (post.owned && !editing)

  // The confirm panel mounts after the exit animation, so focus moves from mount callbacks.
  const focusKeepOnMount = useCallback((node: HTMLDivElement | null) => {
    if (node) keepButtonRef.current?.focus()
  }, [])

  const focusDeleteOnReturn = useCallback((node: HTMLDivElement | null) => {
    if (node && restoreFocusRef.current) {
      restoreFocusRef.current = false
      deleteButtonRef.current?.focus()
    }
  }, [])

  function cancelDelete() {
    if (deleting) return
    restoreFocusRef.current = true
    setConfirming(false)
    setDeleteError(null)
  }

  async function handleConfirmDelete() {
    setDeleting(true)
    setDeleteError(null)
    try {
      if (isReply) {
        await deleteReply(post.id)
      } else {
        await deleteThread(post.id)
      }
      onDeleted()
    } catch (caught) {
      setDeleteError(errorMessage(caught, `Could not delete this ${noun}. Try again.`))
      setDeleting(false)
    }
  }

  const avatar = <Avatar user={post.author} ring={isReply} />

  const meta = (
    <>
      {isFeed ? (
        <Link
          to={detailPath}
          className="min-w-0 truncate rounded-md font-semibold text-ink underline-offset-2 hover:underline"
        >
          {post.author.display_name}
        </Link>
      ) : (
        <span className="min-w-0 truncate font-semibold text-ink">{post.author.display_name}</span>
      )}
      <span className="min-w-0 truncate text-sm text-muted">@{post.author.handle}</span>
      <span aria-hidden="true" className="shrink-0 text-sm text-muted">
        ·
      </span>
      {isFeed ? (
        <Link
          to={detailPath}
          aria-label={`Open thread by ${post.author.display_name}, posted ${formatAbsoluteTime(post.created_at)}`}
          className="shrink-0 rounded-md hover:text-ink"
        >
          <time dateTime={post.created_at} title={formatAbsoluteTime(post.created_at)} className="whitespace-nowrap text-sm text-muted">
            {formatRelativeTime(post.created_at)}
          </time>
        </Link>
      ) : (
        <time dateTime={post.created_at} title={formatAbsoluteTime(post.created_at)} className="shrink-0 whitespace-nowrap text-sm text-muted">
          {formatRelativeTime(post.created_at)}
        </time>
      )}
      {post.edited_at && (
        <>
          <span aria-hidden="true" className="shrink-0 text-sm text-muted">
            ·
          </span>
          <span className="shrink-0 whitespace-nowrap text-sm text-muted" title={`Edited ${formatAbsoluteTime(post.edited_at)}`}>
            edited
          </span>
        </>
      )}
    </>
  )

  const bodyClass = classNames(
    'whitespace-pre-wrap [overflow-wrap:anywhere] font-sans tracking-[-0.008em] text-ink',
    isDetail ? 'mt-2 text-[1.2rem] leading-[1.55] sm:text-[1.3rem]' : 'mt-1.5 text-[1.02rem] leading-[1.55]',
  )

  return (
    <motion.article
      layout
      initial={{ opacity: 0, y: 8 }}
      animate={{ opacity: 1, y: 0 }}
      exit={{ opacity: 0, transition: { duration: 0.12 } }}
      transition={{ duration: 0.22, ease: [0.22, 1, 0.36, 1] }}
      className={classNames(
        'relative border-b border-line px-5 py-5',
        !isReply && 'last:border-b-0',
      )}
    >
      {isReply && (
        <span aria-hidden="true" className="pointer-events-none absolute bottom-0 left-10 top-0 w-px bg-line" />
      )}

      <div className="relative flex gap-3">
        {isFeed ? (
          <Link
            to={detailPath}
            aria-label={`Open thread by ${post.author.display_name}`}
            className="h-fit shrink-0 rounded-full"
          >
            {avatar}
          </Link>
        ) : (
          <div className="h-fit shrink-0">{avatar}</div>
        )}

        <div className="min-w-0 flex-1">
          {editing ? (
            <EditPostForm
              post={post}
              kind={isReply ? 'reply' : 'thread'}
              onCancel={() => setEditing(false)}
              onSaved={(updated) => {
                setEditing(false)
                onUpdated(updated)
              }}
            />
          ) : (
            <>
              <div className="flex min-w-0 items-center gap-x-1.5">{meta}</div>

              {post.body &&
                (isFeed ? (
                  <Link to={detailPath} className={classNames('block', bodyClass)}>
                    {post.body}
                  </Link>
                ) : (
                  <p className={bodyClass}>{post.body}</p>
                ))}

              <MediaGrid
                media={post.media}
                authorHandle={post.author.handle}
                className={isDetail ? 'mt-4' : 'mt-3'}
              />

              <AnimatePresence initial={false} mode="wait">
                {confirming ? (
                  <motion.div
                    key="confirm"
                    initial={{ opacity: 0, height: 0 }}
                    animate={{ opacity: 1, height: 'auto' }}
                    exit={{ opacity: 0, height: 0 }}
                    transition={{ duration: 0.18, ease: [0.22, 1, 0.36, 1] }}
                    className="overflow-hidden"
                  >
                    <div
                      ref={focusKeepOnMount}
                      role="group"
                      aria-label={`Confirm deleting this ${noun}`}
                      aria-describedby={confirmTextId}
                      onKeyDown={(event) => {
                        if (event.key === 'Escape') {
                          event.stopPropagation()
                          cancelDelete()
                        }
                      }}
                      className="mt-2 rounded-xl border border-line bg-paper px-3.5 py-3"
                    >
                      <p id={confirmTextId} className="text-sm text-ink">
                        {isReply
                          ? 'Delete this reply? This cannot be undone.'
                          : 'Delete this thread and its replies? This cannot be undone.'}
                      </p>
                      <div className="mt-2 flex flex-wrap items-center gap-2">
                        <button
                          ref={keepButtonRef}
                          type="button"
                          onClick={cancelDelete}
                          disabled={deleting}
                          className="inline-flex min-h-11 items-center rounded-full border border-line bg-surface px-4 text-sm font-medium text-ink transition-colors hover:border-muted disabled:opacity-60"
                        >
                          Keep it
                        </button>
                        <button
                          type="button"
                          onClick={() => void handleConfirmDelete()}
                          disabled={deleting}
                          className="inline-flex min-h-11 items-center rounded-full bg-danger px-4 text-sm font-semibold text-on-accent transition-opacity hover:opacity-90 disabled:opacity-60"
                        >
                          {deleting ? 'Deleting...' : `Delete ${noun}`}
                        </button>
                      </div>
                      {deleteError && (
                        <p role="alert" className="mt-2 flex items-start gap-1.5 text-sm font-medium text-danger">
                          <TriangleExclamation width={16} height={16} aria-hidden="true" className="mt-0.5 shrink-0" />
                          <span>{deleteError}</span>
                        </p>
                      )}
                    </div>
                  </motion.div>
                ) : (
                  hasActions && (
                    <motion.div
                      key="actions"
                      ref={focusDeleteOnReturn}
                      initial={{ opacity: 0 }}
                      animate={{ opacity: 1 }}
                      exit={{ opacity: 0 }}
                      transition={{ duration: 0.12 }}
                      className="-ml-2.5 mt-1.5 flex flex-wrap items-center gap-0.5"
                    >
                      {isFeed && (
                        <Link
                          to={detailPath}
                          className={classNames(
                            actionButton,
                            'border border-line hover:border-accent/40 hover:bg-accent-soft hover:text-accent',
                          )}
                          aria-label={
                            post.reply_count > 0
                              ? `Open thread by ${post.author.display_name}, ${post.reply_count} ${post.reply_count === 1 ? 'reply' : 'replies'}`
                              : `Reply to thread by ${post.author.display_name}`
                          }
                        >
                          <Comment width={17} height={17} aria-hidden="true" />
                          <span className="tabular-nums">
                            {post.reply_count > 0
                              ? `${post.reply_count} ${post.reply_count === 1 ? 'reply' : 'replies'}`
                              : 'Reply'}
                          </span>
                        </Link>
                      )}

                      {post.owned && (
                        <>
                          <button type="button" onClick={() => setEditing(true)} className={actionButton}>
                            <Pencil width={16} height={16} aria-hidden="true" />
                            Edit
                          </button>
                          <button
                            ref={deleteButtonRef}
                            type="button"
                            onClick={() => setConfirming(true)}
                            className={classNames(actionButton, 'hover:bg-danger-soft hover:text-danger')}
                          >
                            <TrashBin width={16} height={16} aria-hidden="true" />
                            Delete
                          </button>
                        </>
                      )}
                    </motion.div>
                  )
                )}
              </AnimatePresence>
            </>
          )}
        </div>
      </div>
    </motion.article>
  )
}
