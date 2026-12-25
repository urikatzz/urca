import assert from 'node:assert/strict'
import { test } from 'node:test'
import { extensionOf } from '../src/fileName.ts'

test('the kind comes from the end of the name', () => {
  assert.equal(extensionOf('My report.v2.pdf'), 'PDF')
  assert.equal(extensionOf('Voice 001.m4a'), 'M4A')
  for (const name of ['Makefile', '.env', 'ends with.', 'Dr. Who and me', '']) assert.equal(extensionOf(name), '', name)
})
