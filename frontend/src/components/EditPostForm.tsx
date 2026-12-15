import { useState } from 'react'
import { usePhotoDraft } from '../hooks/usePhotoDraft'
import { errorMessage, updateReply, updateThread } from '../lib/api'
import type { Post } from '../types'
import { PostFormFields } from './PostFormFields'

export function EditPostForm({
  post,
  kind,
  onCancel,
  onSaved,
}: {
  post: Post
  kind: 'thread' | 'reply'
  onCancel: () => void
  onSaved: (updated: Post) => void
}) {
  const [body, setBody] = useState(post.body)
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const draft = usePhotoDraft(post.media)

  async function handleSubmit() {
    setSubmitting(true)
    setError(null)
    try {
      const updated =
        kind === 'thread'
          ? await updateThread(post.id, body.trim(), draft.mediaIds)
          : await updateReply(post.id, body.trim(), draft.mediaIds)
      draft.reset()
      onSaved(updated)
    } catch (caught) {
      setError(errorMessage(caught, 'Could not save your changes. Your draft is still here.'))
    } finally {
      setSubmitting(false)
    }
  }

  function handleCancel() {
    if (submitting) return
    draft.discard()
    onCancel()
  }

  return (
    <PostFormFields
      id={`edit-${kind}-${post.id}`}
      label={kind === 'thread' ? 'Edit thread' : 'Edit reply'}
      value={body}
      onChange={(next) => {
        setBody(next)
        if (error) setError(null)
      }}
      placeholder={kind === 'thread' ? 'Update your thread.' : 'Update your reply.'}
      draft={draft}
      error={error}
      submitting={submitting}
      submitLabel="Save changes"
      submittingLabel="Saving..."
      onSubmit={() => void handleSubmit()}
      onCancel={handleCancel}
      autoFocus
    />
  )
}
