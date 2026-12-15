import { Picture } from '@gravity-ui/icons'
import { useId } from 'react'
import { MAX_PHOTOS } from '../hooks/usePhotoDraft'
import { classNames } from '../lib/format'

export function PhotoPicker({
  count,
  onFiles,
  disabled = false,
}: {
  count: number
  onFiles: (files: File[]) => void
  disabled?: boolean
}) {
  const inputId = useId()
  const remaining = MAX_PHOTOS - count

  return (
    <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
      {remaining > 0 ? (
        <>
          <input
            id={inputId}
            type="file"
            accept="image/jpeg,image/png,image/gif,image/webp"
            multiple
            disabled={disabled}
            className="peer sr-only"
            onChange={(event) => {
              const files = Array.from(event.target.files ?? [])
              event.target.value = ''
              if (files.length > 0) onFiles(files)
            }}
          />
          <label
            htmlFor={inputId}
            className={classNames(
              'inline-flex min-h-11 items-center gap-2 rounded-full px-3 text-sm font-medium peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-accent',
              disabled ? 'cursor-not-allowed text-muted opacity-60' : 'text-muted transition-colors hover:bg-paper hover:text-ink',
            )}
          >
            <Picture width={18} height={18} aria-hidden="true" />
            Add photos
          </label>
        </>
      ) : (
        <span className="inline-flex min-h-11 items-center gap-2 px-3 text-sm text-muted">
          <Picture width={18} height={18} aria-hidden="true" />
          Photo limit reached
        </span>
      )}
      <span className="text-xs tabular-nums text-muted">
        {count}/{MAX_PHOTOS}
      </span>
    </div>
  )
}
