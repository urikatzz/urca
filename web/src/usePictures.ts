import { useEffect, useRef, useState } from 'react'
import { uploadPicture } from './api'
import { prepare } from './pictures'

/** One picture for the next message. It has no name until the Mac has it. */
export type Picture = { id: string; thumbnail?: string; name?: string }

export type Pictures = {
  list: Picture[]
  uploading: boolean
  add(files: Iterable<File>): void
  remove(ids: string[]): void
}

function saved(key: string): Picture[] {
  try {
    return JSON.parse(localStorage.getItem(key) ?? '[]')
  } catch {
    return []
  }
}

/** The pictures of a draft. Like its text, they stay when the owner looks at another tab. */
export function usePictures(session: string, onError: (message: string) => void): Pictures {
  const key = `urca-pictures-${session}`
  const [list, setList] = useState(() => saved(key))
  const uploads = useRef(new Map<string, AbortController>())

  useEffect(() => {
    const done = list.filter((p) => p.name)
    if (done.length > 0) localStorage.setItem(key, JSON.stringify(done))
    else localStorage.removeItem(key)
  }, [list, key])
  useEffect(() => {
    const running = uploads.current
    return () => running.forEach((u) => u.abort())
  }, [])

  const change = (id: string, values: Partial<Picture>): void =>
    setList((now) => now.map((p) => (p.id === id ? { ...p, ...values } : p)))
  const remove = (ids: string[]): void => {
    for (const id of ids) uploads.current.get(id)?.abort()
    setList((now) => now.filter((p) => !ids.includes(p.id)))
  }
  const upload = async (file: File): Promise<void> => {
    const id = crypto.randomUUID()
    const stop = new AbortController()
    uploads.current.set(id, stop)
    setList((now) => [...now, { id }])
    try {
      const { content, thumbnail } = await prepare(file)
      change(id, { thumbnail })
      change(id, { name: await uploadPicture(content, stop.signal) })
    } catch (e) {
      if (stop.signal.aborted) return // The owner took it away.
      remove([id])
      onError(e instanceof TypeError || (e as Error).name === 'TimeoutError' ? 'The picture could not be sent to the Mac.' : (e as Error).message)
    } finally {
      uploads.current.delete(id)
    }
  }

  return {
    list,
    uploading: list.some((p) => !p.name),
    add: (files) => {
      for (const file of files) if (file.type.startsWith('image/')) void upload(file)
    },
    remove,
  }
}
