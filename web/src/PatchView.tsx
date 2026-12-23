import { Fragment, useState } from 'react'
import { Icon } from './Icon'
import { patchLines } from './patch'
import { samePlace, type Comment, type Place } from './review'
import type { Review } from './useReview'

type Props = {
  path: string
  content: string
  /** Without it, such as for a plain terminal, there is nobody to comment to. */
  review?: Review
}

/** The changes of a file. The + next to a line adds a comment for the agent. */
export function PatchView({ path, content, review }: Props) {
  const [writing, setWriting] = useState<Place>()
  const lines = patchLines(content).map((line) => ({
    ...line,
    place: line.number === undefined ? undefined : { path, line: line.number, old: line.kind === 'minus', code: line.text.slice(1) },
  }))
  const isShown = (place: Place): boolean => lines.some((line) => line.place && samePlace(line.place, place))
  const here = review?.comments.filter((c) => c.path === path) ?? []
  // The agent may have changed the line since. The comment then moves to the top.
  const moved = here.filter((c) => !isShown(c))

  const note = (comment: Comment, withLine = false) => (
    <div key={comment.id} className="note">
      <p>{withLine && <small>Line {comment.line}, changed since</small>}{comment.text}</p>
      <button className="square" aria-label={`Remove comment on line ${comment.line}`} disabled={review?.sending} onClick={() => review?.remove(comment.id)}><Icon name="close" /></button>
    </div>
  )
  const form = (place: Place) => review && <CommentForm key={`${place.line}-${place.old}`} place={place} review={review} onClose={() => setWriting(undefined)} />

  return (
    <div className="patch">
      {moved.map((c) => note(c, true))}
      {writing && !isShown(writing) && form(writing)}
      {lines.map(({ kind, text, place }, i) => (
        <Fragment key={i}>
          <div className={`line ${kind}`}>
            {review && place && (
              <button className="comment" title="Comment" aria-label={`Comment on line ${place.line}${place.old ? ', removed' : ''}`} onClick={() => setWriting(place)}><Icon name="add" /></button>
            )}
            <code>{text + '\n'}</code>
          </div>
          {place && here.filter((c) => samePlace(c, place)).map((c) => note(c))}
          {place && writing && samePlace(writing, place) && form(place)}
        </Fragment>
      ))}
    </div>
  )
}

function CommentForm({ place, review, onClose }: { place: Place; review: Review; onClose(): void }) {
  const [text, setText] = useState('')
  const ready = text.trim() !== '' && !review.sending
  const send = async (): Promise<void> => {
    if (ready && await review.send(place, text)) onClose()
  }
  return (
    <form className="note" onSubmit={(e) => { e.preventDefault(); void send() }}>
      <textarea
        autoFocus
        rows={2}
        value={text}
        placeholder={`What should ${review.agent} fix?`}
        aria-label={`Comment on line ${place.line}`}
        onChange={(e) => setText(e.target.value)}
        onKeyDown={(e) => {
          if (e.nativeEvent.isComposing) return
          if (e.key === 'Escape') {
            e.preventDefault() // On a phone it would also close the sheet.
            onClose()
          }
          if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) {
            e.preventDefault()
            void send()
          }
        }}
      />
      <div>
        <button type="button" className="quiet" onClick={onClose}>Cancel</button>
        <button type="button" disabled={!ready} onClick={() => { review.add(place, text); onClose() }}>Add</button>
        <button className="primary" title="⌘Enter" disabled={!ready}>{review.sending ? 'Sending…' : 'Send now'}</button>
      </div>
    </form>
  )
}

/** Sends the comments that are waiting, from all files. */
export function ReviewBar({ review }: { review: Review }) {
  const count = review.comments.length
  if (count === 0) return null
  return (
    <div className="panel-bar review">
      <strong>{count} {count === 1 ? 'comment' : 'comments'}</strong>
      <button className="primary" disabled={review.sending} onClick={() => void review.send()}>{review.sending ? 'Sending…' : `Send to ${review.agent}`}</button>
    </div>
  )
}
