interface Props {
  busy: 'validate' | 'run' | null
  onFormat: () => void
  onValidate: () => void
  onRun: () => void
  onReset: () => void
  onDownload: () => void
}

export function EditorToolbar({
  busy,
  onFormat,
  onValidate,
  onRun,
  onReset,
  onDownload,
}: Props) {
  return (
    <div className="editor-toolbar">
      <button type="button" className="btn" onClick={onFormat} disabled={busy !== null}>
        Format
      </button>
      <button
        type="button"
        className="btn"
        onClick={onValidate}
        disabled={busy !== null}
      >
        {busy === 'validate' ? 'Validating…' : 'Validate'}
      </button>
      <button
        type="button"
        className="btn btn--primary"
        onClick={onRun}
        disabled={busy !== null}
      >
        {busy === 'run' ? 'Running…' : 'Run simulation'}
      </button>
      <button type="button" className="btn" onClick={onReset} disabled={busy !== null}>
        Reset
      </button>
      <button type="button" className="btn" onClick={onDownload} disabled={busy !== null}>
        Download
      </button>
    </div>
  )
}
