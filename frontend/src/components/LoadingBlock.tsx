import { classNames } from '../lib/format'

export function LoadingBlock({ label = 'Loading', rows = 3 }: { label?: string; rows?: number }) {
  return (
    <div role="status" aria-live="polite" className="px-5 py-8">
      <span className="sr-only">{label}</span>
      <div aria-hidden="true" className="flex gap-3">
        <div className="h-10 w-10 shrink-0 animate-pulse rounded-full bg-line" />
        <div className="min-w-0 flex-1 space-y-3 pt-1">
          <div className="h-3.5 w-40 animate-pulse rounded bg-line" />
          {Array.from({ length: rows }).map((_, index) => (
            <div
              key={index}
              className={classNames('h-4 animate-pulse rounded bg-line', index === rows - 1 ? 'w-2/3' : 'w-full')}
            />
          ))}
        </div>
      </div>
    </div>
  )
}
