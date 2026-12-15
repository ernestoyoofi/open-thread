export interface User {
  id: number
  handle: string
  display_name: string
}

export interface Media {
  id: number
  url: string
  content_type: string
  width: number
  height: number
}

export interface Post {
  id: number
  author: User
  body: string
  media: Media[]
  created_at: string
  edited_at: string | null
  reply_count: number
  owned: boolean
}

export interface ThreadsPage {
  threads: Post[]
  next_cursor: string | null
}

export interface ThreadDetail {
  thread: Post
  replies: Post[]
}

export interface Session {
  user: User
  token: string
}
