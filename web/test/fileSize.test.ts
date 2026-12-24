import assert from 'node:assert/strict'
import test from 'node:test'
import { fileSize } from '../src/fileSize.ts'

test('a file size is short', () => {
  const sizes = { 0: '0 bytes', 999: '999 bytes', 1000: '1 KB', 999_400: '999 KB', 999_600: '1.0 MB', 2_340_000: '2.3 MB', 9_960_000: '10 MB', 30_000_000: '30 MB' }
  for (const [bytes, text] of Object.entries(sizes)) assert.equal(fileSize(Number(bytes)), text)
})
