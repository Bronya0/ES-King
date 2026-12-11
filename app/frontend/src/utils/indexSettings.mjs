const isObject = value => value !== null && typeof value === 'object' && !Array.isArray(value)

function flattenSettings(settings) {
  if (!isObject(settings)) throw new TypeError('Settings must be a JSON object')
  const entries = new Map()
  const visit = (object, prefix = '') => {
    for (const [key, value] of Object.entries(object)) {
      if (!key.trim()) throw new TypeError('Setting name must not be empty')
      const path = prefix + key
      if (isObject(value)) {
        visit(value, path + '.')
      } else {
        const name = path.startsWith('index.') ? path : 'index.' + path
        if (entries.has(name)) throw new TypeError(`Duplicate setting: ${name}`)
        const validValue = item => item === null || typeof item === 'string' ||
            typeof item === 'boolean' || Number.isFinite(item)
        if (!(Array.isArray(value) ? value.every(validValue) : validValue(value))) {
          throw new TypeError(`Invalid value for setting: ${name}`)
        }
        entries.set(name, value)
      }
    }
  }
  visit(settings)
  return entries
}

// Only explicit changes go to _settings. Removing a key is not a reset; null is.
export function buildIndexSettingsPatch(baseline, editedJSON) {
  const original = flattenSettings(baseline)
  const draft = flattenSettings(JSON.parse(editedJSON))
  return Object.fromEntries(Array.from(draft).filter(([key, value]) =>
    JSON.stringify(value) !== JSON.stringify(original.get(key))))
}
