// An organisation (accounts-design §3, "B3 — Organisations, roles, invites"): its projects, a project,
// its people and invites, the audit log, its settings; making one; and accepting an invite.

import type { FormEvent } from 'react'
import { useCallback, useEffect, useState } from 'react'
import type { AuditEntry, Invite, Month, OrgPage, People as PeopleData, Project, Provider, Role } from './api'
import { ago, count, day, dollars, get, monthOf, possessive, post, providerName, roleName, roleSays, when } from './api'
import { AIMonth, MonthBody } from './project'
import { Actions, AppPage, AuthPage, Btn, Choice, Dialog, Field, H, Loading, NothingHere, Notice, P, providerMark, Q, Row, Rows, Section, useSignedIn } from './ui'
import { EmailLink, Providers, useWays } from './signin'
import { me } from '../hosted'

const manages = (r: Role) => r === 'owner' || r === 'admin'

/** The organisation at the address, as its person may see it; an old address is replaced by its new one. */
function useOrg(slug: string): [OrgPage | null | undefined, () => void] {
  const [org, setOrg] = useState<OrgPage | null>()
  const load = useCallback(() => {
    get<OrgPage>(`/orgs/${encodeURIComponent(slug)}`).then((a) => {
      if (!a.ok) return setOrg(null)
      if (a.body.slug !== slug) history.replaceState(null, '', location.pathname.replace(`/o/${slug}`, `/o/${a.body.slug}`) + location.search)
      setOrg(a.body)
    })
  }, [slug])
  useEffect(load, [load])
  return [org, load]
}

const orgTitle = (o: { name: string; personal: boolean }) => (o.personal ? 'your personal space' : o.name)
const OrgTitle = (o: { name: string; personal: boolean }) => (o.personal ? 'Your personal space' : o.name)

function providerHost(p: Project) {
  return { github: 'github.com', gitlab: 'gitlab.com', bitbucket: 'bitbucket.org' }[p.provider] + '/' + p.repository
}

/** One project's card: its provider, when it last changed, and what to do. */
function ProjectCard({ org, p }: { org: OrgPage; p: Project }) {
  const stale = p.updated_at && Date.now() - new Date(p.updated_at).getTime() > 40 * 86400e3
  return (
    <div className="acc-card">
      <div className="acc-card-head">
        <span className="acc-av">{providerMark(p.provider, 14)}</span>
        <a className="acc-card-title" href={`/o/${org.slug}/${p.slug}${p.versions > 0 || !manages(org.role) ? '' : '/setup'}`}>
          {p.name}
        </a>
        <span className="acc-tag">Private</span>
      </div>
      <div className="acc-card-sub">
        {providerName[p.provider]} · {p.repository}
      </div>
      {p.read_only_until ? (
        <div className="acc-card-line strong">! Deleted · read-only until {day(p.read_only_until)}, then gone</div>
      ) : p.updated_at ? (
        <div className="acc-card-line">
          • Updated {ago(p.updated_at)}
          {p.last_commit ? ` · ${p.last_ref ? p.last_ref.replace(/^heads\//, '') : 'main'} · ${p.last_commit.slice(0, 7)}` : ''}
        </div>
      ) : (
        <div className="acc-card-line muted">○ Waiting for its first publish</div>
      )}
      {stale && <div className="acc-card-line strong">! No update in 40 days. Its CI may have stopped running.</div>}
      <div className="acc-card-acts">
        {p.versions > 0 && (
          <a className="acc-link" href={`/o/${org.slug}/${p.slug}`}>
            Read the documentation →
          </a>
        )}
        {manages(org.role) && (
          <a className="acc-link" href={`/o/${org.slug}/${p.slug}/${p.versions > 0 ? 'versions' : 'setup'}`}>
            Manage
          </a>
        )}
      </div>
    </div>
  )
}

