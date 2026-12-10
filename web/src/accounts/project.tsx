// A private project (accounts-design §3, B4–B5, B8; §4): its documentation — the shared app, read
// through the project's own endpoints — and, for Admins and Owners, its Versions, its Setup and its
// Settings; and the organisation's month of AI.

import type { FormEvent, ReactNode } from 'react'
import { useCallback, useEffect, useMemo, useState } from 'react'
import { App, ParentContext, SourceProvider } from '@archdoc/app'
import type { CIRun, Month, Publish, Setup as SetupData, Versions as VersionsData } from './api'
import { ago, clock, day, dollars, get, hostOf, monthOf, possessive, post, providerMono, providerName } from './api'
import { Actions, AppPage, Btn, Choice, Dialog, Field, H, Loading, NothingHere, Notice, P, Q, Row, Rows, Section, useSignedIn } from './ui'
import { projectSource } from '../hosted'
import type { ProjectVersion } from '../hosted'

const manages = (r: string) => r === 'owner' || r === 'admin'

function useVersions(org: string, project: string, every?: number): [VersionsData | null | undefined, () => void] {
  const [v, setV] = useState<VersionsData | null>()
  const load = useCallback(
    () => void get<VersionsData>(`/orgs/${encodeURIComponent(org)}/projects/${encodeURIComponent(project)}/versions`).then((a) => setV(a.ok ? a.body : null)),
    [org, project],
  )
  useEffect(() => {
    load()
    if (!every) return
    const t = setInterval(load, every)
    return () => clearInterval(t)
  }, [load, every])
  return [v, load]
}

/** The line a version is of: "" the default branch, else "heads/<branch>". */
const lineOf = (branch: string | undefined, def: string) => (!branch || branch === def ? '' : `heads/${branch}`)

/**
 * The documentation of one branch — the default, or /tree/<branch> — in the shared app, every view
 * as on a public repository, with the project's name and its Private mark in the bar.
 */
export function ProjectDocs({ org, project, branch }: { org: string; project: string; branch?: string }) {
  useSignedIn()
  const [v] = useVersions(org, project)
  const shown = useMemo(() => {
    if (!v) return undefined
    const ref = lineOf(branch, v.default_branch)
    return v.versions.filter((x) => x.ref === ref)
  }, [v, branch])
  const source = useMemo(() => (v && shown?.length ? projectSource(org, project, v.project.provider, shown) : undefined), [v, shown, org, project])
  const parent = useMemo(() => {
    if (!v) return undefined
    const here = branch || v.default_branch
    const branches = [...new Set(v.versions.map((x) => x.branch))].filter((b) => b !== here)
    const home = () => location.assign(`/o/${v.organisation.slug}`)
    return {
      crumbs: [{ label: v.organisation.name, open: home }],
      repo: v.project.name,
      home,
      line: {
        label: here,
        kind: 'branch' as const,
        others: branches.map((b) => ({
          label: b,
          kind: 'branch' as const,
          open: () => location.assign(b === v.default_branch ? `/o/${org}/${project}` : `/o/${org}/${project}/tree/${encodeURIComponent(b)}`),
        })),
      },
    }
  }, [v, branch, org, project])

  if (v === undefined) return <AppPage><Loading /></AppPage>
  if (v === null) return <NothingHere />
  if (!source || !parent) {
    if (manages(v.organisation.role) && !branch) {
      location.replace(`/o/${org}/${project}/setup`)
      return <AppPage><Loading /></AppPage>
    }
    return (
      <AppPage org={{ slug: v.organisation.slug, name: v.organisation.name, personal: false, role: v.organisation.role, created_at: '' }} at="projects">
        <Q>What is {v.project.name}?</Q>
        <H>{branch ? `${branch} of ${v.project.name} has no version yet.` : `${v.project.name} has no documentation yet.`}</H>
        <P>Its CI publishes it. Once it has, it opens here.</P>
      </AppPage>
    )
  }
  const deleted = v.project.deleted_at
  // Behind on the platform (local-version §15.8): the line's last publish was refused, after the version
  // shown. Why, with Check its setup, for Admins and Owners; that it didn't go through, for everyone else.
  const line = branch || v.default_branch
  const last = v.last_publish?.[line]
  const refused =
    last?.refused && Date.parse(last.at) > Date.parse(shown![0].created_at)
      ? {
          branch: line,
          at: last.at,
          why: v.publishes?.find((p) => p.branch === line && p.outcome === 'refused')?.message,
        }
      : undefined
  return (
    <>
      {deleted && (
        <div className="acc-banner" role="status">
          {v.project.name} was deleted on {day(deleted)}. It is read-only until {day(new Date(new Date(deleted).getTime() + 30 * 86400e3).toISOString())}, then
          it and every version are gone.
        </div>
      )}
      {!deleted && Date.now() - new Date(shown![0].created_at).getTime() > 40 * 86400e3 && (
        <div className="acc-banner" role="status">
          No update in 40 days. This is {v.project.name}’s {branch || v.default_branch} as of {day(shown![0].created_at)}: its CI may have stopped running.{' '}
          {manages(v.organisation.role) && <a href={`/o/${org}/${project}/setup`}>Check its setup →</a>}
        </div>
      )}
      {!deleted && refused && (
        <div className="acc-banner" role="status">
          {refused.why ? (
            <>
              ! {refused.branch}’s last publish failed on {day(refused.at)}: {refused.why}{' '}
              <a href={`/o/${org}/${project}/setup`}>Check its setup →</a>
            </>
          ) : (
            <>
              {refused.branch}’s last publish didn’t go through on {day(refused.at)}. Admins and Owners can see why.
            </>
          )}
        </div>
      )}
      {branch && (
        <div className="acc-banner quiet" role="status">
          You’re reading {branch}, as of {ago(shown![0].created_at)} · {shown![0].commit.slice(0, 7)}. Every view shows this branch.{' '}
          <a href={`/o/${org}/${project}`}>Back to {v.default_branch}</a>
        </div>
      )}
      <SourceProvider value={source}>
        <ParentContext.Provider value={parent}>
          <App />
        </ParentContext.Provider>
      </SourceProvider>
    </>
  )
}

