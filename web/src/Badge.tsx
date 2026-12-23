import type { CSSProperties } from 'react'
import type { Session } from './api'

/** Colour and letters for the agents Urca knows. Others get their first two letters. */
const LOOKS: Record<string, [text: string, hue: number]> = {
  claude: ['C', 18], codex: ['Cx', 165], pi: ['π', 265], omp: ['π+', 320], hermes: ['H', 45], opencode: ['Oc', 215], terminal: ['>_', 195],
}

type Props = { harness: string; name: string; session?: Session }

/** The mark of an agent, with what its session is doing now. */
export function Badge({ harness, name, session }: Props) {
  const [text, hue] = LOOKS[harness] ?? [name.slice(0, 2), 195]
  const state = !session ? '' : session.ended ? 'finished' : session.working ? 'working' : 'waiting'
  return (
    <span className={`badge ${state}`} style={{ '--hue': hue } as CSSProperties} {...(state ? { role: 'img', 'aria-label': state } : { 'aria-hidden': true })}>{text}</span>
  )
}
