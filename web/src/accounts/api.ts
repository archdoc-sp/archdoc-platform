// The accounts API (internal/accounts), as the website's own pages call it: every change a POST of
// JSON from this origin, the session in its cookie.

import type { ProjectVersion } from '../hosted'

export interface Answer<T = Record<string, unknown>> {
  ok: boolean
  status: number
  body: T & { error?: string; state?: string }
}

async function call<T>(method: 'GET' | 'POST', path: string, body?: unknown): Promise<Answer<T>> {
  try {
    const res = await fetch('/api' + path, {
      method,
      headers: method === 'POST' ? { 'Content-Type': 'application/json' } : undefined,
      body: method === 'POST' ? JSON.stringify(body ?? {}) : undefined,
    })
    const json = await res.json().catch(() => ({}))
    return { ok: res.ok, status: res.status, body: json }
  } catch {
    return { ok: false, status: 0, body: { error: 'archdoc didn’t answer. Check your connection, and try again.' } as T & { error: string } }
  }
}

export const get = <T>(path: string) => call<T>('GET', path)
export const post = <T>(path: string, body?: unknown) => call<T>('POST', path, body)

export type Role = 'owner' | 'admin' | 'member' | 'guest'
export type Provider = 'github' | 'gitlab' | 'bitbucket'

export interface Org {
  slug: string
  name: string
  personal: boolean
  role: Role
  created_at: string
}

export interface Project {
  slug: string
  name: string
  id: string
  provider: Provider
  repository: string
  repository_id: string | null
  bound_at: string | null
  created_at: string
  versions: number
  updated_at: string | null
  last_commit: string | null
  last_ref: string
  deleted_at?: string
  read_only_until?: string
}

export interface OrgPage extends Org {
  projects: Project[]
  counts?: { people: number; projects: number; versions: number }
}

export interface Person {
  id: number
  name: string
  email: string
  initials: string
  avatar: string | null
  since: string
  way: string
}

export interface People {
  organisation: Org
  members: (Person & { role: Role; you: boolean })[]
  guests: (Person & { project: { name: string; slug: string }; invited_as: string })[]
  invites?: { id: number; email: string; role: Role; project: string; invited_by: string; sent_at: string; expires_at: string }[]
}

export interface AuditEntry {
  id: number
  at: string
  actor: string
  initials: string
  kind: string
  action: string
  detail: string
}

export interface Invite {
  state: 'ok' | 'used' | 'revoked' | 'expired' | 'unknown'
  organisation: { name: string; slug: string }
  invited_by: string
  role: Role
  email: string
  expires_at: string
  revoked_at: string | null
  project?: { name: string; slug: string }
}

export const roleName: Record<Role, string> = { owner: 'Owner', admin: 'Admin', member: 'Member', guest: 'Guest' }
export const providerName: Record<string, string> = { github: 'GitHub', gitlab: 'GitLab', bitbucket: 'Bitbucket', email: 'Email link' }
export const providerMono: Record<string, string> = { github: 'GH', gitlab: 'GL', bitbucket: 'BB', email: '@' }

/** A date as the screens write it: "18 Dec". */
export const day = (iso: string) => new Date(iso).toLocaleDateString('en-GB', { day: 'numeric', month: 'short' })
/** A date and time: "18 Nov, 12:04". */
export const when = (iso: string) => `${day(iso)}, ${new Date(iso).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' })}`

/** "one", "two"… "nine", then the number. */
export const count = (n: number) => ['no', 'one', 'two', 'three', 'four', 'five', 'six', 'seven', 'eight', 'nine'][n] ?? String(n)

/** "2 hours ago", "3 days ago". */
export function ago(iso: string, now = Date.now()): string {
  const s = Math.max(0, (now - new Date(iso).getTime()) / 1000)
  const unit = (n: number, w: string) => `${n} ${w}${n === 1 ? '' : 's'} ago`
  if (s < 60) return 'just now'
  if (s < 3600) return unit(Math.floor(s / 60), 'minute')
  if (s < 86400) return unit(Math.floor(s / 3600), 'hour')
  return unit(Math.floor(s / 86400), 'day')
}

/** The role's description, as the People page's legend gives it. */
export const roleSays = (org: string): Record<Role, string> => ({
  owner: 'Everything, deleting the organisation included. There is always at least one.',
  admin: 'Creates and deletes projects, invites and removes people, changes roles below Owner, changes project settings.',
  member: `Reads every project of ${org}.`,
  guest: `Reads one project, and nothing else of ${org}. For a client or a manager.`,
})

export interface Publish {
  id: number
  at: string
  outcome: 'accepted' | 'same' | 'refused'
  refusal: string | null
  message: string
  branch: string
  commit: string
  sent_by: string
  run: number | null
  run_status: 'queued' | 'running' | 'done' | 'unchanged' | 'failed' | null
  run_error: string | null
  same_as: number | null
  finished_at: string | null
  started_at: string | null
  /** What a running build is doing: building the documentation, then explaining it with AI. */
  run_phase: 'generating' | 'explaining' | null
}

/**
 * The latest run CI told archdoc of, before its record (decisions, 10 Dec): the workflow's started job
 * says it began; its publish job, when generate failed, that it sent no record. Where it is: running;
 * failed; silent — nothing for half an hour, cancelled or failed where nothing says so; arrived — a
 * publish came after it, and the publish says the rest.
 */
export interface CIRun {
  at: string
  failed_at: string | null
  branch: string
  commit: string
  sent_by: string
  /** The run's page at the provider; '' where its token can't build one (Bitbucket). */
  link: string
  state: 'running' | 'failed' | 'silent' | 'arrived'
}

export interface Versions {
  project: {
    name: string
    slug: string
    id: string
    provider: Provider
    repository: string
    repository_id: string | null
    bound_at: string | null
    deleted_at: string | null
    other_branches: string[]
  }
  organisation: { slug: string; name: string; role: Role }
  versions: ProjectVersion[]
  default_branch: string
  publishes?: Publish[]
  /** For Admins and Owners, as publishes. */
  ci_run?: CIRun
  /** Each branch's last publish, refused or not — why only in publishes, for Admins and Owners. */
  last_publish?: Record<string, { at: string; refused: boolean }>
}

export interface Setup {
  project: string
  provider: Provider
  branch: string
  bound: boolean
  repository_id: string | null
  bound_at: string | null
  repository: string
  url: string
  audience: string
  workflows: { provider: Provider; file: string; text: string }[]
}

export interface Month {
  spent: number
  limit: number
  starts: string
  resets: string
  used_up: boolean
  explanations: { cost: number; count: number; from_memory: number }
  questions: { cost: number; count: number; from_memory: number }
  projects: { name: string; provider: Provider; cost: number }[]
  other_limits: { person_questions: number; question: number; platform_day: number }
  paused_until?: string
}

export const dollars = (n: number) => `$${n.toFixed(2)}`
export const hostOf: Record<string, string> = { github: 'github.com', gitlab: 'gitlab.com', bitbucket: 'bitbucket.org' }
/** "Acme Labs’", "Northwind’s". */
export const possessive = (name: string) => (name.endsWith('s') ? `${name}’` : `${name}’s`)
/** A month by name, from a date in it: "November". */
export const monthOf = (iso: string) => new Date(iso).toLocaleDateString('en-GB', { month: 'long', timeZone: 'UTC' })
/** A time of day in the reader's own zone: "18:00". */
export const clock = (iso: string) => new Date(iso).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' })