/** The tabs of a project's management, for Admins and Owners. */
function Manage(props: { v: VersionsData; at: 'versions' | 'setup' | 'settings'; children: ReactNode }) {
  const { v } = props
  const o = v.organisation
  const base = `/o/${o.slug}/${v.project.slug}`
  const deleted = v.project.deleted_at
  return (
    <AppPage
      org={{ slug: o.slug, name: o.name, personal: false, role: o.role, created_at: '' }}
      at="projects"
      crumb={
        <>
          <a href={`/o/${o.slug}`}>Projects</a> › {v.project.name}
        </>
      }
    >
      {deleted && <Notice title={`${v.project.name} was deleted on ${day(deleted)}. It is read-only until ${day(new Date(new Date(deleted).getTime() + 30 * 86400e3).toISOString())}, then gone.`} />}
      <div className="acc-project-head">
        <span className="acc-av">{providerMono[v.project.provider]}</span>
        <h1 className="acc-h">{v.project.name}</h1>
        <span className="acc-tag">Private</span>
        <span className="muted small">
          {providerName[v.project.provider]} · {v.project.repository}
        </span>
        {v.versions.length > 0 && (
          <a className="acc-link acc-read" href={base}>
            Read the documentation →
          </a>
        )}
      </div>
      <nav className="acc-tabs">
        {(['versions', 'setup', 'settings'] as const).map((t) => (
          <a key={t} className={`acc-tab ${props.at === t ? 'on' : ''}`} href={`${base}/${t}`}>
            {{ versions: 'Versions', setup: 'Setup', settings: 'Settings' }[t]}
          </a>
        ))}
      </nav>
      {props.children}
    </AppPage>
  )
}

/** Whether, and why, a version isn't explained, as Versions says it (accounts-design §3, B4b). */
function NotExplained({ v, org }: { v: ProjectVersion; org: string }) {
  if (v.explained || !v.not_explained) return null
  if (v.ai_skipped === 'month') {
    const back = new Date(Date.UTC(new Date(v.created_at).getUTCFullYear(), new Date(v.created_at).getUTCMonth() + 1, 1)).toISOString()
    return (
      <Notice quiet title={`Not explained yet: ${possessive(org)} AI for ${monthOf(v.created_at)} is used up.`}>
        Version {v.number} is explained when it starts again, on {day(back)}. The documentation is complete without it.{' '}
      </Notice>
    )
  }
  if (v.ai_skipped === 'paused') {
    const t = new Date(v.created_at)
    const back = new Date(Date.UTC(t.getUTCFullYear(), t.getUTCMonth(), t.getUTCDate() + 1)).toISOString()
    return (
      <Notice quiet title="Not explained yet: archdoc’s AI is paused for the rest of the day.">
        Version {v.number} is explained when it comes back, at {clock(back)}. That is archdoc’s own limit for the day, across everyone, not {possessive(org)}: its
        allowance isn’t spent. The documentation is complete without it.
      </Notice>
    )
  }
  return <Notice quiet title={`Version ${v.number}: ${v.not_explained.replace(/^not explained: /, 'not explained — ')}.`} />
}

