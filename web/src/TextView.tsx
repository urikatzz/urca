import type { Text } from './api'
import { Icon } from './Icon'
import { patchLines } from './patch'
import { useLoaded } from './useLoaded'

type Props = {
  path: string
  /** True for the changes of a file instead of its content. */
  patch?: boolean
  load(): Promise<Text>
  onBack(): void
}

/** Shows a file, or its changes, in place of the list it was chosen from. */
export function TextView({ path, patch = false, load, onBack }: Props) {
  const { data, error, reload } = useLoaded(load)
  return (
    <>
      <div className="panel-bar">
        <button className="square" aria-label="Back" onClick={onBack}><Icon name="back" /></button>
        <strong title={path}><bdi>{path}</bdi></strong>
        <button className="square" title="Refresh" aria-label="Refresh" onClick={reload}><Icon name="refresh" /></button>
      </div>
      {error && <p className="notice error" role="alert">{error}</p>}
      {!data && !error && <p className="hint">Loading…</p>}
      {data && (
        <div className="text" tabIndex={0}>
          {data.content === '' && <p className="hint">{patch ? 'No changes any more.' : 'This file is empty.'}</p>}
          <pre>{patch ? patchLines(data.content).map(({ kind, text }, i) => <span key={i} className={kind}>{text + '\n'}</span>) : data.content}</pre>
          {data.cut && <p className="hint">The rest is left out, because it is long.</p>}
        </div>
      )}
    </>
  )
}
