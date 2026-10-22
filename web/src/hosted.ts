// The hosted adapter (platform-plan step 7; decisions, 22 Oct): the shared app, on the website,
// reading one run's documentation through the platform's API — the same exported data a published
// site reads beside its page, by the same names (staticName). A visitor's place: nothing to save,
// citations that open on GitHub at the commit.

import type { Source } from '@archdoc/app'
import { staticName } from '@archdoc/app'

export function hosted(run: number): Source {
  const url = (path: string) => (path.startsWith('/api/') ? `/api/runs/${run}/${staticName(path)}` : path)
  return {
    capabilities: { place: 'hosted', history: false, edit: false, runDetails: false, plans: false, links: 'host' },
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