/** What became of a publish, in one line. */
function publishLine(p: Publish, number: (run: number) => number | undefined): { label: string; sub: string; tag?: string; quiet?: boolean } {
  const at = `${p.branch || '—'}${p.commit ? ` · ${p.commit.slice(0, 7)}` : ''} · ${ago(p.at)}${p.sent_by ? ` · ${p.sent_by}` : ''}`
  if (p.outcome === 'refused') return { label: `Refused: ${p.message}`, sub: at, tag: 'refused' }
  if (p.outcome === 'same') return { label: 'The same commit again: nothing new to build', sub: at, quiet: true }
  switch (p.run_status) {
    case 'queued':
    case 'running':
      return { label: 'Received; building its documentation', sub: at, tag: 'building', quiet: true }
    case 'unchanged':
      return { label: 'No new version: its architecture is the latest’s', sub: at, quiet: true }
    case 'failed':
      return { label: `Not built: ${p.run_error ?? 'the build failed'}`, sub: at, tag: 'failed' }
    case 'done': {
      const n = p.run ? number(p.run) : undefined
      return { label: n ? `Version ${n}` : 'A version', sub: at }
    }
  }
  return { label: 'Received', sub: at }
}

/** Versions: what the project's CI published, refusals included, and what each became. */
export function ProjectVersions({ org, project }: { org: string; project: string }) {
  useSignedIn()
  const [v] = useVersions(org, project, 5000)
  if (v === undefined) return <AppPage><Loading /></AppPage>
  if (v === null) return <NothingHere />
  if (!manages(v.organisation.role)) {
    location.replace(`/o/${org}/${project}`)
    return <AppPage><Loading /></AppPage>
  }
  const latest = v.versions[0]
  const numberOf = (run: number) => v.versions.find((x) => x.id === run)?.number
  return (
    <Manage v={v} at="versions">
      <Q>What has {v.project.name} published?</Q>
      <H>
        {latest
          ? `Version ${latest.number} · current, from ${latest.branch} at ${latest.commit.slice(0, 7)}, ${ago(latest.created_at)}.`
          : 'Nothing published yet. Its setup writes the workflow that publishes it.'}
      </H>
      {latest && <NotExplained v={latest} org={v.organisation.name} />}
      {latest && <RunUnderWay run={v.ci_run} />}
      {v.versions.length > 0 && (
        <Rows head="Versions" sub="a version is kept only when the architecture changed">
          {v.versions.map((x, i) => (
            <Row
              key={x.id}
              av={String(x.number)}
              label={`Version ${x.number}${i === 0 ? ' · current' : ''}`}
              sub={`${x.branch} · ${x.commit.slice(0, 7)} · ${ago(x.created_at)}${x.started_at ? ` · built in ${Math.max(1, Math.round((new Date(x.created_at).getTime() - new Date(x.started_at).getTime()) / 1000))} s` : ''}`}
              meta={x.explained ? 'explained' : x.ai_skipped === 'not_asked' ? 'not enhanced yet' : x.not_explained ? 'not explained' : undefined}
            />
          ))}
        </Rows>
      )}
      <Rows head="Publishes" sub="newest first">
        {(v.publishes ?? []).map((p) => {
          const l = publishLine(p, numberOf)
          return <Row key={p.id} label={l.label} sub={l.sub} tag={l.tag} quietTag={l.quiet} />
        })}
      </Rows>
      {!v.publishes?.length && <P small>No publish has reached archdoc yet.</P>}
      <P small>
        A refusal of a token that proves nothing — from a CI archdoc doesn’t take, not signed by its provider, or made for someone else — can’t be tied to this
        project, so it shows only in the CI log.
      </P>
    </Manage>
  )
}

const promise =
  'Your code never leaves your CI. We receive one file that describes your architecture, with short excerpts it cites. Download it from any run and read exactly what we got.'