/** Projects: what the organisation documents. */
export function Projects({ slug }: { slug: string }) {
  useSignedIn()
  const [org] = useOrg(slug)
  const [month, setMonth] = useState<Month>()
  useEffect(() => {
    if (org && manages(org.role)) get<Month>(`/orgs/${encodeURIComponent(org.slug)}/ai`).then((a) => a.ok && setMonth(a.body))
  }, [org])
  if (org === undefined) return <AppPage><Loading /></AppPage>
  if (org === null) return <NothingHere />
  const live = org.projects.filter((p) => !p.read_only_until)
  const create = manages(org.role) && (
    <Actions>
      <Btn href={`/o/${org.slug}/new`}>+ Create a project</Btn>
    </Actions>
  )
  if (!org.projects.length)
    return (
      <AppPage org={org} at="projects">
        <Q>What does {orgTitle(org)} document?</Q>
        <H>{OrgTitle(org)} has no projects yet.</H>
        <P>A project documents one private repository. Its CI runs archdoc and sends us the documentation; your code stays where it is.</P>
        {create || <P small>Ask an Admin of {org.name} to create one.</P>}
        <ol className="acc-steps">
          <li>Name the project and its repository.</li>
          <li>Add the workflow file archdoc writes for it.</li>
          <li>Push. The first run publishes the documentation, and it opens here.</li>
        </ol>
      </AppPage>
    )
  const stale = live.filter((p) => p.updated_at && Date.now() - new Date(p.updated_at).getTime() > 40 * 86400e3)
  const deleted = org.projects.filter((p) => p.read_only_until)
  const head =
    org.role === 'guest'
      ? `You’re a Guest of ${org.name}, on ${org.projects.length === 1 ? 'one project' : `${count(org.projects.length)} projects`}: ${org.projects.map((p) => p.name).join(', ')}.`
      : `${OrgTitle(org)} documents ${count(live.length)} private ${live.length === 1 ? 'repository' : 'repositories'}.` +
        (deleted.length ? ` ${deleted.map((p) => p.name).join(', ')} ${deleted.length === 1 ? 'is' : 'are'} deleted and read-only.` : '') +
        (stale.length ? ` ${stale.map((p) => p.name).join(', ')} ${stale.length === 1 ? 'hasn’t' : 'haven’t'} had an update in 40 days.` : '')
  return (
    <AppPage org={org} at="projects">
      <Q>What does {orgTitle(org)} document?</Q>
      <H>{head}</H>
      {month && month.spent >= month.limit - 0.5 && (
        <p className="acc-quiet-line">
          {month.used_up
            ? `${possessive(org.name)} AI for ${monthOf(month.starts)} is used up. It starts again on ${day(month.resets)}.`
            : `${dollars(month.spent)} of this month’s ${dollars(month.limit)} of AI is spent.`}{' '}
          <a href={`/o/${org.slug}/settings/ai`}>The month’s AI</a>
        </p>
      )}
      {create}
      <div className="acc-cards">
        {org.projects.map((p) => (
          <ProjectCard key={p.slug} org={org} p={p} />
        ))}
      </div>
      {org.role === 'member' && <P small>Admins and Owners create projects. You can read every one of {org.name}.</P>}
    </AppPage>
  )
}

/** Create a project: its name, its provider, its repository. */
export function NewProject({ slug }: { slug: string }) {
  useSignedIn()
  const [org] = useOrg(slug)
  // Filled in when the local archdoc's Share with your team sent the person here (ShareProject).
  const given = new URLSearchParams(location.search)
  const [name, setName] = useState(given.get('name') ?? '')
  const [provider, setProvider] = useState<Provider>(providers.includes(given.get('provider') as Provider) ? (given.get('provider') as Provider) : 'github')
  const [repo, setRepo] = useState(given.get('repository') ?? '')
  const [error, setError] = useState<string>()
  if (org === undefined) return <AppPage><Loading /></AppPage>
  if (org === null) return <NothingHere />
  if (!manages(org.role))
    return (
      <AppPage org={org} at="projects">
        <Q>Create a project</Q>
        <H>Admins and Owners of {org.name} create projects.</H>
      </AppPage>
    )
  const submit = async (e: FormEvent) => {
    e.preventDefault()
    const a = await post<{ slug: string }>(`/orgs/${org.slug}/projects`, { name, provider, repository: repo })
    if (a.ok) location.assign(`/o/${org.slug}/${a.body.slug}/setup`)
    else setError(a.body.error)
  }
  return (
    <AppPage org={org} at="projects" crumb={<><a href={`/o/${org.slug}`}>Projects</a> › New project</>}>
      <Q>What will this project document?</Q>
      <H>Create a project in {orgTitle(org)}</H>
      <form className="acc-form" onSubmit={submit}>
        <Field label="Project name" value={name} onChange={setName} autoFocus />
        <Choice
          label="Where its repository is"
          value={provider}
          onChange={setProvider}
          items={[
            { value: 'github', label: 'GitHub' },
            { value: 'gitlab', label: 'GitLab (gitlab.com)', says: 'Self-managed GitLab isn’t supported yet.' },
            { value: 'bitbucket', label: 'Bitbucket', says: 'Bound by the repository’s UUID at its first publish.' },
          ]}
        />
        <Field label="Repository" value={repo} onChange={setRepo} mono placeholder="owner/name" hint="As owner/name, or its link." />
        {error && <p className="acc-error">{error}</p>}
        <Actions>
          <Btn type="submit">Create the project</Btn>
          <Btn kind="link" href={`/o/${org.slug}`}>Cancel</Btn>
        </Actions>
      </form>
    </AppPage>
  )
}

