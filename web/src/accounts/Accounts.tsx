// The website's own pages around the documentation (accounts-design §3): signing in, the account, an
// organisation and its projects, people, audit log and settings, and an invite. Each at an address of
// its own, which the shared app leaves to the website (its reserved first segments).

import { AccountSettings, LinkPage, SignIn } from './signin'
import { Audit, InvitePage, NewOrg, NewProject, OrgSettings, People, ProjectPage, Projects } from './org'
import { NothingHere } from './ui'
import './accounts.css'

/** Whether a path is one of these pages rather than the shared app's. */
export function isAccountsPath(path: string): boolean {
  return /^\/(signin|account|invite|o)(\/|$)/.test(path)
}

export function Accounts() {
  const path = location.pathname.replace(/\/+$/, '') || '/'
  const parts = path.split('/').slice(1).map(decodeURIComponent)
  switch (parts[0]) {
    case 'signin':
      return parts[1] === 'link' ? <LinkPage /> : <SignIn />
    case 'account':
      return <AccountSettings />
    case 'invite':
      return <InvitePage />
  }
  // /o/{org}[/people|/audit|/settings|/new|/{project}]
  const [, org, page] = parts
  if (!org) return <NothingHere />
  if (org === 'new' && !page) return <NewOrg />
  switch (page) {
    case undefined:
      return <Projects slug={org} />
    case 'people':
      return <People slug={org} />
    case 'audit':
      return <Audit slug={org} />
    case 'settings':
      return <OrgSettings slug={org} />
    case 'new':
      return <NewProject slug={org} />
    default:
      return parts.length === 3 ? <ProjectPage slug={org} project={page} /> : <NothingHere />
  }
}
