import { useState } from 'react'
import { useAuth } from '../hooks/useAuth'
import { usePhotoDraft } from '../hooks/usePhotoDraft'
import { createThread, errorMessage } from '../lib/api'
import type { Post } from '../types'
import { Avatar } from './Avatar'
import { PostFormFields } from './PostFormFields'

export function Composer({ onCreated }: { onCreated: (thread: Post) => void }) {
  const { user } = useAuth()
  const [body, setBody] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [status, setStatus] = useState('')
  const draft = usePhotoDraft()

  if (!user) return null

  async function handleSubmit() {
    setSubmitting(true)
    setError(null)
    try {
      const thread = await createThread(body.trim(), draft.mediaIds)
      draft.reset()
      setBody('')
      onCreated(thread)
      setStatus('Thread posted.')
    } catch (caught) {
      setError(errorMessage(caught, 'Could not post your thread. Your draft is still here.'))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <section aria-label="New thread" className="border-b border-line px-5 py-5">
      <div className="flex gap-3.5">
        <Avatar user={user} />
        <div className="min-w-0 flex-1">
          <PostFormFields
            id="composer-input"
            label="Start a thread"
            hideLabel
            value={body}
            onChange={(next) => {
              setBody(next)
              if (error) setError(null)
            }}
            placeholder="Share a thought, a question, or something you made."
            draft={draft}
            error={error}
            submitting={submitting}
            submitLabel="Post thread"
            submittingLabel="Posting..."
            onSubmit={() => void handleSubmit()}
          />
          <p className="sr-only" role="status" aria-live="polite">
            {status}
          </p>
        </div>
      </div>
    </section>
  )
}
