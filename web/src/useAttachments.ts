import { useEffect, useRef, useState } from 'react'
import { uploadAttachment } from './api'
import { prepare } from './pictures'

/** The Mac refuses larger files too, but only after some of the upload. */
const MOST_BYTES = 100_000_000

/** One file for the next message. */
export type Attachment = {
  id: string
  /** What the owner calls it. */
  label: string
  /** Shown as a small picture instead of a name. */
  isPicture: boolean
  thumbnail?: string
  /** What the Mac calls it, once it has all of it. */
  name?: string
}

export type Attachments = {
  list: Attachment[]
  uploading: boolean
  add(files: Iterable<File>): void
  remove(ids: string[]): void
}

function saved(key: string): Attachment[] {
  try {
    return JSON.parse(localStorage.getItem(key) ?? '[]')
  } catch {
    return []
  }
}

/** The files of a draft. Like its text, they stay when the owner looks at another tab. */
export function useAttachments(session: string, onError: (message: string) => void): Attachments {
  const key = `urca-attachments-${session}`
  const [list, setList] = useState(() => saved(key))
  const uploads = useRef(new Map<string, AbortController>())

  useEffect(() => {
    const done = list.filter((a) => a.name)
    if (done.length > 0) localStorage.setItem(key, JSON.stringify(done))
    else localStorage.removeItem(key)
  }, [list, key])
  useEffect(() => {
    const running = uploads.current
    return () => running.forEach((u) => u.abort())
  }, [])

  const change = (id: string, values: Partial<Attachment>): void =>
    setList((now) => now.map((a) => (a.id === id ? { ...a, ...values } : a)))
  const remove = (ids: string[]): void => {
    for (const id of ids) uploads.current.get(id)?.abort()
    setList((now) => now.filter((a) => !ids.includes(a.id)))
  }
  const upload = async (file: File): Promise<void> => {
    const id = crypto.randomUUID()
    const stop = new AbortController()
    uploads.current.set(id, stop)
    const isPicture = file.type.startsWith('image/')
    setList((now) => [...now, { id, label: file.name, isPicture }])
    try {
      let content: Blob = file
      if (isPicture) {
        const prepared = await prepare(file)
        content = prepared.content
        change(id, { thumbnail: prepared.thumbnail, isPicture: prepared.thumbnail !== undefined })
      }
      if (content.size > MOST_BYTES) throw new Error(`${file.name} is larger than 100 MB.`)
      change(id, { name: await uploadAttachment(file.name, content, stop.signal) })
    } catch (e) {
      if (stop.signal.aborted) return // The owner took it away.
      remove([id])
      onError(e instanceof TypeError || (e as Error).name === 'TimeoutError' ? `${file.name} could not be sent to the Mac.` : (e as Error).message)
    } finally {
      uploads.current.delete(id)
    }
  }

  return {
    list,
    uploading: list.some((a) => !a.name),
    add: (files) => {
      for (const file of files) void upload(file)
    },
    remove,
  }
}
