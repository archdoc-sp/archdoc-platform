// The hosted adapter (platform-plan step 7; decisions, 22 Oct): the shared app on the website. Its
// root reads repositories on request — the platform's runs — and a repository's documentation is
// read through the platform's API: each version's exported data, the same a published site reads
// beside its page, by the same names (staticName); its versions and what changed between them from
// the platform's history. A visitor's place: nothing to save, citations that open on GitHub at the
// commit.

import type { Capabilities, HostedRepository, Runs, Source } from '@archdoc/app'
import { Refusal, staticName } from '@archdoc/app'

const capabilities: Capabilities = { place: 'hosted', history: false, edit: false, runDetails: false, plans: false, links: 'host', ask: false, update: false }

const none = () => Promise.reject(new Error('no repository is open yet'))

/** The website's Source: no repository of its own until one is opened. */
export function website(): Source {
  return { capabilities, get: none, url: (path) => path, act: none, link: () => undefined, runs }
}

async function json<T>(res: Response): Promise<T> {
  const body = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(body.error ?? `The platform answered ${res.status}.`)
  return body as T
}

const repoPath = (owner: string, name: string) => `/api/repos/${encodeURIComponent(owner)}/${encodeURIComponent(name)}`

const runs: Runs = {
  async request(link) {
    const res = await fetch('/api/runs', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ url: link }),
    })
    const body = await res.json().catch(() => ({}))
    if (!res.ok) {
      const kind = body.failure === 'not_github' || body.failure === 'not_found' ? body.failure : 'unavailable'
      throw new Refusal(body.error ?? `The platform answered ${res.status}.`, kind)
    }
    return body.id
  },
  async get(id) {
    const res = await fetch(`/api/runs/${id}`)
    if (!res.ok) throw new Error(res.status === 404 ? 'There is no such run.' : `The platform answered ${res.status}.`)
    return res.json()
  },
  async repository(owner, name) {
    const res = await fetch(repoPath(owner, name))
    return res.status === 404 ? undefined : json<HostedRepository>(res)
  },
  openRepository: (repo) => repository(repo),
}

const answer = (body: unknown) => new Response(JSON.stringify(body), { headers: { 'Content-Type': 'application/json' } })

/**
 * One repository's documentation, every version of it. A version is a run, and each run's site holds
 * that version as its latest: a path asking for a version is read from that run's site, without
 * the version. The versions, and what changed between two, are the platform's.
 */
function repository(repo: HostedRepository): Source {
  const latest = repo.versions[0].id
  const self = repoPath(repo.owner, repo.name)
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
      if (p.startsWith('/api/diff?')) return answer(await json(await fetch(`${self}/diff?${p.split('?')[1]}`)))
      if (p === '/api/summary' || p === '/api/session') {
        // The latest is asked for again, so a newer version arriving while the page is open is seen.
        const now = await json<HostedRepository>(await fetch(self))
        const newest = now.versions[0]?.id ?? latest
        const body = await json<Record<string, unknown>>(await fetch(`/api/runs/${newest}/${staticName(p)}`))
        return answer(
          p === '/api/summary'
            ? { ...body, latest_version: newest, versions: now.versions.length, root: `github.com/${repo.owner}/${repo.name}` }
            : { ...body, version: newest },
        )
      }
      const res = await fetch(at(p))
      if (!res.ok) {
        const body = await res.json().catch(() => ({}))
        throw new Error(body.error ?? res.statusText)
      }
      return res
    },
    url,
    act: () => Promise.reject(new Error('the website shows documentation; it changes nothing')),
    // The repository is on GitHub, at the commit the site says: a run whose clone named no remote
    // still links to the line.
    link(place, file, line) {
      const remote = place.remote || repo.url
      if (!remote || !place.commit) return undefined
      return `${remote}/blob/${place.commit}/${file.replace(/^\.\//, '')}${line ? `#L${line}` : ''}`
    },
  }
}
