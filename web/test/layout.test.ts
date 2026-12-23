import assert from 'node:assert/strict'
import { test } from 'node:test'
import { areas, close, fromHash, nearest, NOTHING, open, place, replace, toHash } from '../src/layout.ts'

const one = { columns: [['a']], focus: 0 }
const two = { columns: [['a'], ['b']], focus: 1 }
const four = { columns: [['a', 'b'], ['c', 'd']], focus: 0 }

test('the address keeps the panes', () => {
  assert.deepEqual(fromHash(toHash({ ...four, focus: 2 })), four)
  assert.equal(toHash(NOTHING), '')
  assert.equal(fromHash('#key=abc'), NOTHING)
  assert.equal(fromHash('#/s/'), NOTHING)
})

test('an older address, row by row, still works', () => {
  assert.deepEqual(fromHash('#/s/a,b,c,d').columns, [['a', 'c'], ['b', 'd']])
  assert.deepEqual(fromHash('#/s/a,').columns, [['a']])
})

test('a session opens in the focused pane, and only once', () => {
  assert.deepEqual(open(two, 'c'), { columns: [['a'], ['c']], focus: 1 })
  assert.deepEqual(open(two, 'a'), { ...two, focus: 0 })
})

test('a dragged session goes to each side of a pane', () => {
  assert.deepEqual(place(one, 'b', 0, 'left'), { columns: [['b'], ['a']], focus: 0 })
  assert.deepEqual(place(one, 'b', 0, 'right'), { columns: [['a'], ['b']], focus: 1 })
  assert.deepEqual(place(one, 'b', 0, 'top'), { columns: [['b', 'a']], focus: 0 })
  assert.deepEqual(place(one, 'b', 0, 'bottom'), { columns: [['a', 'b']], focus: 1 })
})

test('a session dragged out of its own pane leaves the next one there', () => {
  assert.deepEqual(place(one, 'a', 0, 'right', 'b'), { columns: [['b'], ['a']], focus: 1 })
  assert.equal(place(one, 'a', 0, 'right'), undefined)
})

test('a session on screen moves, and its old pane closes', () => {
  assert.deepEqual(place(two, 'b', 0, 'bottom'), { columns: [['a', 'b']], focus: 1 })
  assert.deepEqual(place(two, 'a', 1, 'onto'), { columns: [['a']], focus: 0 })
  assert.deepEqual(place(four, 'a', 3, 'onto'), { columns: [['b'], ['c', 'a']], focus: 2 })
})

test('there are at most two columns of two panes', () => {
  assert.equal(place(two, 'c', 0, 'left'), undefined)
  assert.equal(place(four, 'e', 0, 'top'), undefined)
  assert.deepEqual(place(four, 'e', 1, 'onto'), { columns: [['a', 'e'], ['c', 'd']], focus: 1 })
})

test('a drop goes to the nearest side that has room', () => {
  assert.equal(nearest(0.9, 0.5, ['left', 'right', 'top', 'bottom']), 'right')
  assert.equal(nearest(0.9, 0.6, ['top', 'bottom']), 'bottom')
  assert.equal(nearest(0.5, 0.5, []), undefined)
})

test('a pane alone in its column takes the full height', () => {
  assert.deepEqual(areas({ columns: [['a'], ['b', 'c']], focus: 0 }), [
    { gridColumn: 1, gridRow: '1 / -1' }, { gridColumn: 2, gridRow: '1' }, { gridColumn: 2, gridRow: '2' },
  ])
})

test('closing keeps the focus on the same pane', () => {
  assert.deepEqual(close({ columns: [['a', 'b'], ['c']], focus: 2 }, 0), { columns: [['b'], ['c']], focus: 1 })
  assert.deepEqual(close(two, 1), one)
  assert.deepEqual(close(one, 0), NOTHING)
})

test('a stopped session makes room for the next tab, or closes its pane', () => {
  assert.deepEqual(replace(two, 0, 'c'), { columns: [['c'], ['b']], focus: 1 })
  assert.deepEqual(replace(two, 0), { columns: [['b']], focus: 0 })
})
