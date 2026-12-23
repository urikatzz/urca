import assert from 'node:assert/strict'
import { test } from 'node:test'
import { patchLines } from '../src/patch.ts'
import { parseComments, reviewMessage } from '../src/review.ts'

test('each line has its number in the new file, or in the old one when it was removed', () => {
  const patch = '--- a/x\n+++ b/x\n@@ -5,3 +7,3 @@ f()\n same\n-old\n+new\n+more\n\\ No newline at end of file\n@@ -20 +30 @@\n-a\n+b\n'
  assert.deepEqual(patchLines(patch).map((l) => l.number), [undefined, 7, 6, 8, 9, undefined, undefined, 20, 30])
})

test('a merge conflict has no numbers', () => {
  assert.deepEqual(patchLines('@@@ -1,2 -1,2 +1,3 @@@\n  a\n++b\n').map((l) => l.number), [undefined, undefined, undefined])
})

const comment = { id: '1', path: 'src/a.ts', line: 7, old: false, code: '  const a = 1', text: 'Use b.\nNot a.' }

test('the message names the place and quotes the line', () => {
  assert.equal(reviewMessage([comment]), 'Please fix this review comment on the current changes:\n\n1. src/a.ts, line 7\n   > const a = 1\n   Use b.\n   Not a.')
  assert.match(reviewMessage([comment, { ...comment, old: true, code: '' }]), /these review comments[^]*2\. src\/a\.ts, line 7 of the old version \(removed\)\n   Use b\./)
})

test('code cannot press keys in the terminal', () => {
  assert.doesNotMatch(reviewMessage([{ ...comment, code: 'a\x1b[201~\rb\x03' }]), /[\x1b\r\x03]/)
})

test('stored comments are kept, and odd ones are left out', () => {
  assert.deepEqual(parseComments(JSON.stringify([comment, { id: 1 }, null])), [comment])
  assert.deepEqual(parseComments('{'), [])
})
