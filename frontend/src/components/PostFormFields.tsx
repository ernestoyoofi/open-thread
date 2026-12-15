import { TriangleExclamation } from '@gravity-ui/icons'
import { useEffect } from 'react'
import { useAutoGrow } from '../hooks/useAutoGrow'
import type { usePhotoDraft } from '../hooks/usePhotoDraft'
import { classNames, countChars } from '../lib/format'
import { PhotoDraftGrid } from './PhotoDraftGrid'
import { PhotoPicker } from './PhotoPicker'

export const MAX_POST_CHARS = 500

export function PostFormFields({
  id,
  label,
  hideLabel = false,
  value,
  onChange,
  placeholder,
  draft,
  error,
  submitting,
  submitLabel,
  submittingLabel,
  onSubmit,
  onCancel,
  autoFocus = false,
}: {
  id: string
  label: string
  hideLabel?: boolean
  autoFocus?: boolean
  value: string
  onChange: (value: string) => void
  placeholder: string
  draft: ReturnType<typeof usePhotoDraft>
  error: string | null
  submitting: boolean
  submitLabel: string
  submittingLabel: string
  onSubmit: () => void
  onCancel?: () => void
}) {
  const textareaRef = useAutoGrow(value, 300)
  useEffect(() => {
    if (autoFocus) textareaRef.current?.focus()
  }, [autoFocus, textareaRef])
  const chars = countChars(value)
  const overLimit = chars > MAX_POST_CHARS
  const hasContent = value.trim().length > 0 || draft.mediaIds.length > 0
  const canSubmit = !submitting && !draft.uploading && !draft.failed && !overLimit && hasContent
  const counterId = `${id}-counter`

  return (
    <form
      noValidate
      onSubmit={(event) => {
        event.preventDefault()
        if (canSubmit) onSubmit()
      }}
    >
      <label
        htmlFor={id}
        className={classNames(
          'mb-1.5 block text-sm font-semibold text-ink',
          hideLabel && 'sr-only',
        )}
      >
        {label}
      </label>
      <div className="rounded-2xl border border-line bg-surface px-3.5 pb-2.5 pt-3 transition-colors focus-within:border-accent/60 sm:px-4">
        <textarea
          id={id}
          ref={textareaRef}
          autoFocus={autoFocus}
          value={value}
          onChange={(event) => onChange(event.target.value)}
          placeholder={placeholder}
          rows={2}
          readOnly={submitting}
          aria-describedby={counterId}
          aria-invalid={overLimit || undefined}
          className="block w-full resize-none rounded-lg bg-transparent font-sans text-[1.02rem] leading-[1.6] tracking-[-0.005em] text-ink placeholder:text-muted"
        />

        <PhotoDraftGrid items={draft.items} onRemove={draft.remove} disabled={submitting} />

        {error && (
          <p role="alert" className="mt-2 flex items-start gap-1.5 text-sm font-medium text-danger">
            <TriangleExclamation width={16} height={16} aria-hidden="true" className="mt-0.5 shrink-0" />
            <span>{error}</span>
          </p>
        )}
        {!error && draft.notice && (
          <p role="status" className="mt-2 text-sm text-muted">
            {draft.notice}
          </p>
        )}

        <div className="mt-2 flex flex-wrap items-center justify-between gap-x-3 gap-y-2 border-t border-line pt-2">
          <PhotoPicker count={draft.items.length} onFiles={draft.addFiles} disabled={submitting} />
          <div className="ml-auto flex flex-wrap items-center justify-end gap-1.5">
            <span
              id={counterId}
              className={classNames(
                'mr-1.5 font-mono text-xs tabular-nums',
                overLimit ? 'font-semibold text-danger' : 'text-muted',
              )}
            >
              {chars}/{MAX_POST_CHARS}
            </span>
            {onCancel && (
              <button
                type="button"
                onClick={onCancel}
                disabled={submitting}
                className="inline-flex min-h-11 items-center rounded-full px-4 text-sm font-medium text-muted transition-colors hover:bg-paper hover:text-ink disabled:opacity-60"
              >
                Cancel
              </button>
            )}
            <button
              type="submit"
              disabled={!canSubmit}
              className="inline-flex min-h-11 items-center justify-center rounded-full bg-accent px-5 text-sm font-semibold text-on-accent transition-colors hover:bg-accent-strong disabled:bg-line disabled:text-muted"
            >
              {submitting ? submittingLabel : submitLabel}
            </button>
          </div>
        </div>
      </div>
    </form>
  )
}
