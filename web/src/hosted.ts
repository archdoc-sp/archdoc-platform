// The hosted adapter (platform-plan step 7; decisions, 22 Oct): the shared app on the website. Its
// root reads repositories on request — the platform's runs — and a repository's documentation is
// read through the platform's API: each version's exported data, the same a published site reads
// beside its page, by the same names (staticName); its versions and what changed between them from
// the platform's history. A visitor's place: nothing to save, citations that open on the
// repository's host — GitHub, GitLab or Bitbucket — at the commit.

import type { Account, At, Capabilities, HostedRepository, Runs, SignedIn, Source } from '@archdoc/app'
import { Refusal, staticName } from '@archdoc/app'

const capabilities: Capabilities = { place: 'hosted', history: false, edit: false, runDetails: false, links: 'host', ask: false, update: false, private: false }

const none = () => Promise.reject(new Error('no repository is open yet'))

/** The website's Source: no repository of its own until one is opened. */
export function website(): Source {
  return { capabilities, get: none, url: (path) => path, act: none, link: () => undefined, runs, account }
}

/** Who is signed in to the website, as /api/me says; the same answer for every caller on a page. */
let meOnce: Promise<Me> | undefined
export interface Me {
  signed_in: boolean
  user?: { id: number; name: string; email: string; avatar: string; initials: string }
  ways?: { id: number; provider: 'github' | 'gitlab' | 'bitbucket' | 'email'; login: string; email: string; since: string }[]
  organisations?: { slug: string; name: string; personal: boolean; role: 'owner' | 'admin' | 'member' | 'guest'; projects?: number }[]
  sessions?: number
  sole_owner_of?: { slug: string; name: string }[]
}
export function me(fresh = false): Promise<Me> {
  if (fresh || !meOnce) meOnce = fetch('/api/me').then((r) => (r.ok ? r.json() : { signed_in: false }), () => ({ signed_in: false }))
  return meOnce
}

const roleName = { owner: 'Owner', admin: 'Admin', member: 'Member', guest: 'Guest' }

// The account under the avatar (accounts-design §3, "The signed-in bar"): Account settings, then the
// organisations, the personal space first.
const account: Account = {
  async me() {
    const m = await me()
    if (!m.signed_in || !m.user) return null
    const out: SignedIn = {
      name: m.user.name,
      email: m.user.email,
      initials: m.user.initials,
      avatar: m.user.avatar || undefined,
      links: [
        ...(m.organisations ?? []).map((o) => ({ label: o.personal ? 'Your personal space' : o.name, href: `/o/${o.slug}`, note: o.personal ? undefined : roleName[o.role] })),
        { label: 'Account settings', href: '/account' },
      ],
      start: startOffer(m.organisations ?? []),
    }
    return out
  },
  signIn: (back) => `/signin?next=${encodeURIComponent(back)}`,
  async signOut() {
    await fetch('/api/auth/signout', { method: 'POST', headers: { 'Content-Type': 'application/json' } })
    meOnce = undefined
    // An organisation's pages and Account settings need an account: signed out, Start takes their place.
    return /^\/(o|account)(\/|$)/.test(location.pathname) ? '/' : undefined
  },
}

// Start, signed in: the person's spaces, each with its projects, and making one where they may — an
// Owner or an Admin; a personal space is always theirs to.
function startOffer(orgs: NonNullable<Me['organisations']>): SignedIn['start'] {
  if (orgs.length === 0) return undefined
  const count = (n = 0) => (n === 1 ? '1 project' : `${n} projects`)
  const label = (o: (typeof orgs)[number]) => (o.personal ? 'Your personal space' : o.name)
  return {
    heading: 'Your private projects',
    items: orgs.map((o) => ({
      label: label(o),
      href: `/o/${o.slug}`,
      note: o.personal ? count(o.projects) : `${count(o.projects)} · ${roleName[o.role]}`,
    })),
    create: {
      label: '+ Create a private project',
      choices: orgs.filter((o) => o.role === 'owner' || o.role === 'admin').map((o) => ({ label: label(o), href: `/o/${o.slug}/new` })),
    },
  }
}

async function json<T>(res: Response): Promise<T> {
  const body = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(body.error ?? `The platform answered ${res.status}.`)
  return body as T
}

// The owner as the website writes it — on GitLab and Bitbucket after its host, "gitlab.com/group/sub" —
// is one segment of the API's path, its slashes escaped.
const repoPath = (owner: string, name: string) => `/api/repos/${encodeURIComponent(owner)}/${encodeURIComponent(name)}`

// Which line the platform is asked for: a branch or tag by name, a commit by its hash, the default
// branch by naming none (decisions, 23 Oct).
function lineQuery(at?: At) {
  if (at?.commit) return `?commit=${encodeURIComponent(at.commit)}`
  if (at?.tree) return `?at=${encodeURIComponent(at.tree)}`
  return ''
}

