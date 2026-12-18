import { describe, expect, it } from 'vitest'
import { formatJSON, parseJSON } from './json'

describe('parseJSON', () => {
  it('parses valid JSON', () => {
    const result = parseJSON('{"a":1}')
    expect(result.ok).toBe(true)
    if (result.ok) {
      expect(result.value).toEqual({ a: 1 })
    }
  })

  it('reports invalid JSON', () => {
    const result = parseJSON('{')
    expect(result.ok).toBe(false)
    if (!result.ok) {
      expect(result.error).toContain('JSON')
    }
  })
})

describe('formatJSON', () => {
  it('indents objects', () => {
    expect(formatJSON({ a: 1 })).toBe('{\n  "a": 1\n}')
  })
})
