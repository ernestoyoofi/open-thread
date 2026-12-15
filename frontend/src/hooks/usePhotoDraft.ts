import { useCallback, useEffect, useRef, useState } from 'react'
import { deleteMedia, errorMessage, uploadMedia } from '../lib/api'
import type { Media } from '../types'

export const MAX_PHOTOS = 4
export const MAX_PHOTO_BYTES = 5 * 1024 * 1024
const ACCEPTED_TYPES = new Set(['image/jpeg', 'image/png', 'image/gif', 'image/webp'])

export interface DraftPhoto {
  key: string
  name: string
  status: 'uploading' | 'ready' | 'failed'
  media?: Media
  previewUrl?: string
  isNew: boolean
  error?: string
}

function fromExisting(media: Media[]): DraftPhoto[] {
  return media.map((item) => ({
    key: `existing-${item.id}`,
    name: `photo-${item.id}`,
    status: 'ready',
    media: item,
    isNew: false,
  }))
}

export function usePhotoDraft(initialMedia: Media[] = []) {
  const [items, setItems] = useState<DraftPhoto[]>(() => fromExisting(initialMedia))
  const [notice, setNotice] = useState<string | null>(null)
  const itemsRef = useRef(items)
  const mountedRef = useRef(true)

  useEffect(() => {
    mountedRef.current = true
    return () => {
      mountedRef.current = false
      for (const item of itemsRef.current) {
        if (item.previewUrl) URL.revokeObjectURL(item.previewUrl)
        if (item.isNew && item.media) {
          void deleteMedia(item.media.id).catch(() => undefined)
        }
      }
    }
  }, [])

  async function uploadOne(item: DraftPhoto, file: File) {
    try {
      const media = await uploadMedia(file)
      if (item.previewUrl) URL.revokeObjectURL(item.previewUrl)
      if (!mountedRef.current) {
        void deleteMedia(media.id).catch(() => undefined)
        return
      }
      const next = itemsRef.current.map((entry) =>
        entry.key === item.key ? { ...entry, status: 'ready' as const, media, previewUrl: undefined, error: undefined } : entry,
      )
      itemsRef.current = next
      setItems(next)
    } catch (error) {
      if (!mountedRef.current) return
      const next = itemsRef.current.map((entry) =>
        entry.key === item.key
          ? { ...entry, status: 'failed' as const, error: errorMessage(error, 'Upload failed. Remove it and try again.') }
          : entry,
      )
      itemsRef.current = next
      setItems(next)
    }
  }

  const addFiles = useCallback((files: File[]) => {
    setNotice(null)
    const remaining = MAX_PHOTOS - itemsRef.current.length
    if (remaining <= 0) {
      setNotice('You can attach up to 4 photos.')
      return
    }

    let nextNotice: string | null = files.length > remaining ? 'You can attach up to 4 photos.' : null
    const note = (message: string) => {
      if (!nextNotice) nextNotice = message
    }
    const uploads: Array<{ item: DraftPhoto; file: File }> = []

    for (const file of files.slice(0, remaining)) {
      if (!ACCEPTED_TYPES.has(file.type)) {
        note('Use JPEG, PNG, GIF, or WebP images.')
        continue
      }
      if (file.size === 0) {
        note('That file is empty.')
        continue
      }
      if (file.size > MAX_PHOTO_BYTES) {
        note('Each photo must be 5 MB or smaller.')
        continue
      }
      const item: DraftPhoto = {
        key: `new-${crypto.randomUUID()}`,
        name: file.name || 'photo',
        status: 'uploading',
        previewUrl: URL.createObjectURL(file),
        isNew: true,
      }
      uploads.push({ item, file })
    }

    if (uploads.length === 0) {
      setNotice(nextNotice ?? 'Choose a photo to add.')
      return
    }
    setNotice(nextNotice)
    setItems((previous) => [...previous, ...uploads.map(({ item }) => item)])
    itemsRef.current = [...itemsRef.current, ...uploads.map(({ item }) => item)]
    for (const { item, file } of uploads) {
      void uploadOne(item, file)
    }
  }, [])

  function clearItems() {
    for (const item of itemsRef.current) {
      if (item.previewUrl) URL.revokeObjectURL(item.previewUrl)
    }
    itemsRef.current = []
    setItems([])
    setNotice(null)
  }

  const reset = useCallback(() => {
    clearItems()
  }, [])

  const discard = useCallback(() => {
    const remaining = itemsRef.current
    clearItems()
    for (const item of remaining) {
      if (item.isNew && item.media) {
        void deleteMedia(item.media.id).catch(() => undefined)
      }
    }
  }, [])

  const remove = useCallback((key: string) => {
    const target = itemsRef.current.find((entry) => entry.key === key)
    if (!target || target.status === 'uploading') return
    if (target.previewUrl) URL.revokeObjectURL(target.previewUrl)
    itemsRef.current = itemsRef.current.filter((entry) => entry.key !== key)
    setItems((previous) => previous.filter((entry) => entry.key !== key))
    if (target.isNew && target.media) {
      void deleteMedia(target.media.id).catch(() => undefined)
    }
  }, [])

  const readyMedia = items.flatMap((item) => (item.status === 'ready' && item.media ? [item.media] : []))
  const uploading = items.some((item) => item.status === 'uploading')
  const failed = items.some((item) => item.status === 'failed')

  return {
    items,
    notice,
    addFiles,
    remove,
    reset,
    discard,
    readyMedia,
    mediaIds: readyMedia.map((media) => media.id),
    uploading,
    failed,
    dismissNotice: () => setNotice(null),
  }
}
