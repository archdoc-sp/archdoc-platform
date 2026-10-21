// The platform's web app (platform-plan step 7): Start, and a run until its result. It looks like
// the shared app — its tokens, fonts and base styles — without being it: these two screens move
// into @archdoc/app with its redesign after the freeze (decisions.md, 21 Oct).

import '@archdoc/app/styles/fonts.css'
import '@archdoc/app/styles/tokens.css'
import '@archdoc/app/styles/base.css'
import './styles.css'

import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { Link, Outlet, RouterProvider, createRootRoute, createRoute, createRouter } from '@tanstack/react-router'
import { Start } from './Start'
import { Run } from './Run'

const root = createRootRoute({
  component: () => (
    <>
      <header className="bar">
        <Link to="/" className="wordmark">
          archdoc
        </Link>
      </header>
      <Outlet />
    </>
  ),
})

const start = createRoute({ getParentRoute: () => root, path: '/', component: () => <Start /> })

// The website's link box opens this.
const fresh = createRoute({
  getParentRoute: () => root,
  path: '/new',
  validateSearch: (search: Record<string, unknown>) => ({ repo: typeof search.repo === 'string' ? search.repo : undefined }),
  component: function New() {
    const { repo } = fresh.useSearch()
    return <Start key={repo} repo={repo} />
  },
})

const run = createRoute({
  getParentRoute: () => root,
  path: '/runs/$id',
  component: function RunPage() {
    const { id } = run.useParams()
    return <Run id={Number(id)} />
  },
})

const router = createRouter({ routeTree: root.addChildren([start, fresh, run]) })

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
}

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <QueryClientProvider client={new QueryClient()}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  </StrictMode>,
)
