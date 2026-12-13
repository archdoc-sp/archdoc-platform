// The platform's web app (platform-plan step 7): the shared app, given the website's Source. Every
// page of the documentation — Start, a read on its way, a repository — is the app's (platform-surface
// §15); this repository adds the adapter (decisions, 22 Oct) and the pages around the documentation
// that only the website has: signing in, the account, organisations (accounts/).

import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { App, SourceProvider } from '@archdoc/app'
import { website } from './hosted'
import { Accounts, isAccountsPath } from './accounts/Accounts'

// The theme the viewer chose in the app, on these pages too.
try {
  const t = localStorage.getItem('archdoc.theme')
  if (t === 'light' || t === 'dark') document.documentElement.dataset.theme = t
} catch {
  /* storage blocked: the system's theme */
}

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <SourceProvider value={website()}>{isAccountsPath(location.pathname) ? <Accounts /> : <App />}</SourceProvider>
  </StrictMode>,
)
