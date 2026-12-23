import assert from 'node:assert/strict'
import { test } from 'node:test'
import { close, fromHash, MOST_PANES, NOTHING, open, replace, split, toHash } from '../src/layout.ts'

test('the address keeps the panes', () => {
  assert.deepEqual(fromHash(toHash({ panes: ['a', '', 'b'], focus: 2 })), { panes: ['a', '', 'b'], focus: 0 })
  assert.equal(toHash(NOTHING), '')
  assert.deepEqual(fromHash('#key=abc'), NOTHING)
})

test('a session opens in the focused pane, and only once', () => {
  const two = { panes: ['a', 'b'], focus: 1 }
  assert.deepEqual(open(two, 'c'), { panes: ['a', 'c'], focus: 1 })
  assert.deepEqual(open(two, 'a'), { panes: ['a', 'b'], focus: 0 })
})

test('splitting adds one empty pane at a time, up to the limit', () => {
  const once = split({ panes: ['a'], focus: 0 })
  assert.deepEqual(once, { panes: ['a', ''], focus: 1 })
  assert.deepEqual(split({ ...once, focus: 0 }), once)
  const full = { panes: Array.from({ length: MOST_PANES }, (_, i) => `s${i}`), focus: 0 }
  assert.deepEqual(split(full), full)
})

test('closing keeps the focus on the same pane', () => {
  assert.deepEqual(close({ panes: ['a', 'b', 'c'], focus: 2 }, 0), { panes: ['b', 'c'], focus: 1 })
  assert.deepEqual(close({ panes: ['a', 'b'], focus: 1 }, 1), { panes: ['a'], focus: 0 })
  assert.deepEqual(close({ panes: ['a'], focus: 0 }, 0), NOTHING)
})

test('a stopped session makes room for the next tab, or closes its pane', () => {
  assert.deepEqual(replace({ panes: ['a', 'b'], focus: 1 }, 0, 'c'), { panes: ['c', 'b'], focus: 1 })
  assert.deepEqual(replace({ panes: ['a', 'b'], focus: 1 }, 0), { panes: ['b'], focus: 0 })
})
