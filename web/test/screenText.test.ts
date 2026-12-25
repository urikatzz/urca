import assert from 'node:assert/strict'
import { test } from 'node:test'
import { screenText } from '../src/screenText.ts'

/** A screen of 6 columns. A row that starts with > goes on with the row above. */
const screen = (...rows: string[]) => ({
  length: rows.length,
  getLine: (row: number) => {
    if (rows[row] === undefined) return undefined
    const text = rows[row].replace('>', '')
    return { isWrapped: rows[row].startsWith('>'), translateToString: (trim?: boolean) => (trim ? text.trimEnd() : text.padEnd(6)) }
  },
})

test('the text is split around the pressed line', () => {
  assert.deepEqual(screenText(screen('one', 'two', 'three'), 1), { before: 'one\n', line: 'two\n', after: 'three' })
  assert.deepEqual(screenText(screen('one', '', 'three'), 2), { before: 'one\n\n', line: 'three', after: '' })
})

test('a line that was broken to fit is one line again', () => {
  const rows = screen('a', 'git ', '>commit', '> -m', 'b')
  for (const row of [1, 2, 3]) assert.deepEqual(screenText(rows, row), { before: 'a\n', line: 'git   commit -m\n', after: 'b' })
})

test('the empty end of the screen is left out', () => {
  assert.deepEqual(screenText(screen('one', 'two', '', '  '), 3), { before: 'one\n', line: 'two', after: '' })
  assert.deepEqual(screenText(screen('', ''), 1), { before: '', line: '', after: '' })
})
