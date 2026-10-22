// A run (platform-surface.md §5.2, Generating): is it working, and what is it doing — then its
// result, or which of the designed failed states it is in. The answer comes first, in plain words;
// the evidence — commit, times, the engine's own message — one step behind.

import { useEffect, useMemo, useState } from 'react'
import { App, SourceProvider } from '@archdoc/app'
import { hosted } from './hosted'
import { useMutation, useQuery } from '@tanstack/react-query'
import { Link, useNavigate } from '@tanstack/react-router'
import { finished, getRun, requestRun, type Phase, type Run as RunData } from './api'

export function Run({ id }: { id: number }) {
  const run = useQuery({
    queryKey: ['run', id],
    queryFn: () => getRun(id),
    refetchInterval: (q) => (q.state.data && finished(q.state.data.status) ? false : 1000),
  })

  if (run.error) {
    return (
      <main className="page">
        <h1 className="answer">{run.error.message}</h1>
        <p className="lead">
          <Link to="/">Document a repository</Link>
        </p>
      </main>
    )
  }
  if (!run.data) return <main className="page" aria-busy="true" />
  const r = run.data
  if (r.status === 'done' || r.status === 'unchanged') return <Result run={r} />
  if (r.status === 'failed') return <Failed run={r} />
  return <Working run={r} />
}

const doing: Record<Phase, (r: RunData) => string> = {
  resolving: () => 'Finding the latest commit',
  cloning: (r) => `Fetching the code${r.commit ? ` at ${short(r.commit)}` : ''}`,
  generating: () => 'Reading the code and drawing the architecture',
  storing: () => 'Publishing the documentation',
}

function Working({ run: r }: { run: RunData }) {
  const now = useNow()
  const since = r.started_at ?? r.queued_at
  return (
    <main className="page">
      <h1 className="answer">
        {r.status === 'queued' ? `Waiting for a worker to start on ${r.owner}/${r.name}.` : `Documenting ${r.owner}/${r.name}.`}
      </h1>
      <p className="lead working">
        {r.status === 'running' && r.phase ? doing[r.phase](r) : 'In the queue'} · {duration(now - Date.parse(since))} so far
      </p>
      <p className="evidence">You can leave this page: the run goes on, and this address shows it when it is done.</p>
    </main>
  )
}

/**
 * The result: the shared app itself, reading this run's documentation through the hosted adapter —
 * every page, the same as locally and published (decisions, 22 Oct). What a stranger's repository
 * says is sanitised before it is shown, and the page runs under a Content-Security-Policy.
 */
function Result({ run: r }: { run: RunData }) {
  const source = useMemo(() => hosted(r.version ?? r.id), [r.version, r.id])
  return (
    <div className="hosted-app">
      <SourceProvider value={source}>
        <App />
      </SourceProvider>
    </div>
  )
}

function Failed({ run: r }: { run: RunData }) {
  const navigate = useNavigate()
  const again = useMutation({
    mutationFn: () => requestRun(r.repository),
    onSuccess: (id) => navigate({ to: '/runs/$id', params: { id: String(id) } }),
  })
  const repo = `${r.owner}/${r.name}`
  const answer = {
    not_found: `GitHub shows no public repository at ${repo}.`,
    too_big: `${repo} is too big to document here.`,
    timed_out: `${repo} took longer than the time limit, so the run stopped and kept nothing.`,
    stopped: `The run was interrupted partway, and kept nothing.`,
    failed: `The run could not document ${repo}.`,
  }[r.failure ?? 'failed']
  const next = {
    not_found: 'It may not exist, or it may be private. Private repositories come with accounts, which are not here yet.',
    too_big: 'The limits are there to keep runs quick and safe; a repository this size needs larger ones.',
    timed_out: r.phase ? `It was ${doing[r.phase](r).toLowerCase()} when it stopped.` : null,
    stopped: 'Nothing was wrong with the repository: the worker stopped. Asking again starts a new run.',
    failed: null,
  }[r.failure ?? 'failed']
  return (
    <main className="page">
      <h1 className="answer">{answer}</h1>
      {next && <p className="lead">{next}</p>}
      {r.error && <p className="evidence">{r.error}</p>}
      <p className="actions">
        {r.failure !== 'not_found' && r.failure !== 'too_big' && (
          <button onClick={() => again.mutate()} disabled={again.isPending}>
            {again.isPending ? 'Asking…' : 'Try again'}
          </button>
        )}
        <Link to="/">Document another repository</Link>
      </p>
      {again.error && <p className="evidence">{again.error.message}</p>}
    </main>
  )
}

function useNow() {
  const [now, setNow] = useState(Date.now())
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(t)
  }, [])
  return now
}

const short = (sha: string) => sha.slice(0, 7)

function duration(ms: number) {
  const s = Math.max(0, Math.round(ms / 1000))
  return s < 60 ? `${s} s` : `${Math.floor(s / 60)} min ${s % 60} s`
}

function when(iso: string) {
  return new Date(iso).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })
}
