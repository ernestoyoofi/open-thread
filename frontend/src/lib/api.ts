import type { Media, Post, Session, ThreadDetail, ThreadsPage, User } from '../types'

const BASE = '/api/v1'
const TOKEN_KEY = 'open-thread.session.v1'

export class ApiError extends Error {
  status: number
  code: string
  fields?: Record<string, string>

  constructor(status: number, code: string, message: string, fields?: Record<string, string>) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.fields = fields
  }
}

let authToken: string | null = null
let pendingSession: Promise<Session> | null = null

export function getStoredToken(): string | null {
  try {
    const token = window.localStorage.getItem(TOKEN_KEY)
    return token && token.length > 0 ? token : null
  } catch {
    return null
  }
}

export function storeToken(token: string): void {
  try {
    window.localStorage.setItem(TOKEN_KEY, token)
  } catch {
    // Private modes can block storage; the in-memory token still works for this tab.
  }
}

export function clearStoredToken(): void {
  try {
    window.localStorage.removeItem(TOKEN_KEY)
  } catch {
    // Nothing to clear when storage is unavailable.
  }
}

async function request<T>(path: string, init: RequestInit = {}, withAuth = true): Promise<T> {
  const headers = new Headers(init.headers)
  if (withAuth && authToken) {
    headers.set('Authorization', `Bearer ${authToken}`)
  }
  if (init.body && !(init.body instanceof FormData) && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }

  let response: Response
  try {
    response = await fetch(`${BASE}${path}`, { ...init, headers })
  } catch {
    throw new ApiError(0, 'network_error', 'Could not reach the server. Check your connection and try again.')
  }

  if (!response.ok) {
    let code = 'request_failed'
    let message = 'The request could not be completed. Try again.'
    let fields: Record<string, string> | undefined
    try {
      const payload = (await response.json()) as { error?: { code?: string; message?: string; fields?: Record<string, string> } }
      if (payload.error?.code) code = payload.error.code
      if (payload.error?.message) message = payload.error.message
      fields = payload.error?.fields
    } catch {
      // Keep the fallback message when the server did not return JSON.
    }
    throw new ApiError(response.status, code, message, fields)
  }

  if (response.status === 204) {
    return undefined as T
  }
  return (await response.json()) as T
}

async function createSession(): Promise<Session> {
  const session = await request<Session>('/session', { method: 'POST' }, false)
  authToken = session.token
  storeToken(session.token)
  return session
}

async function resolveSession(): Promise<Session> {
  const stored = getStoredToken()
  if (stored) {
    authToken = stored
    try {
      const { user } = await request<{ user: User }>('/me')
      return { user, token: stored }
    } catch (error) {
      if (!(error instanceof ApiError) || error.status !== 401) {
        throw error
      }
      authToken = null
      clearStoredToken()
    }
  }
  return createSession()
}

export function ensureSession(): Promise<Session> {
  if (!pendingSession) {
    pendingSession = resolveSession().catch((error: unknown) => {
      pendingSession = null
      throw error
    })
  }
  return pendingSession
}

export async function listThreads(options: { cursor?: string; author?: 'me' } = {}): Promise<ThreadsPage> {
  const params = new URLSearchParams()
  if (options.cursor) params.set('cursor', options.cursor)
  if (options.author) params.set('author', options.author)
  const query = params.toString()
  return request<ThreadsPage>(`/threads${query ? `?${query}` : ''}`)
}

export function getThread(id: number): Promise<ThreadDetail> {
  return request<ThreadDetail>(`/threads/${id}`)
}

export async function createThread(body: string, mediaIds: number[]): Promise<Post> {
  const payload = await request<{ thread: Post }>('/threads', {
    method: 'POST',
    body: JSON.stringify({ body, media_ids: mediaIds }),
  })
  return payload.thread
}

export async function updateThread(id: number, body: string, mediaIds: number[]): Promise<Post> {
  const payload = await request<{ thread: Post }>(`/threads/${id}`, {
    method: 'PATCH',
    body: JSON.stringify({ body, media_ids: mediaIds }),
  })
  return payload.thread
}

export function deleteThread(id: number): Promise<void> {
  return request<void>(`/threads/${id}`, { method: 'DELETE' })
}

export async function createReply(threadId: number, body: string, mediaIds: number[]): Promise<Post> {
  const payload = await request<{ reply: Post }>(`/threads/${threadId}/replies`, {
    method: 'POST',
    body: JSON.stringify({ body, media_ids: mediaIds }),
  })
  return payload.reply
}

export async function updateReply(id: number, body: string, mediaIds: number[]): Promise<Post> {
  const payload = await request<{ reply: Post }>(`/replies/${id}`, {
    method: 'PATCH',
    body: JSON.stringify({ body, media_ids: mediaIds }),
  })
  return payload.reply
}

export function deleteReply(id: number): Promise<void> {
  return request<void>(`/replies/${id}`, { method: 'DELETE' })
}

export async function uploadMedia(file: File): Promise<Media> {
  const form = new FormData()
  form.append('file', file)
  const payload = await request<{ media: Media }>('/media', { method: 'POST', body: form })
  return payload.media
}

export function deleteMedia(id: number): Promise<void> {
  return request<void>(`/media/${id}`, { method: 'DELETE' })
}

export function errorMessage(error: unknown, fallback = 'Something went wrong. Try again.'): string {
  if (error instanceof ApiError) {
    if (error.fields) {
      const first = Object.values(error.fields)[0]
      if (first) return first
    }
    return error.message
  }
  if (error instanceof Error && error.message) {
    return error.message
  }
  return fallback
}
