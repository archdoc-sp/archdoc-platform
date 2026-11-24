// The website's own pages around the documentation (accounts-design §3): signing in, the account, an
// organisation and its projects, people, audit log and settings, and an invite. Each at an address of
// its own, which the shared app leaves to the website (its reserved first segments).

import { AccountSettings, LinkPage, SignIn } from './signin'
import { Audit, InvitePage, NewOrg, NewProject, OrgAI, OrgSettings, People, Projects, ShareProject } from './org'
import { ProjectDocs, ProjectSettings, ProjectSetup, ProjectVersions } from './project'
import { NothingHere } from './ui'
import { EmailSettings } from './emails'
import { Trust } from './trust'
import './accounts.css'

/** Whether a path is one of these pages rather than the shared app's. */
export function isAccountsPath(path: string): boolean {
  return /^\/(signin|account|invite|o|trust)(\/|$)/.test(path)
}

export function Accounts() {
  const path = location.pathname.replace(/\/+$/, '') || '/'
  const parts = path.split('/').slice(1).map(decodeURIComponent)
  switch (parts[0]) {
    case 'signin':
      return parts[1] === 'link' ? <LinkPage /> : <SignIn />
    case 'account':
      return parts[1] === 'emails' ? <EmailSettings /> : <AccountSettings />
    case 'trust':
      return <Trust />
    case 'invite':
      return <InvitePage />
  }
  // /o/{org}[/people|/audit|/settings[/ai]|/new|/{project}[/versions|/setup|/settings|/tree/{branch}]];
  // /o/new/project — the local archdoc's Share with your team.
  const [, org, page, sub, ...rest] = parts
  if (!org) return <NothingHere />
  if (org === 'new' && !page) return <NewOrg />
  if (org === 'new' && page === 'project' && !sub) return <ShareProject />
  switch (page) {
    case undefined:
      return <Projects slug={org} />
    case 'people':
      return <People slug={org} />
    case 'audit':
      return <Audit slug={org} />
    case 'settings':
      return sub === 'ai' ? <OrgAI slug={org} /> : sub ? <NothingHere /> : <OrgSettings slug={org} />
    case 'new':
      return <NewProject slug={org} />
  }
  switch (sub) {
    case undefined:
      return <ProjectDocs org={org} project={page} />
    case 'tree':
      return rest.length ? <ProjectDocs org={org} project={page} branch={rest.join('/')} /> : <NothingHere />
    case 'versions':
      return <ProjectVersions org={org} project={page} />
    case 'setup':
      return <ProjectSetup org={org} project={page} />
    case 'settings':
      return <ProjectSettings org={org} project={page} />
  }
  return <NothingHere />
}
