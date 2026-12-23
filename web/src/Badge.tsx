import { useId, type CSSProperties } from 'react'
import type { Session } from './api'
import { LOGOS, type Logo } from './logos'

/** Colour of the letters that stand for an agent without a logo. */
const LETTERS_HUE = 195

type Props = { harness: string; name: string; session?: Session }

/** The mark of an agent, with what its session is doing now. */
export function Badge({ harness, name, session }: Props) {
  const logo = LOGOS[harness]
  const state = !session ? '' : session.ended ? 'finished' : session.working ? 'working' : 'waiting'
  const style = logo ? { color: logo.colour, '--tile': logo.tile, '--size': logo.tile && '88%' } : { '--hue': LETTERS_HUE }
  return (
    <span className={`badge ${logo ? 'logo' : ''} ${state}`} style={style as CSSProperties} {...(state ? { role: 'img', 'aria-label': state } : { 'aria-hidden': true })}>
      {logo ? <Drawing logo={logo} /> : name.slice(0, 2)}
    </span>
  )
}

function Drawing({ logo }: { logo: Logo }) {
  const gradientId = useId() // Each drawing has its own, as another one on the page can be hidden.
  const { gradient, detail } = logo
  return (
    <svg viewBox={logo.viewBox ?? '0 0 24 24'} aria-hidden="true">
      {gradient && (
        <linearGradient id={gradientId} x1="0" y1="0" x2="1" y2="1">
          {gradient.map((colour, i) => <stop key={colour} offset={i / (gradient.length - 1)} stopColor={colour} />)}
        </linearGradient>
      )}
      <path d={logo.path} fillRule="evenodd" fill={gradient && `url(#${gradientId})`} />
      {detail && <path d={detail.path} fill={detail.colour} />}
    </svg>
  )
}
