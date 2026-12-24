import assert from 'node:assert/strict'
import { test } from 'node:test'
import { describeWhen, NEW_TIMING, readTiming, shortTime, writeTiming } from '../src/when.ts'

test('a rule survives the form', () => {
  for (const when of ['hourly', 'daily 09:00', 'mon,thu 18:30', '*/15 9-17 * * mon-fri', '0 9 1 * *']) {
    assert.equal(writeTiming(readTiming(when)), when)
  }
  assert.equal(writeTiming(readTiming('weekdays 9:05')), 'mon,tue,wed,thu,fri 09:05')
  assert.equal(writeTiming(readTiming('thu,mon 18:30')), 'mon,thu 18:30')
})

test('says when in words', () => {
  assert.deepEqual(
    ['hourly', 'daily 09:00', 'weekdays 09:00', 'mon,tue,wed,thu,fri 09:00', 'mon,thu 18:30', '0 9 1 * *'].map(describeWhen),
    ['Every hour', 'Every day at 09:00', 'Monday to Friday at 09:00', 'Monday to Friday at 09:00', 'Mon, Thu at 18:30', '0 9 1 * *'],
  )
})

test('an unfinished choice is no rule', () => {
  assert.equal(writeTiming({ ...NEW_TIMING, days: [] }), '')
  assert.equal(writeTiming({ ...NEW_TIMING, time: '' }), '')
  assert.equal(writeTiming({ ...NEW_TIMING, every: 'cron', cron: ' ' }), '')
})

test('a time gets a day or a date when it needs one', () => {
  const now = new Date(2026, 11, 24, 12, 0)
  const at = (...d: [number, number, number, number]) => shortTime(new Date(...d).toISOString(), now, 'en-GB')
  assert.equal(at(2026, 11, 24, 9), '09:00')
  assert.equal(at(2026, 11, 25, 9), 'Fri 09:00')
  assert.equal(at(2027, 0, 1, 9), '1 Jan 09:00')
})