/** Where a run is, in one line: its branch and commit, and when. */
const fromRun = (r: CIRun) => `From ${r.branch}${r.commit ? ` at ${r.commit.slice(0, 7)}` : ''}, ${ago(r.at)}.`

/** The run's page at its CI, where there is one. */
function RunLink({ run }: { run: CIRun }) {
  if (!run.link) return null
  return (
    <>
      {' '}
      <a className="acc-link" href={run.link} target="_blank" rel="noreferrer">
        See the run →
      </a>
    </>
  )
}

/**
 * A run CI told of, before its record arrived (decisions, 10 Dec): reading the code in the CI, with the
 * moving bar — archdoc knows it started, from its started job; failed, when it sent no record; or
 * silent, a dashed box, when nothing came for half an hour. Null once its publish came, which says the
 * rest, or for a run there is nothing to say of.
 */
function RunUnderWay({ run }: { run?: CIRun }) {
  if (!run || run.state === 'arrived') return null
  if (run.state === 'failed')
    return (
      <Notice title="The run sent nothing: its generate job failed">
        {fromRun(run)} Nothing was sent to archdoc. Fix what the run’s log says, then push again or re-run it.
        <RunLink run={run} />
      </Notice>
    )
  if (run.state === 'silent')
    return (
      <Live still title="A run started, but nothing arrived.">
        {fromRun(run)} It may have been cancelled, or failed before it could say so. The next run shows here as soon as it starts.
        <RunLink run={run} />
      </Live>
    )
  return (
    <Live
      title="The run started · reading the code in your CI"
      steps={[['done', 'Started'], ['now', 'Reading the code'], ['next', 'Arrived'], ['next', 'Building'], ['next', 'Opens here']]}
    >
      {fromRun(run)} Your CI reads the code and sends one file; it is built here as soon as it arrives.
      <RunLink run={run} />
    </Live>
  )
}

/**
 * Before the first version: where the last run is. Started and reading the code in the CI; arrived and
 * being built — waiting for the worker, then building; failed, refused, or none yet.
 */
function Arriving({ latest, run }: { latest?: Publish; run?: CIRun }) {
  const under = RunUnderWay({ run })
  if (under) return under
  // Nothing yet: no run has said it started, and no publish arrived — so no moving bar, which would say
  // something is happening; a box with a dashed edge, and what to do instead. A workflow older than the
  // started job shows its run only when its publish arrives.
  if (!latest)
    return (
      <Live still title="No run has started yet.">
        Commit the workflow below, or run it again from your CI. The run shows here as soon as it starts, and is built as soon as its record arrives.
      </Live>
    )
  const from = `From ${latest.branch} at ${latest.commit.slice(0, 7)}, ${ago(latest.at)}.`
  if (latest.outcome === 'refused') {
    return (
      <Notice title="The last publish was refused">
        {from} {latest.message}
      </Notice>
    )
  }
  if (latest.run_status === 'failed') {
    return (
      <Notice title="The first publish arrived, but its build failed">
        {from} {latest.run_error} The next publish builds it again.
      </Notice>
    )
  }
  const waiting = latest.run_status === 'queued' || !latest.run_status
  return (
    <Live
      title="The first publish arrived · building it"
      steps={
        waiting
          ? [['done', 'Arrived'], ['now', 'Waiting for the worker'], ['next', 'Building'], ['next', 'Opens here']]
          : [['done', 'Arrived'], ['done', 'Picked up'], ['now', 'Building'], ['next', 'Opens here']]
      }
    >
      {from} {waiting ? 'It waits for the worker to start building it.' : 'Building the documentation from it — usually well under a minute; it opens here when it’s done.'}
    </Live>
  )
}

type Step = ['done' | 'now' | 'next', string]

/**
 * Setup's wait, where it is (Accounts, Setup before the first version): what happened, in a pale box;
 * the four steps — done filled with ✓, the current one bold on a solid ring, those to come muted on a
 * dashed one; and a moving bar along the box's bottom edge while archdoc works. Nothing yet is the
 * same box, its edge dashed, with no steps and no bar.
 */
