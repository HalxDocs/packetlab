interface Props {
  error?: string | null
  problems?: string[]
}

export function EditorProblems({ error, problems }: Props) {
  if (!error && (!problems || problems.length === 0)) {
    return null
  }
  return (
    <div className="editor-error">
      {error ? <strong>{error}</strong> : null}
      {problems && problems.length > 0 ? (
        <ul>
          {problems.map((problem) => (
            <li key={problem}>{problem}</li>
          ))}
        </ul>
      ) : null}
    </div>
  )
}