/** People: who can read the organisation's documentation; invites, roles, removal, handing over. */
export function People({ slug }: { slug: string }) {
  const m = useSignedIn()
  const [data, setData] = useState<PeopleData | null>()
  const [org] = useOrg(slug)
  const [dialog, setDialog] = useState<null | 'invite' | 'handover' | 'leave' | { role: number } | { remove: number; guest?: boolean }>(null)
  const [toast, setToast] = useState<string>()
  const [error, setError] = useState<string>()
  const load = useCallback(() => void get<PeopleData>(`/orgs/${encodeURIComponent(slug)}/people`).then((a) => setData(a.ok ? a.body : null)), [slug])
  useEffect(load, [load])
  if (org === undefined || data === undefined || !m) return <AppPage><Loading /></AppPage>
  if (org === null) return <NothingHere />
  if (data === null)
    return (
      <AppPage org={org} at="people">
        <Q>Who can read {org.name}’s documentation?</Q>
        <H>A Guest reads one project, and nothing else of {org.name}.</H>
      </AppPage>
    )
  const mg = manages(org.role)
  const owners = data.members.filter((x) => x.role === 'owner')
  const iOwn = org.role === 'owner'
  const lastOwner = iOwn && owners.length === 1
  const done = (msg: string) => (a: { ok: boolean; body: { error?: string } }) => {
    setDialog(null)
    if (a.ok) {
      setToast(msg)
      setError(undefined)
      load()
    } else setError(a.body.error)
  }
  const n = data.members.length
  const g = data.guests.length
  const waiting = data.invites?.length ?? 0
  const head =
    `${n === 1 ? 'One member reads' : `${count(n)[0].toUpperCase() + count(n).slice(1)} members read`} every project.` +
    (g ? ` ${g === 1 ? `One guest reads ${data.guests[0].project.name}` : `${count(g)} guests read one project each`}` : '') +
    (mg && waiting ? `${g ? ',' : ''} and ${waiting === 1 ? 'one invite is' : `${count(waiting)} invites are`} waiting.` : g ? '.' : '')
  const target = dialog && typeof dialog === 'object' ? ('role' in dialog ? dialog.role : dialog.remove) : 0
  const who = data.members.find((x) => x.id === target) ?? data.guests.find((x) => x.id === target)
  return (
    <AppPage org={org} at="people">
      <Q>Who can read {org.personal ? 'your personal space' : `${org.name}’s documentation`}?</Q>
      <H>{head}</H>
      {toast && <Notice quiet title={toast} />}
      {error && <Notice title={error} />}
      {mg && !org.personal ? (
        <Actions>
          <Btn onClick={() => setDialog('invite')}>+ Invite someone</Btn>
        </Actions>
      ) : org.personal ? (
        <P small>Your personal space is yours alone. Create an organisation to invite people.</P>
      ) : (
        <P small>Admins and Owners manage people. You can see who is here.</P>
      )}
      <Rows head="Members" sub="every project">
        {data.members.map((x) => (
          <Row
            key={x.id}
            av={x.initials}
            label={x.name + (x.you ? ' · you' : '')}
            sub={`${x.email} · ${providerName[x.way] ?? x.way}`}
            meta={`joined ${day(x.since)}`}
            tag={roleName[x.role]}
            actions={
              mg && !x.you && x.role !== 'owner' && (
                <>
                  <Btn kind="link" onClick={() => setDialog({ role: x.id })}>Change role</Btn>
                  <Btn kind="link" onClick={() => setDialog({ remove: x.id })}>Remove</Btn>
                </>
              )
            }
          />
        ))}
      </Rows>
      {data.guests.length > 0 && (
        <Rows head="Guests" sub="one project each">
          {data.guests.map((x) => (
            <Row
              key={`${x.id}-${x.project.slug}`}
              av={x.initials}
              label={x.name}
              sub={`${x.email} · ${providerName[x.way] ?? x.way}`}
              meta={`joined ${day(x.since)}${x.invited_as && x.invited_as.toLowerCase() !== x.email.toLowerCase() ? ` · invited as ${x.invited_as}` : ''}`}
              tag={`Guest on ${x.project.name}`}
              actions={mg && <Btn kind="link" onClick={() => setDialog({ remove: x.id, guest: true })}>Remove</Btn>}
            />
          ))}
        </Rows>
      )}
      {mg && waiting > 0 && (
        <Rows head="Invites waiting" sub="they work once, for seven days">
          {data.invites!.map((i) => (
            <Row
              key={i.id}
              av="@"
              label={i.email}
              sub={`${i.role === 'guest' ? `Guest on ${i.project}` : roleName[i.role]} · invited by ${i.invited_by}, ${day(i.sent_at)}`}
              meta={`expires ${day(i.expires_at)}`}
              tag="pending"
              quietTag
              actions={
                <>
                  <Btn kind="link" onClick={() => post(`/orgs/${org.slug}/invites/${i.id}/resend`).then(done(`Sent again to ${i.email}. The old link no longer works.`))}>Resend</Btn>
                  <Btn kind="link" onClick={() => post(`/orgs/${org.slug}/invites/${i.id}/revoke`).then(done('Revoked. The link no longer works.'))}>Revoke</Btn>
                </>
              }
            />
          ))}
        </Rows>
      )}
      {lastOwner && !org.personal && (
        <Notice quiet title={`You’re the only Owner of ${org.name}`} actions={n > 1 && <Btn kind="secondary" onClick={() => setDialog('handover')}>Hand ownership over</Btn>}>
          An organisation always has an Owner, so you can’t leave it or stop being its Owner. Hand ownership over first.
        </Notice>
      )}
      {iOwn && !lastOwner && !org.personal && (
        <Actions>
          <Btn kind="secondary" onClick={() => setDialog('handover')}>Hand ownership over</Btn>
        </Actions>
      )}
      <dl className="acc-legend">
        {(['owner', 'admin', 'member', 'guest'] as Role[]).map((r) => (
          <div key={r}>
            <dt>{roleName[r]}</dt>
            <dd>{roleSays(org.name)[r]}</dd>
          </div>
        ))}
      </dl>
      {!lastOwner && !org.personal && (
        <Actions>
          <Btn kind="secondary" onClick={() => setDialog('leave')}>Leave {org.name}</Btn>
        </Actions>
      )}

      {dialog === 'invite' && <InviteDialog org={org} onClose={() => setDialog(null)} onDone={(email) => { setDialog(null); setToast(`Invited ${email}. The invite works once, for seven days.`); load() }} />}
      {dialog === 'handover' && (
        <HandOver org={org} candidates={data.members.filter((x) => !x.you)} onClose={() => setDialog(null)} onDone={() => location.reload()} />
      )}
      {dialog === 'leave' && (
        <Dialog title={`Leave ${org.name}?`} onClose={() => setDialog(null)} actions={
          <>
            <Btn kind="danger" onClick={() => post(`/orgs/${org.slug}/leave`).then((a) => (a.ok ? me(true).then(() => location.assign('/account')) : done('')(a)))}>Leave {org.name}</Btn>
            <Btn kind="link" onClick={() => setDialog(null)}>Cancel</Btn>
          </>
        }>
          <P>You’ll lose access on your next request. Someone who manages {org.name} can invite you again.</P>
        </Dialog>
      )}
      {dialog && typeof dialog === 'object' && 'role' in dialog && who && 'role' in who && (
        <RoleDialog org={org} person={who as PeopleData['members'][number]} onClose={() => setDialog(null)} onDone={done} />
      )}
      {dialog && typeof dialog === 'object' && 'remove' in dialog && who && (
        <Dialog title={`Remove ${who.name}?`} onClose={() => setDialog(null)} actions={
          <>
            <Btn kind="danger" onClick={() => post(`/orgs/${org.slug}/${dialog.guest ? 'guests' : 'people'}/${who.id}/remove`).then(done(`${who.name} was removed.`))}>Remove {who.name}</Btn>
            <Btn kind="link" onClick={() => setDialog(null)}>Cancel</Btn>
          </>
        }>
          <P>{dialog.guest ? `${who.name} no longer reads any of ${org.name}’s projects` : `${who.name} no longer reads ${org.name}’s documentation`}, from their next request. Their account stays theirs.</P>
        </Dialog>
      )}
    </AppPage>
  )
}