function Live(props: { title: string; still?: boolean; steps?: Step[]; children: ReactNode }) {
  return (
    <div className={`acc-live ${props.still ? 'still' : ''}`} role="status" aria-busy={!props.still}>
      <h1 className="acc-live-title">{props.title}</h1>
      <p className="acc-live-text">{props.children}</p>
      {props.steps && (
        <ol className="acc-steps" aria-label="Where it is">
          {props.steps.map(([k, l]) => (
            <li key={l} className={`acc-step ${k}`} aria-current={k === 'now' ? 'step' : undefined}>
              <span className="acc-step-mark" aria-hidden="true">
                {k === 'done' ? '✓' : ''}
              </span>
              {l}
            </li>
          ))}
        </ol>
      )}
      {!props.still && (
        <span className="acc-live-bar" aria-hidden="true">
          <span />
        </span>
      )}
    </div>
  )
}

/** Setup: the workflow that publishes, for the project's provider; waiting, live, for the first publish. */
export function ProjectSetup({ org, project }: { org: string; project: string }) {
  useSignedIn()
  const [v] = useVersions(org, project, 4000)
  const [s, setS] = useState<SetupData | null>()
  const [tab, setTab] = useState<string>()
  const [copied, setCopied] = useState<string>()
  useEffect(() => {
    get<SetupData>(`/orgs/${encodeURIComponent(org)}/projects/${encodeURIComponent(project)}/setup`).then((a) => setS(a.ok ? a.body : null))
  }, [org, project, v?.project.repository_id])
  if (v === undefined || s === undefined) return <AppPage><Loading /></AppPage>
  if (v === null || s === null) return <NothingHere />
  const shown = s.workflows.find((w) => w.provider === (tab ?? s.provider)) ?? s.workflows[0]
  const first = v.versions[v.versions.length - 1]
  const kind = s.provider === 'bitbucket' ? 'UUID' : 'id'
  return (
    <Manage v={v} at="setup">
      <Q>How does {v.project.name} publish?</Q>
      {first ? (
        <Notice quiet title="The first publish arrived" actions={<Btn href={`/o/${org}/${project}`}>Read the documentation →</Btn>}>
          Version 1, from {first.branch} at {first.commit.slice(0, 7)}, {ago(first.created_at)}. Read from the code alone; Enhance with AI, in its
          documentation, writes the rest when an Admin or Owner asks.
        </Notice>
      ) : (
        <Arriving latest={v.publishes?.[0]} run={v.ci_run} />
      )}
      {s.bound && (
        <Row
          av={providerMono[s.provider]}
          label="Bound to"
          sub={`${hostOf[s.provider]}/${s.repository} · ${kind} ${s.repository_id}`}
          meta={`since ${day(s.bound_at!)}, by its first publish`}
        />
      )}
      {!s.bound && (
        <P>
          Add this file to {hostOf[s.provider]}/{s.repository} and push to {s.branch}. The first publish binds the project to the repository; from then on only it can
          publish here.
        </P>
      )}
      <div className="acc-tabs small">
        {s.workflows.map((w) => (
          <button key={w.provider} className={`acc-tab ${w.provider === shown.provider ? 'on' : ''}`} onClick={() => setTab(w.provider)}>
            {providerName[w.provider]}
            {w.provider === 'gitlab' ? ' (gitlab.com)' : ''}
          </button>
        ))}
      </div>
      <div className="acc-code">
        <div className="acc-code-head">
          <span className="mono">{shown.file}</span>
          <Btn
            kind="secondary"
            onClick={() => navigator.clipboard?.writeText(shown.text).then(() => setCopied(shown.file), () => setCopied(undefined))}
          >
            {copied === shown.file ? 'Copied' : 'Copy'}
          </Btn>
        </div>
        <pre className="mono">{shown.text}</pre>
      </div>
      {shown.provider === 'gitlab' && <P small>Self-managed GitLab isn’t supported yet.</P>}
      {shown.provider === 'bitbucket' && <P small>Bitbucket’s token names the repository by UUID, which the first publish binds.</P>}
      <Section>What its jobs do</Section>
      <Rows>
        <Row label="started" sub="Checks out nothing and sends no file. It asks the CI for a token made for archdoc, and says the run started, so this page shows it at once." />
        <Row label="generate" sub="Checks out the code with read-only access and runs archdoc on it, offline. It keeps .archdoc/record.json as an artifact of the run; it can send nothing anywhere." />
        <Row label="publish" sub="Checks out nothing. It takes that file, asks the CI for a token made for archdoc alone, and sends the file with it — or, when generate failed, says the run sent nothing." />
      </Rows>
      <P small>
        {promise} <a href="/trust">What the file holds, field by field</a>
      </P>
      <Row label="The project id" sub={<span className="mono">{s.project}</span>} meta="The workflow names it. An address, not a secret: it grants nothing." />
    </Manage>
  )
}

