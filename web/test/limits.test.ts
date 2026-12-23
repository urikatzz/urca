import assert from 'node:assert/strict'
import { test } from 'node:test'
import { left, level, resetTime, windowName } from '../src/limits.ts'

test('shows what is left, not what is used', () => {
  assert.equal(left({ minutes: 300, usedPercent: 70.2 }), 30)
  assert.equal(left({ minutes: 300, usedPercent: 104 }), 0)
  assert.deepEqual([31, 30, 10].map(level), ['plenty', 'low', 'out'])
})

test('names a window by its length', () => {
  assert.deepEqual([300, 10080, 45].map((minutes) => windowName({ minutes, usedPercent: 0 })), ['5h', '7d', '45m'])
  assert.equal(windowName({ minutes: 10080, model: 'Opus', usedPercent: 0 }), '7d Opus')
})

test('adds the day when the reset is not today', () => {
  const now = new Date(2026, 11, 23, 19, 0)
  const at = (d: Date) => resetTime({ minutes: 1, usedPercent: 0, resetsAt: d.toISOString() }, now, 'en-GB')
  assert.equal(at(new Date(2026, 11, 23, 23, 42)), '23:42')
  assert.equal(at(new Date(2026, 11, 27, 0, 12)), 'Sun 00:12')
  assert.equal(at(new Date(2026, 11, 23, 18, 0)), '')
  assert.equal(resetTime({ minutes: 1, usedPercent: 0 }, now), '')
})
