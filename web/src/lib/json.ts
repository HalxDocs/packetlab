export type JsonParseResult = { ok: true; value: unknown } | { ok: false; error: string }

export function parseJSON(text: string): JsonParseResult {
  try {
    return { ok: true, value: JSON.parse(text) }
  } catch (cause) {
    return { ok: false, error: cause instanceof Error ? cause.message : String(cause) }
  }
}

export function formatJSON(value: unknown): string {
  return JSON.stringify(value, null, 2) ?? ''
}
