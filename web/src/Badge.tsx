import type { CSSProperties } from 'react'
import type { Session } from './api'
import { LOGOS } from './logos'

/** Colour and letters for agents without a logo here. Others get their first two letters. */
const LOOKS: Record<string, [text: string, hue: number]> = {
  pi: ['π', 265], omp: ['π+', 320], hermes: ['H', 45], opencode: ['Oc', 215], terminal: ['>_', 195],
}

type Props = { harness: string; name: string; session?: Session }

/** The mark of an agent, with what its session is doing now. */
export function Badge({ harness, name, session }: Props) {
  const [text, hue] = LOOKS[harness] ?? [name.slice(0, 2), 195]
  const logo = LOGOS[harness]
  const state = !session ? '' : session.ended ? 'finished' : session.working ? 'working' : 'waiting'
  return (
    <span className={`badge ${logo ? 'logo' : ''} ${state}`} style={(logo ? { color: logo.colour } : { '--hue': hue }) as CSSProperties} {...(state ? { role: 'img', 'aria-label': state } : { 'aria-hidden': true })}>
      {logo ? <svg viewBox="0 0 24 24" aria-hidden="true"><path d={logo.path} fillRule="evenodd" /></svg> : text}
    </span>
  )
}