// A stored line as an address asks for it: '' the default branch, 'heads/x' and 'tags/x' by name.
const atOfRef = (ref = ''): At | undefined =>
  ref === '' ? undefined : ref.startsWith('commit/') ? { commit: ref.slice(7) } : { tree: ref.slice(ref.indexOf('/') + 1) }

const runs: Runs = {
  async request(link) {
    const res = await fetch('/api/runs', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ url: link }),
    })
    const body = await res.json().catch(() => ({}))
    if (!res.ok) {
      const kind = body.failure === 'unsupported' || body.failure === 'not_found' || body.failure === 'no_ref' ? body.failure : 'unavailable'
      throw new Refusal(body.error ?? `The platform answered ${res.status}.`, kind)
    }
    return body.id
  },
  async get(id) {
    const res = await fetch(`/api/runs/${id}`)
    if (!res.ok) throw new Error(res.status === 404 ? 'There is no such run.' : `The platform answered ${res.status}.`)
    return res.json()
  },
  async repository(owner, name, at) {
    const res = await fetch(repoPath(owner, name) + lineQuery(at))
    return res.status === 404 ? undefined : json<HostedRepository>(res)
  },
  openRepository: (repo) => repository(repo),
  async head(owner, name, at) {
    const res = await fetch(repoPath(owner, name) + '/head' + lineQuery(at))
    if (!res.ok) return undefined
    return (await res.json()).commit as string | undefined
  },
  async branches(link) {
    const res = await fetch(`/api/branches?url=${encodeURIComponent(link)}`)
    const body = await res.json().catch(() => ({}))
    if (!res.ok) {
      const kind = body.failure === 'unsupported' || body.failure === 'not_found' ? body.failure : 'unavailable'
      throw new Refusal(body.error ?? `The platform answered ${res.status}.`, kind)
    }
    return body
  },
}

const answer = (body: unknown) => new Response(JSON.stringify(body), { headers: { 'Content-Type': 'application/json' } })

/**
 * One repository's documentation, every version of it. A version is a run, and each run's site holds
 * that version as its latest: a path asking for a version is read from that run's site, without
 * the version. The versions, and what changed between two, are the platform's.
 */
