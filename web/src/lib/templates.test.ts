import { describe, expect, it } from 'vitest'
import { TEMPLATES, templateByID } from './templates'

describe('templates', () => {
  it('has at least one template', () => {
    expect(TEMPLATES.length).toBeGreaterThan(0)
  })

  it('finds by id', () => {
    expect(templateByID('direct-link')).toBeDefined()
    expect(templateByID('missing')).toBeUndefined()
  })
})