function InviteDialog(props: { org: OrgPage; onClose: () => void; onDone: (email: string) => void }) {
  const [email, setEmail] = useState('')
  const [role, setRole] = useState<'admin' | 'member' | 'guest'>('member')
  const live = props.org.projects.filter((p) => !p.read_only_until)
  const [project, setProject] = useState(live[0]?.slug ?? '')
  const [error, setError] = useState<string>()
  const says = roleSays(props.org.name)
  const send = async () => {
    const a = await post(`/orgs/${props.org.slug}/invites`, { email, role, project: role === 'guest' ? project : '' })
    if (a.ok) props.onDone(email)
    else setError(a.body.error)
  }
  return (
    <Dialog title={`Invite someone to ${props.org.name}`} onClose={props.onClose} actions={
      <>
        <Btn onClick={send}>Send the invite</Btn>
        <Btn kind="link" onClick={props.onClose}>Cancel</Btn>
      </>
    }>
      <Field label="Their email" type="email" value={email} onChange={setEmail} />
      <Choice label="Role" value={role} onChange={setRole} items={(['admin', 'member', 'guest'] as const).map((r) => ({ value: r, label: roleName[r], says: says[r] }))} />
      {role === 'guest' &&
        (live.length ? (
          <label className="acc-field">
            <span className="acc-field-label">The project they read</span>
            <select value={project} onChange={(e) => setProject(e.target.value)}>
              {live.map((p) => (
                <option key={p.slug} value={p.slug}>
                  {p.name}
                </option>
              ))}
            </select>
          </label>
        ) : (
          <P small>A Guest reads one project, and {props.org.name} has none yet.</P>
        ))}
      <P small>They can accept with any way in, and an account with another email.</P>
      {error && <p className="acc-error">{error}</p>}
    </Dialog>
  )
}

