import assert from 'node:assert/strict'
import { test } from 'node:test'
import { isComplete, suggest, type Command } from '../src/suggest.ts'

const COMMANDS: Command[] = [
  { name: 'code-review', hint: '[target]' },
  { name: 'compact' },
  { name: 'effort', hint: '<low|high>', options: [{ name: 'low' }, { name: 'high', description: 'Slow' }] },
  { name: 'unity:effects' },
]
const labels = (draft: string): string[] => suggest(draft, COMMANDS).map((s) => s.label)

test('the start of a name comes before the start of a word in it', () => {
  assert.deepEqual(labels('/eff'), ['/effort', '/unity:effects'])
  assert.deepEqual(labels('/REV'), ['/code-review'])
  assert.deepEqual(labels('/'), ['/code-review', '/compact', '/effort', '/unity:effects'])
})

test('only a message that starts with a command gets suggestions', () => {
  for (const draft of ['', 'eff', 'see /eff', '/Users/me/file', '/compact now', '/eff\n', '/(']) assert.deepEqual(labels(draft), [], draft)
})

test('a chosen command goes on to its values', () => {
  assert.equal(suggest('/eff', COMMANDS)[0]!.text, '/effort ')
  assert.equal(suggest('/comp', COMMANDS)[0]!.text, '/compact')
  assert.deepEqual(labels('/effort '), ['low', 'high'])
  assert.deepEqual(suggest('/effort h', COMMANDS), [{ label: 'high', description: 'Slow', text: '/effort high' }])
})

test('a finished command can be sent', () => {
  assert.equal(isComplete('/compact', suggest('/compact', COMMANDS)), true)
  assert.equal(isComplete('/comp', suggest('/comp', COMMANDS)), false)
})
