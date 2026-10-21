// The platform's API, as this app uses it: ask for a repository, follow a run.

export type Status = 'queued' | 'running' | 'done' | 'unchanged' | 'failed'
export type Phase = 'resolving' | 'cloning' | 'generating' | 'storing'
export type Failure = 'not_found' | 'too_big' | 'timed_out' | 'stopped' | 'failed'

export interface Run {
  id: number
  owner: string
  name: string
  repository: string
  status: Status
  phase: Phase | null
  failure: Failure | null
  error: string | null
  commit: string | null
  queued_at: string
  started_at: string | null
  finished_at: string | null
  version: number | null
  // The version's own commit and time: this run's for a new version, an earlier one's when unchanged.
  version_commit: string | null
  version_finished_at: string | null
  // The site's address, on its own origin, once the run is a version.
  site?: string
}

export const finished = (s: Status) => s === 'done' || s === 'unchanged' || s === 'failed'

// Refused is a request the API turned down, with the reason as a kind and in plain words.
export class Refused extends Error {
  constructor(
    message: string,
    readonly failure: 'not_github' | 'not_found' | 'unavailable',
  ) {
    super(message)
  }
}

export async function requestRun(url: string): Promise<number> {
  const res = await fetch('/api/runs', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ url }),
  })
  const body = await res.json().catch(() => ({}))
  if (!res.ok) {
    const failure = body.failure === 'not_github' || body.failure === 'not_found' ? body.failure : 'unavailable'
    throw new Refused(body.error ?? `The platform answered ${res.status}.`, failure)
  }
  return body.id
}

export async function getRun(id: number): Promise<Run> {
  const res = await fetch(`/api/runs/${id}`)
  if (!res.ok) throw new Error(res.status === 404 ? 'There is no such run.' : `The platform answered ${res.status}.`)
  return res.json()
}