function RoleDialog(props: { org: OrgPage; person: PeopleData['members'][number]; onClose: () => void; onDone: (msg: string) => (a: { ok: boolean; body: { error?: string } }) => void }) {
  const [role, setRole] = useState<'admin' | 'member'>(props.person.role === 'admin' ? 'admin' : 'member')
  const says = roleSays(props.org.name)
  return (
    <Dialog title={`Change ${props.person.name}’s role`} onClose={props.onClose} actions={
      <>
        <Btn onClick={() => post(`/orgs/${props.org.slug}/people/${props.person.id}/role`, { role }).then(props.onDone(`${props.person.name} is now ${role === 'admin' ? 'an Admin' : 'a Member'}.`))}>Change the role</Btn>
        <Btn kind="link" onClick={props.onClose}>Cancel</Btn>
      </>
    }>
      <Choice label={`Role in ${props.org.name}`} value={role} onChange={setRole} items={(['admin', 'member'] as const).map((r) => ({ value: r, label: roleName[r], says: says[r] }))} />
    </Dialog>
  )
}

function HandOver(props: { org: OrgPage; candidates: PeopleData['members']; onClose: () => void; onDone: () => void }) {
  const [heir, setHeir] = useState(props.candidates[0]?.id ?? 0)
  const [error, setError] = useState<string>()
  return (
    <Dialog title={`Hand ${props.org.name} over`} onClose={props.onClose} actions={
      <>
        <Btn onClick={async () => { const a = await post(`/orgs/${props.org.slug}/handover`, { user: heir }); if (a.ok) props.onDone(); else setError(a.body.error) }}>Hand ownership over</Btn>
        <Btn kind="link" onClick={props.onClose}>Cancel</Btn>
      </>
    }>
      {props.candidates.length ? (
        <Choice label="The new Owner" value={String(heir)} onChange={(v) => setHeir(Number(v))} items={props.candidates.map((c) => ({ value: String(c.id), label: c.name, says: `${roleName[c.role]} · ${c.email}` }))} />
      ) : (
        <P>Invite someone first: ownership goes to a member.</P>
      )}
      <P small>You become an Admin. The new Owner can do everything, deleting {props.org.name} included.</P>
      {error && <p className="acc-error">{error}</p>}
    </Dialog>
  )
}

