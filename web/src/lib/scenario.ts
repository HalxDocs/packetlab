import type { ScenarioFile } from '../types'

export function isScenarioFile(value: unknown): value is ScenarioFile {
  if (typeof value !== 'object' || value === null) {
    return false
  }
  const candidate = value as Record<string, unknown>
  return (
    typeof candidate.schemaVersion === 'string' &&
    typeof candidate.id === 'string' &&
    Array.isArray(candidate.nodes) &&
    Array.isArray(candidate.links)
  )
}

export function scenarioFilename(scenario: unknown): string {
  const candidate = scenario as { id?: string } | null
  return `${candidate?.id ?? 'scenario'}.json`
}
