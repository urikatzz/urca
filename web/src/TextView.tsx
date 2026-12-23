import type { Text } from './api'
import { Icon } from './Icon'
import { PatchView, ReviewBar } from './PatchView'
import type { Review } from './useReview'
import { useLoaded } from './useLoaded'

type Props = {
  path: string
  /** True for the changes of a file instead of its content. */
  patch?: boolean
  /** Takes comments on the changes. */
  review?: Review
  /** Why something went wrong outside of this view. */
  problem?: string
  load(): Promise<Text>
  onBack(): void
}

/** Shows a file, or its changes, in place of the list it was chosen from. */
export function TextView({ path, patch = false, review, problem, load, onBack }: Props) {
  const { data, error, reload } = useLoaded(load)
  return (
    <>
      <div className="panel-bar">
        <button className="square" aria-label="Back" onClick={onBack}><Icon name="back" /></button>
        <strong title={path}><bdi>{path}</bdi></strong>
        <button className="square" title="Refresh" aria-label="Refresh" onClick={reload}><Icon name="refresh" /></button>
      </div>
      {(problem || error) && <p className="notice error" role="alert">{problem || error}</p>}
      {!data && !error && <p className="hint">Loading…</p>}
      {data && (
        <div className="text" tabIndex={0}>
          {data.content === '' && <p className="hint">{patch ? 'No changes any more.' : 'This file is empty.'}</p>}
          {patch ? <PatchView path={path} content={data.content} review={review} /> : <pre>{data.content}</pre>}
          {data.cut && <p className="hint">The rest is left out, because it is long.</p>}
        </div>
      )}
      {review && <ReviewBar review={review} />}
    </>
  )
}