/** The audit log: who changed what, newest first, by kind. */
export function Audit({ slug }: { slug: string }) {
  useSignedIn()
  const [org] = useOrg(slug)
  const kind = new URLSearchParams(location.search).get('kind') ?? ''
  const [entries, setEntries] = useState<AuditEntry[] | null>()
  const [before, setBefore] = useState<number>()
  const more = useCallback(
    (from = 0) =>
      get<{ entries: AuditEntry[]; before?: number }>(`/orgs/${encodeURIComponent(slug)}/audit?kind=${kind}${from ? `&before=${from}` : ''}`).then((a) => {
        if (!a.ok) return setEntries(null)
        setEntries((e) => (from ? [...(e ?? []), ...a.body.entries] : a.body.entries))
        setBefore(a.body.before)
      }),
    [slug, kind],
  )
  useEffect(() => void more(), [more])
  if (org === undefined || entries === undefined) return <AppPage><Loading /></AppPage>
  if (org === null) return <NothingHere />
  if (entries === null)
    return (
      <AppPage org={org}>
        <Q>Who changed what in {org.name}?</Q>
        <H>Admins and Owners read the audit log.</H>
      </AppPage>
    )
  return (
    <AppPage org={org} at="audit">
      <Q>Who changed what in {orgTitle(org)}?</Q>
      <H>Every invite, removal, role change, binding, publish and deletion, newest first.</H>
      <div className="acc-filters">
        {[['', 'Everything'], ['people', 'People'], ['projects', 'Projects'], ['versions', 'Versions']].map(([k, label]) => (
          <a key={k} className={`acc-filter ${kind === k ? 'on' : ''}`} href={`/o/${org.slug}/audit${k ? `?kind=${k}` : ''}`}>
            {label}
          </a>
        ))}
      </div>
      <Rows>
        {entries.map((e) => (
          <Row key={e.id} av={e.initials} label={<><strong>{e.actor}</strong> {e.action}</>} sub={e.detail || undefined} meta={when(e.at)} />
        ))}
      </Rows>
      {!entries.length && <P small>Nothing yet.</P>}
      {before && (
        <Actions>
          <Btn kind="secondary" onClick={() => more(before)}>Older</Btn>
        </Actions>
      )}
      <P small>Kept 12 months.</P>
    </AppPage>
  )
}

/** The organisation's settings: its name; for Owners, handing over and deleting it. */
export function OrgSettings({ slug }: { slug: string }) {
  useSignedIn()
  const [org] = useOrg(slug)
  const [name, setName] = useState('')
  const [confirm, setConfirm] = useState('')
  const [dialog, setDialog] = useState(false)
  const [error, setError] = useState<string>()
  if (org === undefined) return <AppPage><Loading /></AppPage>
  if (org === null) return <NothingHere />
  if (!manages(org.role))
    return (
      <AppPage org={org}>
        <Q>What is {org.name}, on archdoc?</Q>
        <H>Admins and Owners change {org.name}’s settings.</H>
      </AppPage>
    )
  const c = org.counts!
  return (
    <AppPage org={org} at="settings">
      <Q>What is {orgTitle(org)}, on archdoc?</Q>
      <H>
        {OrgTitle(org)}, since {day(org.created_at)}. {c.people === 1 ? 'One person' : `${count(c.people)[0].toUpperCase() + count(c.people).slice(1)} people`},{' '}
        {c.projects === 1 ? 'one project' : `${count(c.projects)} projects`}, {c.versions === 1 ? 'one version' : `${c.versions} versions`}.
      </H>
      {error && <Notice title={error} />}
      {!org.personal && (
        <>
          <Section>Name</Section>
          <form className="acc-form" onSubmit={async (e) => {
            e.preventDefault()
            const a = await post<{ slug: string }>(`/orgs/${org.slug}/rename`, { name })
            if (a.ok) me(true).then(() => location.replace(`/o/${a.body.slug}/settings`))
            else setError(a.body.error)
          }}>
            <Field label="Organisation name" value={name || org.name} onChange={setName} hint={`Its address follows the name, and /o/${org.slug} keeps working, so links already sent still open.`} />
            <Actions><Btn kind="secondary" type="submit">Rename</Btn></Actions>
          </form>
        </>
      )}
      <Section>AI</Section>
      <Row label="The month’s AI" sub="What explanations and questions on its private projects cost this month, against its allowance." actions={<Btn kind="link" href={`/o/${org.slug}/settings/ai`}>See the month</Btn>} />
      {org.role === 'owner' && !org.personal && (
        <>
          <Section>Owner</Section>
          <Row label="Hand ownership over" sub="An organisation always has an Owner. Handing over makes you an Admin." actions={<Btn kind="link" href={`/o/${org.slug}/people`}>Hand ownership over</Btn>} />
          <Section>Delete {org.name}</Section>
          <Row
            label={`Delete ${org.name}`}
            sub={`Everything in it goes at once: its ${c.projects === 1 ? 'project' : `${count(c.projects)} projects`} and their versions, its invites and its audit log. Unlike a project, there is no read-only month.`}
            actions={<Btn kind="danger" onClick={() => setDialog(true)}>Delete…</Btn>}
          />
        </>
      )}
      {org.personal && <P small>Your personal space keeps its name, and goes only with your account.</P>}
      {dialog && (
        <Dialog title={`Delete ${org.name}?`} onClose={() => setDialog(false)} actions={
          <>
            <Btn kind="danger" busy={confirm !== org.name} onClick={async () => {
              const a = await post(`/orgs/${org.slug}/delete`, { confirm })
              if (a.ok) me(true).then((m) => location.replace(`/o/${m.organisations?.[0]?.slug ?? ''}`))
              else { setDialog(false); setError(a.body.error) }
            }}>Delete {org.name}</Btn>
            <Btn kind="link" onClick={() => setDialog(false)}>Cancel</Btn>
          </>
        }>
          <P>Everything in it goes at once, its key included, and can’t be brought back. Type its name to confirm.</P>
          <Field label="Organisation name" value={confirm} onChange={setConfirm} />
        </Dialog>
      )}
    </AppPage>
  )
}

