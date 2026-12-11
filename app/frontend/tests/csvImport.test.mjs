import assert from 'node:assert/strict'
import test from 'node:test'
import {parseCsvDocuments} from '../src/utils/csvImport.mjs'

test('preserves quotes, commas, newlines, empty records and literal values', () => {
  const csv = '\uFEFFname,note,id\r\n" Alice ","line 1, ""quoted""\r\nline 2",0007\r\n\r\n,,\r\nBob, note ,9007199254740993 '
  assert.deepEqual(parseCsvDocuments(csv), [
    {name: ' Alice ', note: 'line 1, "quoted"\r\nline 2', id: '0007'},
    {name: '', note: '', id: ''},
    {name: 'Bob', note: ' note ', id: '9007199254740993 '},
  ])
  assert.deepEqual(parseCsvDocuments('name\n""\n'), [{name: ''}])
})

test('keeps special object property names as fields', () => {
  assert.deepEqual(parseCsvDocuments('__proto__,constructor\na,b'), [
    {['__proto__']: 'a', constructor: 'b'},
  ])
})

test('rejects malformed quotes', () => {
  for (const value of ['"unclosed', 'a"b"', '"closed"suffix']) {
    assert.throws(() => parseCsvDocuments(`field\n${value}`), {
      name: 'CsvImportError', key: 'csvInvalidQuotes', params: {row: 2},
    })
  }
})

test('rejects blank and duplicate headers and header-only input', () => {
  assert.throws(() => parseCsvDocuments('name, name\nAlice,Bob'), {key: 'csvInvalidHeader'})
  assert.throws(() => parseCsvDocuments('name,\nAlice,Bob'), {key: 'csvInvalidHeader'})
  assert.throws(() => parseCsvDocuments('name,id\n\n'), {key: 'csvNeedHeader'})
})

test('rejects records with too few or too many fields', () => {
  for (const [record, actual] of [['one', 1], ['one,two,three', 3]]) {
    assert.throws(() => parseCsvDocuments(`key,value\n"a\nb",c\n${record}`), {
      key: 'csvColumnCount', params: {row: 3, expected: 2, actual},
    })
  }
})
