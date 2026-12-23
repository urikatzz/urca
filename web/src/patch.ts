export type PatchLine = { kind: 'plus' | 'minus' | 'place' | 'same'; text: string; /** In the new file, or in the old one for a removed line. */ number?: number }

/** Splits a git patch into lines. The lines about the file itself are left out, unless nothing else is there. */
export function patchLines(patch: string): PatchLine[] {
  const lines = patch.replace(/\n$/, '').split('\n')
  const start = lines.findIndex((line) => line.startsWith('@@'))
  if (start < 0) return lines.filter(Boolean).map((text) => ({ kind: 'same', text })) // Such as a rename or a picture.
  let before = NaN
  let after = NaN
  return lines.slice(start).map((text) => {
    const kind = kindOf(text)
    if (kind === 'place') {
      // A merge conflict has more than two sides and does not match, so it gets no numbers.
      const found = /^@@ -(\d+)(?:,\d+)? \+(\d+)/.exec(text)
      before = Number(found?.[1] ?? NaN)
      after = Number(found?.[2] ?? NaN)
      return { kind, text }
    }
    if (text.startsWith('\\')) return { kind, text } // "No newline at end of file"
    const number = kind === 'minus' ? before : after
    if (kind !== 'plus') before++
    if (kind !== 'minus') after++
    return Number.isNaN(number) ? { kind, text } : { kind, text, number }
  })
}

function kindOf(line: string): PatchLine['kind'] {
  if (line.startsWith('@@')) return 'place'
  if (line.startsWith('+')) return 'plus'
  return line.startsWith('-') ? 'minus' : 'same'
}
