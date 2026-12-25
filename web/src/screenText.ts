/** The part of an xterm.js buffer that is needed to read its text. */
type Lines = {
  length: number
  getLine(row: number): { isWrapped: boolean; translateToString(trimRight?: boolean): string } | undefined
}

/** Everything in a terminal, split around the line that the owner pressed. */
export type ScreenText = { before: string; line: string; after: string }

/** Reads the text, with the lines that were only broken to fit the screen in one piece again. */
export function screenText(buffer: Lines, pressedRow: number): ScreenText {
  const lines: string[] = []
  let pressed = 0
  for (let row = 0; row < buffer.length; row++) {
    const line = buffer.getLine(row)
    if (!line) break
    // The spaces at the end of a broken line are part of the text.
    const text = line.translateToString(!buffer.getLine(row + 1)?.isWrapped)
    if (line.isWrapped && lines.length > 0) lines[lines.length - 1] += text
    else lines.push(text)
    if (row <= pressedRow) pressed = lines.length - 1
  }
  while (lines.length > 0 && !lines.at(-1)!.trim()) lines.pop()
  pressed = Math.min(pressed, Math.max(0, lines.length - 1))
  const end = pressed < lines.length - 1 ? '\n' : ''
  return {
    before: lines.slice(0, pressed).map((line) => `${line}\n`).join(''),
    line: (lines[pressed] ?? '') + end,
    after: lines.slice(pressed + 1).join('\n'),
  }
}
