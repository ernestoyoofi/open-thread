export function classNames(...parts: Array<string | false | null | undefined>): string {
  return parts.filter(Boolean).join(' ')
}

export function countChars(text: string): number {
  return Array.from(text).length
}

export function initials(displayName: string): string {
  const words = displayName.trim().split(/\s+/).filter(Boolean)
  if (words.length === 0) return '?'
  return words
    .slice(0, 2)
    .map((word) => Array.from(word)[0]?.toUpperCase() ?? '')
    .join('')
}

const relativeFormatter = new Intl.RelativeTimeFormat('en', { numeric: 'auto', style: 'narrow' })
const shortDateFormatter = new Intl.DateTimeFormat('en', { month: 'short', day: 'numeric' })
const shortDateYearFormatter = new Intl.DateTimeFormat('en', { month: 'short', day: 'numeric', year: 'numeric' })
const absoluteFormatter = new Intl.DateTimeFormat('en', { dateStyle: 'medium', timeStyle: 'short' })

export function formatRelativeTime(iso: string, nowMs = Date.now()): string {
  const date = new Date(iso)
  const seconds = Math.round((date.getTime() - nowMs) / 1000)
  const abs = Math.abs(seconds)
  if (abs < 45) return 'now'
  if (abs < 3600) return relativeFormatter.format(Math.round(seconds / 60), 'minute').replace(' min.', 'm').replace('min.', 'm')
  if (abs < 86400) return relativeFormatter.format(Math.round(seconds / 3600), 'hour').replace(' hr.', 'h').replace('hr.', 'h')
  if (abs < 604800) return relativeFormatter.format(Math.round(seconds / 86400), 'day').replace(' day', 'd').replace('day', 'd')
  return date.getFullYear() === new Date(nowMs).getFullYear()
    ? shortDateFormatter.format(date)
    : shortDateYearFormatter.format(date)
}

export function formatAbsoluteTime(iso: string): string {
  return absoluteFormatter.format(new Date(iso))
}
