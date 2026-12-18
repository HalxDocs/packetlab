import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiError, simulateScenario, validateScenario } from './api'
import type { TraceBundle, ValidateResponse } from '../types'

function jsonResponse(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

describe('simulateScenario', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('returns the bundle', async () => {
    const bundle = { schemaVersion: '1.0', scenario: {}, topology: { nodes: [], links: [] }, records: [], result: {} } as unknown as TraceBundle
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(bundle)))
    const result = await simulateScenario({ id: 'x' })
    expect(result).toEqual(bundle)
  })

  it('throws ApiError with problems', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse({ error: 'bad', problems: ['x'] }, 422)))
    await expect(simulateScenario({ id: 'x' })).rejects.toBeInstanceOf(ApiError)
  })
})

describe('validateScenario', () => {
  it('returns the response', async () => {
    const response: ValidateResponse = { ok: true, scenario: 's', nodes: 1, links: 0, actions: 0 }
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(response)))
    const result = await validateScenario({})
    expect(result).toEqual(response)
  })
})
