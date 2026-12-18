import { useState } from 'react'
import { ApiError, simulateScenario, validateScenario } from '../lib/api'
import { formatJSON, parseJSON } from '../lib/json'
import { downloadText } from '../lib/download'
import { scenarioFilename } from '../lib/scenario'
import { EditorModal } from './EditorModal'
import { EditorProblems } from './EditorProblems'
import { EditorToolbar } from './EditorToolbar'
import type { TraceBundle } from '../types'

interface Props {
  initial: unknown
  onRun: (bundle: TraceBundle) => void
  onClose: () => void
}

type Busy = 'validate' | 'run' | null

export function ScenarioEditor({ initial, onRun, onClose }: Props) {
  const [text, setText] = useState(() => formatJSON(initial))
  const [error, setError] = useState<string | null>(null)
  const [problems, setProblems] = useState<string[]>([])
  const [status, setStatus] = useState<string | null>(null)
  const [busy, setBusy] = useState<Busy>(null)

  const parse = (): unknown | null => {
    const result = parseJSON(text)
    if (!result.ok) {
      setError(`Invalid JSON: ${result.error}`)
      setProblems([])
      return null
    }
    setError(null)
    setProblems([])
    return result.value
  }

  const validate = async () => {
    const scenario = parse()
    if (scenario === null) {
      return
    }
    setBusy('validate')
    setError(null)
    setProblems([])
    setStatus(null)
    try {
      const result = await validateScenario(scenario)
      setStatus(`Valid scenario: ${result.nodes} nodes, ${result.links} links, ${result.actions} action(s).`)
    } catch (cause) {
      if (cause instanceof ApiError) {
        setError(cause.message)
        setProblems(cause.problems)
      } else {
        setError(cause instanceof Error ? cause.message : String(cause))
      }
    } finally {
      setBusy(null)
    }
  }

  const run = async () => {
    const scenario = parse()
    if (scenario === null) {
      return
    }
    setBusy('run')
    setError(null)
    setProblems([])
    setStatus(null)
    try {
      const bundle = await simulateScenario(scenario)
      onRun(bundle)
      onClose()
    } catch (cause) {
      if (cause instanceof ApiError) {
        setError(cause.message)
        setProblems(cause.problems)
      } else {
        setError(cause instanceof Error ? cause.message : String(cause))
      }
    } finally {
      setBusy(null)
    }
  }

  const format = () => {
    const scenario = parse()
    if (scenario === null) {
      return
    }
    setText(formatJSON(scenario))
  }

  const reset = () => {
    setText(formatJSON(initial))
    setError(null)
    setProblems([])
    setStatus(null)
  }

  const download = () => {
    const scenario = parse()
    if (scenario === null) {
      return
    }
    downloadText(scenarioFilename(scenario), formatJSON(scenario))
  }

  return (
    <EditorModal
      title="Build an experiment"
      subtitle="Edit the scenario JSON, validate it, then run the engine."
      onClose={onClose}
      footer={<EditorToolbar busy={busy} onFormat={format} onValidate={validate} onRun={run} onReset={reset} onDownload={download} />}
    >
      <p className="editor-hint">
        Ctrl/Cmd + Enter runs the simulation. The schema is version 1.0; unknown
        fields are rejected.
      </p>
      <textarea
        className="editor-textarea"
        value={text}
        onChange={(event) => setText(event.target.value)}
        onKeyDown={(event) => {
          if (event.key === 'Enter' && (event.ctrlKey || event.metaKey)) {
            event.preventDefault()
            void run()
          }
        }}
        spellCheck={false}
        aria-label="Scenario JSON"
      />
      <EditorProblems error={error} problems={problems} />
      {status ? <div className="editor-status">{status}</div> : null}
    </EditorModal>
  )
}
