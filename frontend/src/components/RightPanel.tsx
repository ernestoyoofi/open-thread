import { useAuth } from '../hooks/useAuth'
import { Avatar } from './Avatar'

const notes = [
  'Up to 500 characters in a thread or reply.',
  'Up to 4 photos per post, 5 MB each.',
  'Edit and delete your own posts. Replies stay inside their thread.',
]

export function RightPanel() {
  const { user } = useAuth()
  if (!user) return null

  return (
    <aside aria-label="About your session" className="hidden xl:block">
      <div className="sticky top-0 px-1 py-7">
        <section className="rounded-3xl border border-line bg-surface p-5">
          <p className="text-sm font-semibold text-accent">Your anonymous space</p>
          <div className="mt-4 flex items-center gap-3">
            <Avatar user={user} size="lg" />
            <div className="min-w-0">
              <p className="truncate text-lg font-bold leading-tight tracking-[-0.02em] text-ink">{user.display_name}</p>
              <p className="truncate text-sm text-muted">@{user.handle}</p>
            </div>
          </div>
          <p className="mt-4 text-sm leading-relaxed text-muted">
            No email, no password. This identity lives in this browser, and clearing site data starts a new one.
          </p>
        </section>

        <section className="mt-5 rounded-3xl border border-line p-5">
          <h2 className="text-base font-bold tracking-[-0.01em] text-ink">Thread notes</h2>
          <ul className="mt-3 space-y-2.5 text-sm leading-relaxed text-muted">
            {notes.map((note) => (
              <li key={note} className="flex gap-2">
                <span aria-hidden="true" className="font-mono font-semibold text-accent">
                  /
                </span>
                <span>{note}</span>
              </li>
            ))}
          </ul>
        </section>

        <p className="mt-4 px-2 text-xs leading-relaxed text-muted">
          Posts are public to anyone who opens the site. There is no search, so threads move down the feed as new ones
          arrive.
        </p>
      </div>
    </aside>
  )
}
