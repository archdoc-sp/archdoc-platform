// A run (platform-surface.md §5.2, Generating): is it working, and what is it doing — then its
// result, or which of the designed failed states it is in. The answer comes first, in plain words;
// the evidence — commit, times, the engine's own message — one step behind.

import { useEffect, useState } from 'react'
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

function Result({ run: r }: { run: RunData }) {
  return (
    <main className="page result">
      <header className="result-head">
        <h1 className="answer">
          {r.status === 'done'
            ? `${r.owner}/${r.name} is documented.`
            : `${r.owner}/${r.name}'s architecture has not changed since its last version.`}
        </h1>
        <p className="evidence">
          {r.status === 'done' ? (
            <>
              From commit <code>{r.commit && short(r.commit)}</code>
              {r.finished_at && <> · {when(r.finished_at)}</>}
              {r.started_at && r.finished_at && <> · took {duration(Date.parse(r.finished_at) - Date.parse(r.started_at))}</>}
            </>
          ) : (
            <>
              The documentation below is from commit <code>{r.version_commit && short(r.version_commit)}</code>
              {r.version_finished_at && <>, {when(r.version_finished_at)}</>}; checked again at{' '}
              <code>{r.commit && short(r.commit)}</code>
            </>
          )}
          {' · '}
          <a href={r.repository} target="_blank" rel="noreferrer">
            the repository
          </a>
        </p>
        {r.site && (
          <p className="lead">
            <a href={r.site} target="_blank" rel="noreferrer">
              Open the documentation in its own tab
            </a>
          </p>
        )}
      </header>
      {/*
        The site is a stranger's repository, served from its own origin (SITES_URL), never this one.
        allow-same-origin keeps that origin — not this app's — so the site can read its own data;
        without allow-top-navigation it cannot take this page elsewhere.
      */}
      {r.site && (
        <iframe
          className="site"
          src={r.site}
          title={`${r.owner}/${r.name}'s documentation`}
          sandbox="allow-scripts allow-same-origin allow-popups allow-popups-to-escape-sandbox"
          referrerPolicy="no-referrer"
        />
      )}
    </main>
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
