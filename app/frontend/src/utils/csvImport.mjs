export class CsvImportError extends Error {
  constructor(key, params = {}) {
    super(key)
    this.name = 'CsvImportError'
    this.key = key
    this.params = params
  }
}

// Keep field values as strings; IDs, leading zeros and whitespace are data.
export function parseCsvDocuments(input) {
  const text = input.replace(/^\uFEFF/, '')
  const rows = []
  let row = []
  let field = ''
  let state = 'unquoted'

  const finishField = () => {
    row.push(field)
    field = ''
    state = 'unquoted'
  }
  const finishRow = () => {
    // Skip blank lines, not records that explicitly contain empty fields.
    if (row.length || field || state === 'closed') {
      finishField()
      rows.push(row)
      row = []
    }
  }
  const invalidQuotes = () => new CsvImportError('csvInvalidQuotes', {row: rows.length + 1})

  for (let i = 0; i < text.length; i++) {
    const ch = text[i]
    if (state === 'quoted') {
      if (ch !== '"') {
        field += ch
      } else if (text[i + 1] === '"') {
        field += '"'
        i++
      } else {
        state = 'closed'
      }
    } else if (ch === ',') {
      finishField()
    } else if (ch === '\n' || ch === '\r') {
      if (ch === '\r' && text[i + 1] === '\n') i++
      finishRow()
    } else if (state === 'closed') {
      throw invalidQuotes()
    } else if (ch === '"') {
      if (field) throw invalidQuotes()
      state = 'quoted'
    } else {
      field += ch
    }
  }
  if (state === 'quoted') throw invalidQuotes()
  finishRow()

  if (rows.length < 2) throw new CsvImportError('csvNeedHeader')
  const headers = rows[0].map(header => header.trim())
  if (headers.includes('') || new Set(headers).size !== headers.length) {
    throw new CsvImportError('csvInvalidHeader')
  }
  return rows.slice(1).map((fields, i) => {
    if (fields.length !== headers.length) {
      throw new CsvImportError('csvColumnCount', {row: i + 2, expected: headers.length, actual: fields.length})
    }
    return Object.fromEntries(headers.map((header, col) => [header, fields[col]]))
  })
}