/** Create an organisation. */
const providers: Provider[] = ['github', 'gitlab', 'bitbucket']

/**
 * Share with your team, from the local archdoc (docs/local-version.md §6.1): it sends the person here
 * with the repository it read — provider, owner/name, a name — and they choose where the project goes.
 * With one place they may create projects in, straight to Create a project, filled in.
 */
export function ShareProject() {
  const m = useSignedIn()
  const given = new URLSearchParams(location.search)
  const repo = given.get('repository') ?? ''
  const where = (m?.organisations ?? []).filter((o) => manages(o.role))
  useEffect(() => {
    if (where.length === 1) location.replace(`/o/${where[0].slug}/new${location.search}`)
  }, [where.length, where[0]?.slug])
  if (!m || where.length === 1) return <AppPage><Loading /></AppPage>
  return (
    <AppPage>
      <Q>Where will your team read it?</Q>
      <H>Share <span className="mono">{repo || 'this repository'}</span> with your team</H>
      <P>A project documents one repository. Its CI runs archdoc on every push and publishes the documentation here; your code stays where it is.</P>
      {where.length ? (
        <div className="acc-cards">
          {where.map((o) => (
            <div key={o.slug} className="acc-card">
              <a className="acc-card-title" href={`/o/${o.slug}/new${location.search}`}>
                {o.personal ? 'Your personal space' : o.name}
              </a>
              <div className="acc-card-sub">{o.personal ? 'Yours alone' : roleName[o.role]}</div>
            </div>
          ))}
        </div>
      ) : (
        <P>You don’t create projects in any organisation yet. <a href="/o/new">Create an organisation</a>, or ask an Admin of yours to.</P>
      )}
    </AppPage>
  )
}

export function NewOrg() {
  useSignedIn()
  const [name, setName] = useState('')
  const [error, setError] = useState<string>()
  return (
    <AppPage>
      <Q>Who will read this documentation?</Q>
      <H>Create an organisation</H>
      <P>An organisation holds projects, and the people who read them. You’re its Owner.</P>
      <form className="acc-form" onSubmit={async (e) => {
        e.preventDefault()
        const a = await post<{ slug: string }>('/orgs', { name })
        if (a.ok) me(true).then(() => location.assign(`/o/${a.body.slug}`))
        else setError(a.body.error)
      }}>
        <Field label="Organisation name" value={name} onChange={setName} autoFocus />
        {error && <p className="acc-error">{error}</p>}
        <Actions><Btn type="submit">Create the organisation</Btn></Actions>
      </form>
    </AppPage>
  )
}

const inviteKey = 'archdoc.invite'
const keep = (k: string, v?: string) => {
  try {
    if (v === undefined) localStorage.removeItem(k)
    else localStorage.setItem(k, v)
  } catch {
    /* without storage, the invite's link opens it again */
  }
}
const kept = (k: string) => {
  try {
    return localStorage.getItem(k) ?? ''
  } catch {
    return ''
  }
}

/**
 * An invite: who invited whom, as what; sign in any way to accept. The token leaves the address at
 * once and waits in this browser while the person signs in, then is accepted on their return.
 */