function repository(repo: HostedRepository): Source {
  const latest = repo.versions[0].id
  const base = repoPath(repo.owner, repo.name)
  // The line shown: its versions, and the latest of them, are asked for again at it.
  const self = base + lineQuery(atOfRef(repo.ref))
  // A version's file: the path, its version taken out, read from that version's run.
  const at = (path: string) => {
    const [p, query = ''] = path.replace(/#.*$/, '').split('?')
    const q = new URLSearchParams(query)
    const v = Number(q.get('version')) || latest
    q.delete('version')
    const rest = q.toString()
    return `/api/runs/${v}/${staticName(p + (rest ? `?${rest}` : ''))}`
  }
  const url = (path: string) => (path.startsWith('/api/') ? at(path) : path)
  return {
    capabilities: { ...capabilities, history: true },
    async get(path) {
      const p = path.replace(/#.*$/, '')
      if (p === '/api/versions') return answer((await json<HostedRepository>(await fetch(self))).versions)
      if (p.startsWith('/api/diff?')) return answer(await json(await fetch(`${base}/diff?${p.split('?')[1]}`)))
      if (p === '/api/summary' || p === '/api/session') {
        // The latest is asked for again, so a newer version arriving while the page is open is seen.
        const now = await json<HostedRepository>(await fetch(self))
        const newest = now.versions[0]?.id ?? latest
        const body = await json<Record<string, unknown>>(await fetch(`/api/runs/${newest}/${staticName(p)}`))
        return answer(
          p === '/api/summary'
            ? { ...body, latest_version: newest, versions: now.versions.length, root: repo.url.replace(/^https?:\/\//, '') }
            : { ...body, version: newest },
        )
      }
      // What the AI did with a version, for Enhance with AI's button (docs/local-version.md §15.5).
      if (p === '/api/ai/version' || p.startsWith('/api/ai/version?')) {
        const v = Number(new URLSearchParams(p.split('?')[1] ?? '').get('version')) || latest
        return answer(await json(await fetch(`/api/runs/${v}/ai`)))
      }
      // The explanation is the run's, kept beside its documentation rather than in its site.
      if (p === '/api/interpretation' || p.startsWith('/api/interpretation?')) {
        const v = Number(new URLSearchParams(p.split('?')[1] ?? '').get('version')) || latest
        const res = await fetch(`/api/runs/${v}/interpretation`)
        if (!res.ok) {
          const body = await res.json().catch(() => ({}))
          throw new Error(body.error ?? res.statusText)
        }
        return res
      }
      const res = await fetch(at(p))
      if (!res.ok) {
        const body = await res.json().catch(() => ({}))
        throw new Error(body.error ?? res.statusText)
      }
      return res
    },
    url,
    // The one change a reader may ask for: Enhance with AI on a version read free, within archdoc's day.
    async act<T>(path: string, body?: unknown): Promise<T> {
      if (path !== '/api/ai/explain') throw new Error('the website shows documentation; it changes nothing')
      const v = Number((body as { version?: number } | undefined)?.version) || latest
      const res = await fetch(`/api/runs/${v}/explain`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: '{}' })
      const out = await res.json().catch(() => ({}))
      if (!res.ok) throw new Error(out.error ?? res.statusText)
      return out as T
    },
    // The repository is on GitHub, at the commit the site says: a run whose clone named no remote
    // still links to the line.
    link(place, file, line) {
      const remote = place.remote || repo.url
      if (!remote || !place.commit) return undefined
      return `${remote}/blob/${place.commit}/${file.replace(/^\.\//, '')}${line ? `#L${line}` : ''}`
    },
  }
}

/** A private project's version, as its versions endpoint lists it. */
export interface ProjectVersion {
  id: number
  number: number
  ref: string
  branch: string
  commit: string
  created_at: string
  started_at: string | null
  explained: boolean
  not_explained: string | null
  ai_skipped: 'month' | 'paused' | 'not_asked' | null
}

/**
 * A private project's documentation, one branch of it (platform-plan §8.7): read through the
 * project's own endpoints, which open each file with its organisation's key after authorize — never
 * from storage directly. Citations name files, never lines, and open the file at its commit on the
 * repository's host, where the reader's own access decides.
 */
export function projectSource(org: string, project: string, provider: string, versions: ProjectVersion[]): Source {
  const base = `/api/orgs/${encodeURIComponent(org)}/projects/${encodeURIComponent(project)}`
  const latest = versions[0].id
  const at = (path: string) => {
    const [p, query = ''] = path.replace(/#.*$/, '').split('?')
    const q = new URLSearchParams(query)
    const v = Number(q.get('version')) || latest
    q.delete('version')
    const rest = q.toString()
    return `${base}/runs/${v}/${staticName(p + (rest ? `?${rest}` : ''))}`
  }
  const read = async (url: string) => {
    const res = await fetch(url)
    if (!res.ok) {
      const body = await res.json().catch(() => ({}))
      throw new Error(body.error ?? res.statusText)
    }
    return res
  }
  return {
    capabilities: { ...capabilities, private: true },
    async get(path) {
      const p = path.replace(/#.*$/, '')
      if (p === '/api/versions')
        return answer(versions.map((v) => ({ id: v.id, created_at: v.created_at, started_at: v.started_at, commit: v.commit, source: '' })))
      if (p === '/api/summary' || p === '/api/session') {
        const body = await json<Record<string, unknown>>(await read(`${base}/runs/${latest}/${staticName(p)}`))
        return answer(p === '/api/summary' ? { ...body, latest_version: latest, versions: versions.length, root: `${org}/${project}` } : { ...body, version: latest })
      }
      if (p === '/api/interpretation' || p.startsWith('/api/interpretation?')) {
        const v = Number(new URLSearchParams(p.split('?')[1] ?? '').get('version')) || latest
        return read(`${base}/runs/${v}/interpretation`)
      }
      // What the AI did with a version, and for Admins and Owners the month and Explain now (§15.5).
      if (p === '/api/ai/version' || p.startsWith('/api/ai/version?')) {
        const v = Number(new URLSearchParams(p.split('?')[1] ?? '').get('version')) || latest
        return read(`${base}/runs/${v}/ai`)
      }
      return read(at(p))
    },
    url: (path) => (path.startsWith('/api/') ? at(path) : path),
    // The one change a reader of a private project may make here: Explain now, and Enhance again, for
    // Admins and Owners.
    async act<T>(path: string, body?: unknown): Promise<T> {
      if (path !== '/api/ai/explain') throw new Error('the website shows documentation; it changes nothing')
      const ask = (body ?? {}) as { version?: number; again?: boolean }
      const v = Number(ask.version) || latest
      const res = await fetch(`${base}/runs/${v}/explain`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(ask.again ? { again: true } : {}),
      })
      const out = await res.json().catch(() => ({}))
      if (!res.ok) throw new Error(out.error ?? res.statusText)
      return out as T
    },
    // The file, at the commit, on the repository's host: no line, which archdoc never had.
    link(place, file) {
      if (!place.remote || !place.commit) return undefined
      const f = file.replace(/^\.\//, '')
      if (provider === 'gitlab') return `${place.remote}/-/blob/${place.commit}/${f}`
      if (provider === 'bitbucket') return `${place.remote}/src/${place.commit}/${f}`
      return `${place.remote}/blob/${place.commit}/${f}`
    },
    account,
  }
}
