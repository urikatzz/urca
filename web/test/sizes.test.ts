import assert from 'node:assert/strict'
import { test } from 'node:test'
import { patchLines } from '../src/patch.ts'
import { appColumns, DEFAULTS, parseSizes, shares } from '../src/sizes.ts'

test('stored sizes are kept, and odd ones get a usable value', () => {
  const mine = { ...DEFAULTS, list: 400, row: 0.3, listHidden: true, panelOpen: true, tab: 'checks' as const }
  assert.deepEqual(parseSizes(JSON.stringify(mine)), mine)
  for (const odd of [null, '', 'null', '{', '{"list":"wide","tab":"other"}']) assert.deepEqual(parseSizes(odd), DEFAULTS)
  assert.equal(parseSizes('{"list":5}').list, 220)
  assert.equal(parseSizes('{"column":3}').column, 0.8)
})

test('a hidden list and a closed panel leave a small rail', () => {
  assert.equal(appColumns({ ...DEFAULTS, listHidden: true }), '48px minmax(0, 1fr) 48px')
  assert.equal(shares(0.25), 'minmax(0, 25fr) minmax(0, 75fr)')
})

test('a patch shows its changed lines without the header', () => {
  assert.deepEqual(patchLines('diff --git a/x b/x\n--- a/x\n+++ b/x\n@@ -1 +1 @@\n-old\n+new\n'), [
    { kind: 'place', text: '@@ -1 +1 @@' }, { kind: 'minus', text: '-old', number: 1 }, { kind: 'plus', text: '+new', number: 1 },
  ])
  assert.deepEqual(patchLines('similarity index 100%\nrename from a\n').at(-1), { kind: 'same', text: 'rename from a' })
})
