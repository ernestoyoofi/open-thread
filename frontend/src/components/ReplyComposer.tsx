import { useState } from 'react'
import { useAuth } from '../hooks/useAuth'
import { usePhotoDraft } from '../hooks/usePhotoDraft'
import { createReply, errorMessage } from '../lib/api'
import type { Post } from '../types'
import { Avatar } from './Avatar'
import { PostFormFields } from './PostFormFields'

export function ReplyComposer({
  threadId,
  onCreated,
}: {
  threadId: number
  onCreated: (reply: Post) => void
}) {
  const { user } = useAuth()
  const [body, setBody] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const draft = usePhotoDraft()

  if (!user) return null

  async function handleSubmit() {
    setSubmitting(true)
    setError(null)
    try {
      const reply = await createReply(threadId, body.trim(), draft.mediaIds)
      draft.reset()
      setBody('')
      onCreated(reply)
    } catch (caught) {
      setError(errorMessage(caught, 'Could not post your reply. Your draft is still here.'))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <section aria-label="Write a reply" className="border-b border-line px-5 py-5">
      <div className="flex gap-3.5">
        <Avatar user={user} />
        <div className="min-w-0 flex-1">
          <PostFormFields
            id={`reply-input-${threadId}`}
            label="Write a reply"
            hideLabel
            value={body}
            onChange={(next) => {
              setBody(next)
              if (error) setError(null)
            }}
            placeholder="Add to this thread."
            draft={draft}
            error={error}
            submitting={submitting}
            submitLabel="Post reply"
            submittingLabel="Posting..."
            onSubmit={() => void handleSubmit()}
          />
        </div>
      </div>
    </section>
  )
}
