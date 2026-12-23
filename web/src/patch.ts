export type PatchLine = { kind: 'plus' | 'minus' | 'place' | 'same'; text: string }

/** Splits a git patch into lines. The lines about the file itself are left out, unless nothing else is there. */
export function patchLines(patch: string): PatchLine[] {
  const lines = patch.replace(/\n$/, '').split('\n')
  const start = lines.findIndex((line) => line.startsWith('@@'))
  if (start < 0) return lines.filter(Boolean).map((text) => ({ kind: 'same', text })) // Such as a rename or a picture.
  return lines.slice(start).map((text) => ({ kind: kindOf(text), text }))
}

function kindOf(line: string): PatchLine['kind'] {
  if (line.startsWith('@@')) return 'place'
  if (line.startsWith('+')) return 'plus'
  return line.startsWith('-') ? 'minus' : 'same'
}
