import assert from 'node:assert/strict'
import test from 'node:test'
import {buildIndexSettingsPatch} from '../src/utils/indexSettings.mjs'

test('changing replicas omits unchanged static settings', () => {
  const baseline = {index: {number_of_shards: '2', number_of_replicas: '1', uuid: 'read-only',
    version: {created: '7172799'}}}
  const draft = {index: {...baseline.index, number_of_replicas: 0}}
  assert.deepEqual(buildIndexSettingsPatch(baseline, JSON.stringify(draft)), {'index.number_of_replicas': 0})
})

test('nested and flat settings compare by name, not nesting or key order', () => {
  const baseline = {index: {allocation: {require: {zone: 'a'}}, number_of_replicas: '0'}}
  const draft = {'index.number_of_replicas': '0', 'allocation.require.zone': 'a'}
  assert.deepEqual(buildIndexSettingsPatch(baseline, JSON.stringify(draft)), {})
})

test('omitted settings stay unchanged; explicit null and arrays are kept', () => {
  const baseline = {index: {refresh_interval: '5s', number_of_replicas: '0', blocks: {write: 'true'}}}
  const draft = {index: {refresh_interval: null, blocks: {write: false}, routing: {allocation: {include: {zone: ['a', 'b']}}}}}
  assert.deepEqual(buildIndexSettingsPatch(baseline, JSON.stringify(draft)), {
    'index.refresh_interval': null, 'index.blocks.write': false, 'index.routing.allocation.include.zone': ['a', 'b'],
  })
})

test('rejects non-objects, conflicting paths and unrepresentable numbers', () => {
  for (const draft of ['null', '[]', '1', 'invalid JSON',
    '{"index.number_of_replicas":2,"index":{"number_of_replicas":0}}', '{"number_of_replicas":1e400}']) {
    assert.throws(() => buildIndexSettingsPatch({}, draft), draft)
  }
})
