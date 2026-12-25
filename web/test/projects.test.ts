import assert from 'node:assert/strict'
import { test } from 'node:test'
import type { Project, Session } from '../src/api.ts'
import { group } from '../src/projects.ts'

const project = (name: string, lastRun?: string): Project => ({ name, path: `/code/${name}`, git: true, lastRun })
const session = (name: string, startedAt: string): Session =>
  ({ name: startedAt, harness: 'claude', project: `/code/${name}`, worktree: '', startedAt, ended: false, title: '', working: false })
const names = (...args: Parameters<typeof group>): string[] => group(...args).map((g) => g.name)

test('the project used last comes first', () => {
  const projects = [project('a', '2026-12-20T10:00:00Z'), project('b'), project('c', '2026-12-24T10:00:00Z')]
  assert.deepEqual(names(projects, []), ['c', 'a', 'b'])
  assert.deepEqual(names(projects, [session('b', '2026-12-25T10:00:00Z'), session('b', '2026-12-01T10:00:00Z')]), ['b', 'c', 'a'])
})

test('times from different time zones are compared as moments', () => {
  assert.deepEqual(names([project('early', '2026-10-25T01:50:00+03:00'), project('late', '2026-10-25T01:10:00+02:00')], []), ['late', 'early'])
})

test('projects never used keep their order', () => {
  assert.deepEqual(names([project('z'), project('a'), project('m')], []), ['z', 'a', 'm'])
})

test('a project off the list shows while its sessions run', () => {
  assert.deepEqual(names([project('a')], [session('gone', '2026-12-25T10:00:00Z')]), ['gone', 'a'])
})
