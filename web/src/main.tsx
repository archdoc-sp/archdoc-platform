// The platform's web app (platform-plan step 7): the shared app, given the website's Source. Every
// page — Start, a read on its way, the documentation — is the app's (platform-surface §15); this
// repository adds only the adapter (decisions, 22 Oct).

import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { App, SourceProvider } from '@archdoc/app'
import { website } from './hosted'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <SourceProvider value={website()}>
      <App />
    </SourceProvider>
  </StrictMode>,
)