export function InvitePage() {
  const [token] = useState(() => {
    const t = new URLSearchParams(location.hash.slice(1)).get('t')
    if (t) {
      keep(inviteKey, t)
      history.replaceState(null, '', location.pathname)
    }
    return t || kept(inviteKey)
  })
  const [inv, setInv] = useState<Invite | null>()
  const [signedIn, setSignedIn] = useState<{ name: string } | null>()
  const [error, setError] = useState<string>()
  const ways = useWays()
  const accept = useCallback(async () => {
    const a = await post<{ organisation: string; project: string }>('/invites/accept', { token })
    if (a.ok) {
      keep(inviteKey)
      keep(inviteKey + '.accepting')
      await me(true)
      location.replace(a.body.project ? `/o/${a.body.organisation}/${a.body.project}` : `/o/${a.body.organisation}`)
    } else if (a.body.state) setInv(a.body as unknown as Invite)
    else setError(a.body.error)
  }, [token])
  useEffect(() => {
    if (!token) return setInv(null)
    post<Invite>('/invites/peek', { token }).then((a) => setInv(a.body.state ? a.body : null))
    me().then((m) => setSignedIn(m.signed_in && m.user ? { name: m.user.name } : null))
  }, [token])
  // Back from signing in to accept: accepted without asking again.
  useEffect(() => {
    if (inv?.state === 'ok' && signedIn && kept(inviteKey + '.accepting')) accept()
  }, [inv, signedIn, accept])

  if (inv === undefined || signedIn === undefined) return <AuthPage><Loading /></AuthPage>
  if (inv === null || inv.state === 'unknown')
    return (
      <AuthPage>
        <Q>An invite</Q>
        <H big>There’s no such invite</H>
        <P>Open the link from the invite’s email again. If it was sent again since, only the newest link works.</P>
      </AuthPage>
    )
  const org = inv.organisation.name
  if (inv.state !== 'ok') {
    keep(inviteKey)
    return (
      <AuthPage>
        <Q>An invite</Q>
        <H big>{{ revoked: 'This invite was withdrawn', expired: 'This invite has expired', used: 'This invite was already accepted' }[inv.state]}</H>
        <P>
          {inv.state === 'revoked'
            ? `${inv.invited_by} withdrew it${inv.revoked_at ? ` on ${day(inv.revoked_at)}` : ''}.`
            : inv.state === 'expired'
              ? `Invites work once, for seven days. This one ended on ${day(inv.expires_at)}.`
              : 'Invites work once.'}
        </P>
        <P>Ask {inv.invited_by} for a new one. If you already belong to {org}, sign in as usual.</P>
        <Actions><Btn kind="secondary" href="/signin">Sign in</Btn></Actions>
      </AuthPage>
    )
  }
  const as = inv.role === 'guest' ? `a Guest on ${inv.project?.name}` : inv.role === 'admin' ? 'an Admin' : 'a Member'
  const reads = inv.role === 'guest' ? `As a Guest you can read ${inv.project?.name}’s documentation, and nothing else of ${org}.` : `As ${as} you can read every project of ${org}.`
  return (
    <AuthPage>
      <Q>An invite</Q>
      <H big>
        {inv.invited_by} invited you to {org} as {as}
      </H>
      <P>{reads}</P>
      {signedIn ? (
        <>
          <Actions><Btn onClick={accept}>Accept as {signedIn.name} →</Btn></Actions>
          <P small>Not you? <a href="/signin?next=/invite">Sign in another way</a>. The account can use another email than {inv.email}.</P>
        </>
      ) : (
        <>
          <P>Sign in to accept. Any way works, and the account can use another email than {inv.email}.</P>
          <div onClickCapture={() => keep(inviteKey + '.accepting', '1')}>
            <Providers ways={ways} next="/invite" />
            <EmailLink next="/invite" initial={inv.email} />
          </div>
        </>
      )}
      {error && <p className="acc-error">{error}</p>}
      <P small>This invite works once, until {day(inv.expires_at)}.</P>
    </AuthPage>
  )
}


/** The month's AI, under the organisation's Settings: Admins and Owners only. */
export function OrgAI({ slug }: { slug: string }) {
  const [org] = useOrg(slug)
  if (org === undefined) return <AppPage><Loading /></AppPage>
  if (org === null) return <NothingHere />
  return (
    <AIMonth
      org={org.slug}
      page={(m) => (
        <AppPage org={org} at="settings" crumb={<><a href={`/o/${org.slug}/settings`}>Settings</a> › The month’s AI</>}>
          {m ? <MonthBody m={m} orgName={org.name} /> : <><Q>What has {possessive(org.name)} AI cost this month?</Q><H>Admins and Owners see what the AI costs.</H></>}
        </AppPage>
      )}
    />
  )
}
