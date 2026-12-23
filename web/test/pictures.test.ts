import assert from 'node:assert/strict'
import { test } from 'node:test'
import { fitInside } from '../src/pictures.ts'

test('a large picture gets smaller and a small one stays', () => {
  assert.deepEqual(fitInside(4000, 3000, 2000), { width: 2000, height: 1500 })
  assert.deepEqual(fitInside(1080, 2340, 2576), { width: 1080, height: 2340 })
  assert.deepEqual(fitInside(9000, 1, 100), { width: 100, height: 1 })
})
