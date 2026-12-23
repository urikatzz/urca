import { useEffect, useState } from 'react'
import { explain, sendMessage } from './api'
import { parseComments, reviewMessage, type Comment, type Place } from './review'

export type Review = {
  comments: Comment[]
  /** The agent that gets them. */
  agent: string
  sending: boolean
  add(place: Place, text: string): void
  remove(id: string): void
  /** Sends all comments, with one more if given. Returns false when that failed. */
  send(place?: Place, text?: string): Promise<boolean>
}

/** The comments on the changes in a folder. They are kept until the agent has them. */
export function useReview(session: string, folder: string, agent: string, onProblem: (text: string) => void): Review {
  const key = `urca-review-${folder}`
  const [comments, setComments] = useState(() => parseComments(localStorage.getItem(key)))
  const [sending, setSending] = useState(false)
  useEffect(() => {
    if (comments.length > 0) localStorage.setItem(key, JSON.stringify(comments))
    else localStorage.removeItem(key)
  }, [comments, key])

  // crypto.randomUUID needs https, which a local address may not have.
  const make = (place: Place, text: string): Comment => ({ ...place, text, id: `${Date.now()}-${Math.random()}` })
  return {
    comments,
    agent,
    sending,
    add: (place, text) => setComments((now) => [...now, make(place, text)]),
    remove: (id) => setComments((now) => now.filter((c) => c.id !== id)),
    send: async (place, text) => {
      const all = place && text ? [...comments, make(place, text)] : comments
      if (sending || all.length === 0) return false
      setSending(true)
      onProblem('')
      try {
        await sendMessage(session, reviewMessage(all))
        const sent = new Set(all.map((c) => c.id))
        setComments((now) => now.filter((c) => !sent.has(c.id)))
        return true
      } catch (e) {
        onProblem(explain(e))
        return false
      } finally {
        setSending(false)
      }
    },
  }
}
