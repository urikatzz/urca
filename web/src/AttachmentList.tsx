import { extensionOf } from './fileName'
import { Icon } from './Icon'
import type { Attachments } from './useAttachments'

/** What goes with the next message: a picture as itself, and another file by its name. */
export function AttachmentList({ list, remove }: Pick<Attachments, 'list' | 'remove'>) {
  if (list.length === 0) return null
  return (
    <ul className="attachments" aria-label="Files to send">
      {list.map((a) => (
        <li key={a.id} className={`${a.isPicture ? 'picture' : 'file'}${a.name ? '' : ' uploading'}`}>
          {a.isPicture
            ? a.thumbnail && <img src={a.thumbnail} alt={a.label} />
            : <><b title={a.label}>{a.label}</b><small>{extensionOf(a.label) || 'File'}</small></>}
          {!a.name && <span role="status" aria-label="Uploading" />}
          {/* Keep the focus where it is, so the phone keyboard stays as it was. */}
          <button aria-label={`Remove ${a.label}`} onPointerDown={(e) => e.preventDefault()} onClick={() => remove([a.id])}><Icon name="close" /></button>
        </li>
      ))}
    </ul>
  )
}
