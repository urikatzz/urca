import { useEffect, useState } from 'react'
import { loadCommands } from './api'
import type { Command } from './suggest'

/** The commands of a session's agent, read once they are first needed. */
export function useCommands(session: string, needed: boolean): Command[] | undefined {
  const [commands, setCommands] = useState<Command[]>()
  const load = needed && !commands
  useEffect(() => {
    if (!load) return
    let current = true
    // Without the list the message can still be typed and sent.
    loadCommands(session).then((all) => current && setCommands(all), () => current && setCommands([]))
    return () => {
      current = false
    }
  }, [session, load])
  return commands
}
