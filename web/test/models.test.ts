import assert from 'node:assert/strict'
import { test } from 'node:test'
import { byProvider, effortsOf, matching, shortName, type Model } from '../src/models.ts'

const model = (id: string, name = id, efforts: string[] | null = null): Model => ({ id, name, efforts })
const sol = model('gpt-6.1-sol', 'GPT-6.1-Sol', ['low', 'high'])
const kimi = model('openrouter/moonshotai/kimi', 'Kimi')
const pickle = model('opencode/big-pickle')

test('a search needs every word, in any order', () => {
  assert.deepEqual(matching([sol, kimi, pickle], 'kimi OPENROUTER'), [kimi])
  assert.deepEqual(matching([sol, kimi], ' '), [sol, kimi])
  assert.deepEqual(matching([sol], 'opus'), [])
})

test('models are grouped by the provider in their id', () => {
  assert.deepEqual(byProvider([sol, kimi, pickle, kimi]), [['', [sol]], ['openrouter/moonshotai', [kimi, kimi]], ['opencode', [pickle]]])
  assert.deepEqual([sol, kimi, pickle].map(shortName), ['GPT-6.1-Sol', 'Kimi', 'big-pickle'])
})

test('efforts follow the model when they are known', () => {
  const all = ['low', 'high', 'persistent']
  assert.deepEqual(effortsOf([sol], 'gpt-6.1-sol', all), ['low', 'high'])
  assert.deepEqual(effortsOf([sol, kimi], kimi.id, all), all)
  assert.deepEqual(effortsOf([sol], undefined, all), all)
  assert.deepEqual(effortsOf([model('x', 'x', [])], 'x', all), [])
})
