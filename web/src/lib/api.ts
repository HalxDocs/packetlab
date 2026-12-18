import { tracePath } from '../scenarios'
import type { ApiErrorBody, TraceBundle, ValidateResponse } from '../types'

export class ApiError extends Error {
  readonly status: number
  readonly problems: string[]

  constructor(message: string, status = 0, problems: string[] = []) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.problems = problems
  }
}

async function requestJson<T>(path: string, init?: RequestInit): Promise<T> {
  let response: Response
  try {
    response = await fetch(path, init)
  } catch {
    throw new ApiError('could not reach the simulation API; start it with `make serve`')
  }
  if (!response.ok) {
    let body: ApiErrorBody | null = null
    try {
      body = (await response.json()) as ApiErrorBody
    } catch {
      // Ignore non-JSON error bodies.
    }
    throw new ApiError(
      body?.error ?? `simulation API returned HTTP ${response.status}`,
      response.status,
      body?.problems ?? [],
    )
  }
  return (await response.json()) as T
}

/** Load a precomputed trace bundle produced by `packetlab trace`. */
export async function loadTrace(
  id: string,
  signal?: AbortSignal,
): Promise<TraceBundle> {
  const url = new URL(tracePath(id), document.baseURI)
  const response = await fetch(url, { signal })
  if (!response.ok) {
    throw new Error(`could not load ${id} (HTTP ${response.status})`)
  }
  return (await response.json()) as TraceBundle
}

/** Validate a scenario through the HTTP API. */
export async function validateScenario(
  scenario: unknown,
  signal?: AbortSignal,
): Promise<ValidateResponse> {
  return requestJson<ValidateResponse>('/api/validate', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(scenario),
    signal,
  })
}

/** Run a scenario through the HTTP API and return its trace bundle. */
export async function simulateScenario(
  scenario: unknown,
  signal?: AbortSignal,
): Promise<TraceBundle> {
  return requestJson<TraceBundle>('/api/simulate', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(scenario),
    signal,
  })
}
