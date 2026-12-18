import { describe, expect, it } from 'vitest'
import { isScenarioFile, scenarioFilename } from './scenario'

describe('isScenarioFile', () => {
  it('accepts a scenario', () => {
    expect(isScenarioFile({ schemaVersion: '1.0', id: 'x', nodes: [], links: [] })).toBe(true)
  })

  it('rejects non-scenarios', () => {
    expect(isScenarioFile({ id: 'x' })).toBe(false)
    expect(isScenarioFile(null)).toBe(false)
  })
})

describe('scenarioFilename', () => {
  it('uses the scenario id when present', () => {
    expect(scenarioFilename({ id: 'direct-link' })).toBe('direct-link.json')
  })

  it('falls back to scenario', () => {
    expect(scenarioFilename(undefined)).toBe('scenario.json')
  })
})
