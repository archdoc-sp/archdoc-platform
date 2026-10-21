// Start (platform-surface.md §5.1): paste a link, get its documentation. The website's link box
// opens /new?repo=…, which asks at once; anyone arriving without one gets a box of their own.

import { useEffect, useRef, useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { Refused, requestRun } from './api'

export function Start({ repo }: { repo?: string }) {
  const navigate = useNavigate()
  const [link, setLink] = useState(repo ?? '')
  const ask = useMutation({
    mutationFn: requestRun,
    onSuccess: (id) => navigate({ to: '/runs/$id', params: { id: String(id) } }),
  })

  // Arriving with a link asks once, as if it had been pasted here.
  const asked = useRef(false)
  useEffect(() => {
    if (repo && !asked.current) {
      asked.current = true
      ask.mutate(repo)
    }
  }, [repo, ask])

  const refused = ask.error instanceof Refused ? ask.error : null
  return (
    <main className="page">
      <h1 className="answer">Which repository should archdoc read?</h1>
      <p className="lead">Paste a public GitHub repository's link. archdoc reads its code and draws its architecture.</p>
      <form
        className="linkbox"
        onSubmit={(e) => {
          e.preventDefault()
          if (link.trim()) ask.mutate(link.trim())
        }}
      >
        <input
          aria-label="GitHub repository link"
          placeholder="https://github.com/owner/name"
          value={link}
          onChange={(e) => setLink(e.target.value)}
          autoFocus
          spellCheck={false}
        />
        <button type="submit" disabled={ask.isPending || !link.trim()}>
          {ask.isPending ? 'Asking GitHub…' : 'Document it'}
        </button>
      </form>

      {refused?.failure === 'not_github' && (
        <section className="state">
          <h2>That is not a link to a GitHub repository.</h2>
          <p className="evidence">{refused.message}</p>
          <p className="evidence">It should look like https://github.com/immich-app/immich.</p>
        </section>
      )}
      {refused?.failure === 'not_found' && (
        <section className="state">
          <h2>GitHub shows no public repository there.</h2>
          <p className="evidence">It may not exist, or it may be private. Private repositories come with accounts, which are not here yet.</p>
        </section>
      )}
      {ask.error && (!refused || refused.failure === 'unavailable') && (
        <section className="state">
          <h2>The platform could not take the request.</h2>
          <p className="evidence">{ask.error.message}</p>
        </section>
      )}
    </main>
  )
}