/** Settings: which branches publish, the name, and deleting the project. */
export function ProjectSettings({ org, project }: { org: string; project: string }) {
  useSignedIn()
  const [v, load] = useVersions(org, project)
  const [others, setOthers] = useState<string>()
  const [rename, setRename] = useState('')
  const [dialog, setDialog] = useState(false)
  const [confirm, setConfirm] = useState('')
  const [note, setNote] = useState<string>()
  const [error, setError] = useState<string>()
  const [open, setOpen] = useState<boolean>()
  if (v === undefined) return <AppPage><Loading /></AppPage>
  if (v === null) return <NothingHere />
  const base = `/orgs/${org}/projects/${project}`
  const del = !!v.project.deleted_at
  const branches = others ?? v.project.other_branches.join(', ')
  const showOthers = open ?? v.project.other_branches.length > 0
  const save = async (list: string[]) => {
    const a = await post<{ branches: string[] }>(`${base}/branches`, { branches: list })
    if (a.ok) {
      setNote(a.body.branches.length ? `${a.body.branches.join(', ')} publish too.` : 'Only the default branch publishes.')
      setError(undefined)
      setOthers(undefined)
      load()
    } else setError(a.body.error)
  }
  const setShowOthers = (x: boolean) => {
    setOpen(x)
    if (!x && v.project.other_branches.length) save([])
  }
  return (
    <Manage v={v} at="settings">
      <Q>What can change about {v.project.name}?</Q>
      <H>{del ? `Nothing can change while ${v.project.name} is deleted.` : `${v.project.name}, since ${day(v.project.bound_at ?? new Date().toISOString())}.`}</H>
      {note && <Notice quiet title={note} />}
      {error && <Notice title={error} />}
      {!del && (
        <>
          <Section>Branches that publish</Section>
          <Row label={v.default_branch || 'main'} sub="The default branch: the one its first publish came from. It always publishes." tag="default" quietTag />
          <Choice
            label=""
            value={showOthers ? 'yes' : 'no'}
            onChange={(x) => setShowOthers(x === 'yes')}
            items={[
              { value: 'no', label: 'Only the default branch' },
              { value: 'yes', label: 'Publish other branches too', says: 'Each is documented on its own, with its own history. Pull requests never publish.' },
            ]}
          />
          {showOthers && (
            <form
              className="acc-form"
              onSubmit={(e: FormEvent) => {
                e.preventDefault()
                save(branches.split(',').map((b) => b.trim()).filter(Boolean))
              }}
            >
              <Field label="Branches, separated by commas" value={branches} onChange={setOthers} mono />
              <Actions>
                <Btn kind="secondary" type="submit">Save the branches</Btn>
              </Actions>
            </form>
          )}
          <Section>Name</Section>
          <form
            className="acc-form"
            onSubmit={async (e) => {
              e.preventDefault()
              const a = await post<{ slug: string }>(`${base}/rename`, { name: rename })
              if (a.ok) location.replace(`/o/${org}/${a.body.slug}/settings`)
              else setError(a.body.error)
            }}
          >
            <Field label="Project name" value={rename || v.project.name} onChange={setRename} hint="Its address changes with it." />
            <Actions>
              <Btn kind="secondary" type="submit">Rename</Btn>
            </Actions>
          </form>
          <Section>Export</Section>
          <Row
            label="Every version"
            sub={`${v.versions.length} ${v.versions.length === 1 ? 'version' : 'versions'}, each its record and its documentation, in one archive.`}
            actions={<Btn kind="secondary" href={`/api${base}/export`}>Download</Btn>}
          />
          <Section>Delete</Section>
          <Row
            label={`Delete ${v.project.name}`}
            sub="Its documentation turns read-only for 30 days, then it and every version are deleted. New publishes are refused at once."
            actions={<Btn kind="danger" onClick={() => setDialog(true)}>Delete…</Btn>}
          />
        </>
      )}
      {del && (
        <>
          <P>Its versions can still be exported until it is gone.</P>
          <Section>Export</Section>
          <Row
            label="Every version"
            sub={`${v.versions.length} ${v.versions.length === 1 ? 'version' : 'versions'}, each its record and its documentation, in one archive.`}
            actions={<Btn kind="secondary" href={`/api${base}/export`}>Download</Btn>}
          />
        </>
      )}
      {dialog && (
        <Dialog
          title={`Delete ${v.project.name}?`}
          onClose={() => setDialog(false)}
          actions={
            <>
              <Btn
                kind="danger"
                busy={confirm !== v.project.name}
                onClick={async () => {
                  const a = await post(`${base}/delete`, { confirm })
                  setDialog(false)
                  if (a.ok) load()
                  else setError(a.body.error)
                }}
              >
                Delete {v.project.name}
              </Btn>
              <Btn kind="link" onClick={() => setDialog(false)}>Cancel</Btn>
            </>
          }
        >
          <P>It turns read-only for 30 days, then it and every version are deleted. Type its name to confirm.</P>
          <Field label="Project name" value={confirm} onChange={setConfirm} mono />
        </Dialog>
      )}
    </Manage>
  )
}

