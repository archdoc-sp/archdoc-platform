// The hosted adapter (platform-plan step 7; decisions, 22 Oct): the shared app on the website. Its
// root reads repositories on request — the platform's runs — and a finished run's documentation is
// read through the platform's API: the same exported data a published site reads beside its page, by
// the same names (staticName). A visitor's place: nothing to save, citations that open on GitHub at
// the commit.

import type { Capabilities, HostedRun, Runs, Source } from '@archdoc/app'
import { Refusal, staticName } from '@archdoc/app'

const capabilities: Capabilities = { place: 'hosted', history: false, edit: false, runDetails: false, plans: false, links: 'host', ask: false }

const none = () => Promise.reject(new Error('no repository is open yet'))

/** The website's Source: no repository of its own until a run opens one. */
export function website(): Source {
  return { capabilities, get: none, url: (path) => path, act: none, link: () => undefined, runs }
}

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
  open: (run: HostedRun) => hosted(run.version ?? run.id),
}

/** One run's documentation. */
function hosted(run: number): Source {
  const url = (path: string) => (path.startsWith('/api/') ? `/api/runs/${run}/${staticName(path)}` : path)
  return {
    capabilities,
    async get(path) {
      const r = await fetch(url(path))
      if (!r.ok) {
        const body = await r.json().catch(() => ({}))
        throw new Error(body.error ?? r.statusText)
      }
      return r
    },
    url,
    act: () => Promise.reject(new Error('the website shows documentation; it changes nothing')),
    link(place, file, line) {
      if (!place.remote || !place.commit) return undefined
      return `${place.remote}/blob/${place.commit}/${file.replace(/^\.\//, '')}${line ? `#L${line}` : ''}`
    },
  }
}
