import { classNames } from '../lib/format'
import type { Media } from '../types'

export function MediaGrid({
  media,
  authorHandle,
  className,
}: {
  media: Media[]
  authorHandle: string
  className?: string
}) {
  if (media.length === 0) return null
  const count = media.length

  return (
    <div
      className={classNames(
        'grid gap-1.5 overflow-hidden rounded-2xl',
        count === 1 ? 'grid-cols-1' : 'grid-cols-2',
        className,
      )}
    >
      {media.map((item, index) => {
        const wideFirst = count === 3 && index === 0
        return (
          <a
            key={item.id}
            href={item.url}
            target="_blank"
            rel="noreferrer"
            aria-label={`Open photo ${index + 1} of ${count} by @${authorHandle} in a new tab`}
            className={classNames(
              'group relative block overflow-hidden bg-line',
              count === 1 && 'aspect-[4/3]',
              count > 1 && wideFirst && 'col-span-2 aspect-[16/9]',
              count > 1 && !wideFirst && 'aspect-square',
            )}
          >
            <img
              src={item.url}
              alt={`Photo ${index + 1} of ${count} attached to a post by @${authorHandle}`}
              width={item.width}
              height={item.height}
              loading="lazy"
              decoding="async"
              className="h-full w-full object-cover transition-transform duration-300 group-hover:scale-[1.02]"
            />
          </a>
        )
      })}
    </div>
  )
}
