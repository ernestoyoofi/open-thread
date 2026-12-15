import { TriangleExclamation, Xmark } from '@gravity-ui/icons'
import { AnimatePresence, motion } from 'framer-motion'
import type { DraftPhoto } from '../hooks/usePhotoDraft'

export function PhotoDraftGrid({
  items,
  onRemove,
  disabled = false,
}: {
  items: DraftPhoto[]
  onRemove: (key: string) => void
  disabled?: boolean
}) {
  if (items.length === 0) return null

  return (
    <div className="mt-3 grid grid-cols-2 gap-2 sm:grid-cols-4">
      <AnimatePresence initial={false}>
        {items.map((item, index) => {
          const src = item.media?.url ?? item.previewUrl ?? ''
          return (
            <motion.div
              key={item.key}
              layout
              initial={{ opacity: 0, scale: 0.96 }}
              animate={{ opacity: 1, scale: 1 }}
              exit={{ opacity: 0, scale: 0.96 }}
              transition={{ duration: 0.18, ease: [0.22, 1, 0.36, 1] }}
              className="relative aspect-square overflow-hidden rounded-xl border border-line bg-paper"
            >
              {src && (
                <img
                  src={src}
                  alt={item.media ? `Selected photo ${index + 1}` : `Preview of ${item.name}`}
                  width={item.media?.width ?? 400}
                  height={item.media?.height ?? 400}
                  className="h-full w-full object-cover"
                />
              )}

              {item.status === 'uploading' && (
                <div className="absolute inset-0 flex flex-col items-center justify-center gap-1.5 bg-ink/80 text-xs font-medium text-paper">
                  <span
                    aria-hidden="true"
                    className="h-5 w-5 animate-spin rounded-full border-2 border-paper/40 border-t-paper"
                  />
                  <span>Uploading</span>
                </div>
              )}

              {item.status === 'failed' && (
                <div className="absolute inset-0 flex flex-col items-center justify-center gap-1 bg-danger-soft/95 px-2 text-center text-xs font-medium text-danger">
                  <TriangleExclamation width={18} height={18} aria-hidden="true" />
                  <span>Upload failed</span>
                </div>
              )}

              {item.status !== 'uploading' && !disabled && (
                <button
                  type="button"
                  onClick={() => onRemove(item.key)}
                  aria-label={item.media ? `Remove photo ${index + 1}` : `Remove ${item.name}`}
                  className="absolute right-1 top-1 flex h-11 w-11 items-center justify-center rounded-full text-ink"
                >
                  <span className="flex h-8 w-8 items-center justify-center rounded-full border border-line bg-paper shadow-sm">
                    <Xmark width={15} height={15} aria-hidden="true" />
                  </span>
                </button>
              )}
            </motion.div>
          )
        })}
      </AnimatePresence>
    </div>
  )
}