/** The month's AI: what the organisation's private projects cost, for its Admins and Owners. */
export function AIMonth({ org, page }: { org: string; page: (m: Month | null) => ReactNode }) {
  useSignedIn()
  const [m, setM] = useState<Month | null>()
  useEffect(() => void get<Month>(`/orgs/${encodeURIComponent(org)}/ai`).then((a) => setM(a.ok ? a.body : null)), [org])
  if (m === undefined) return <AppPage><Loading /></AppPage>
  return <>{page(m)}</>
}

/** The month's page itself, inside the organisation's frame. */
export function MonthBody({ m, orgName }: { m: Month; orgName: string }) {
  const paid = m.questions.count - m.questions.from_memory
  return (
    <>
      <Q>What has {possessive(orgName)} AI cost this month?</Q>
      <H>
        {m.used_up
          ? `${dollars(m.spent)} of ${dollars(m.limit)} this month: ${possessive(orgName)} AI for ${monthOf(m.starts)} is used up.`
          : `${dollars(m.spent)} of ${dollars(m.limit)} this month.`}
      </H>
      <P>
        {m.used_up
          ? `It starts again on ${day(m.resets)}. Until then, versions publish and read without their explanations, questions wait, and answers already given still open, free. On ${day(m.resets)} the newest version of each branch is explained, the default branch first.`
          : `It starts again on ${day(m.resets)}, at ${dollars(m.limit)}. archdoc pays for it while there is no subscription.`}
      </P>
      {m.paused_until && (
        <Notice quiet title={`archdoc’s AI is paused everywhere until ${clock(m.paused_until)}.`}>That is archdoc’s own limit for the day, not {possessive(orgName)}: its allowance isn’t spent.</Notice>
      )}
      <Section>What it went on</Section>
      <Rows>
        <Row
          label={`Explanations: ${dollars(m.explanations.cost)}`}
          sub={`${m.explanations.count} ${m.explanations.count === 1 ? 'version' : 'versions'} explained. A version is explained when its architecture changes; one that changes nothing costs nothing.`}
        />
        <Row
          label={`Questions: ${dollars(m.questions.cost)}`}
          sub={`${m.questions.count} asked. ${m.questions.from_memory} were answered from memory, for free; the other ${paid} cost ${dollars(m.questions.cost)}.`}
        />
      </Rows>
      {m.projects.length > 0 && (
        <>
          <Section>By project</Section>
          <Rows>
            {m.projects.map((p) => (
              <Row key={p.name} av={providerMono[p.provider]} label={p.name} meta={`${dollars(p.cost)} this month`} />
            ))}
          </Rows>
        </>
      )}
      <Section>Limits that aren’t {possessive(orgName)}</Section>
      <Notice quiet title={`These don’t spend ${possessive(orgName)} ${dollars(m.limit)}`}>
        Each person asks up to {m.other_limits.person_questions} questions a day, in all their organisations. A question that would cost more than{' '}
        {Math.round(m.other_limits.question * 100)}¢ isn’t sent: archdoc asks for one part instead, and nothing is spent. archdoc’s own AI pauses everywhere when its daily
        limit is reached, until the day ends at {clock(new Date(Date.UTC(2000, 0, 2)).toISOString())} your time.
      </Notice>
      <P small>Counted from what each explanation and question cost, never from estimates, by months and days in UTC. Members and Guests don’t see these amounts.</P>
    </>
  )
}
