// The emails a person gets (accounts-design §3, B8): some always; their organisations', for those who
// manage them, chosen — two switches, and "Stop for <project>" each.

import { useCallback, useEffect, useState } from 'react'
import { get, post } from './api'
import type { Provider } from './api'
import { AppPage, Btn, H, Loading, Notice, P, providerMark, Q, Row, Rows, Section, useSignedIn } from './ui'

interface Emails {
  refused: boolean
  stale: boolean
  manages: boolean
  projects: { id: string; name: string; slug: string; provider: Provider; organisation: { name: string; slug: string }; muted: boolean }[]
}

function Switch(props: { label: string; says: string; on: boolean; onChange: (on: boolean) => void }) {
  return (
    <div className="acc-row acc-switch-row">
      <div className="acc-row-main">
        <div className="acc-row-label">{props.label}</div>
        <div className="acc-row-sub">{props.says}</div>
      </div>
      <button role="switch" aria-checked={props.on} aria-label={props.label} className={`acc-switch ${props.on ? 'on' : ''}`} onClick={() => props.onChange(!props.on)}>
        <span />
      </button>
    </div>
  )
}

export function EmailSettings() {
  useSignedIn()
  const [e, setE] = useState<Emails | null>()
  const [error, setError] = useState<string>()
  const load = useCallback(() => void get<Emails>('/me/emails').then((a) => setE(a.ok ? a.body : null)), [])
  useEffect(load, [load])
  if (e === undefined) return <AppPage><Loading /></AppPage>
  if (e === null) return <AppPage><Notice title="Your email settings couldn’t be read." /></AppPage>
  const set = async (change: Partial<Pick<Emails, 'refused' | 'stale'>>) => {
    const a = await post('/me/emails', change)
    if (a.ok) load()
    else setError(a.body.error)
  }
  const mute = async (id: string, muted: boolean) => {
    const a = await post(`/me/emails/projects/${id}`, { muted })
    if (a.ok) load()
    else setError(a.body.error)
  }
  return (
    <AppPage crumb={<><a href="/account">Account settings</a> › Emails</>}>
      <Q>Which emails does archdoc send you?</Q>
      <H>{e.manages ? 'Sign-in links and invites always come. What your organisations send, you choose.' : 'Sign-in links and invites. Nothing else.'}</H>
      {error && <Notice title={error} />}
      <Section>Always</Section>
      <Rows>
        <Row label="Sign-in links" sub="When you ask for one. Each works once, for 15 minutes." />
        <Row label="Invites" sub="When someone invites you to an organisation or a project." />
        <Row label="Your account changing" sub="A way in added or removed; every session signed out; the account deleted." />
      </Rows>
      {e.manages ? (
        <>
          <Section>The projects you manage</Section>
          <div className="acc-rows-list">
            <Switch label="A publish was refused" says="The first refusal in a row for a project. The next comes only after a publish succeeds." on={e.refused} onChange={(on) => set({ refused: on })} />
            <Switch label="A project stopped updating" says="Once, when a project has had no new version for 40 days." on={e.stale} onChange={(on) => set({ stale: on })} />
          </div>
          <Rows head="Per project" sub="what each sends you">
            {e.projects.map((p) => (
              <Row
                key={p.id}
                av={providerMark(p.provider)}
                label={p.name}
                sub={
                  p.muted
                    ? 'Nothing from this project'
                    : [e.refused ? 'refused publishes' : '', e.stale ? 'no update in 40 days' : ''].filter(Boolean).join(' · ') || 'Nothing: both are off above'
                }
                meta={p.organisation.name}
                actions={
                  <Btn kind="link" onClick={() => mute(p.id, !p.muted)}>
                    {p.muted ? 'Send again' : `Stop for ${p.name}`}
                  </Btn>
                }
              />
            ))}
          </Rows>
          {e.projects.length === 0 && <P small>No project yet in the organisations you manage.</P>}
        </>
      ) : (
        <Notice quiet title="Nothing else comes from your organisations">Refused publishes and stale projects go to their Admins and Owners, who can fix them.</Notice>
      )}
    </AppPage>
  )
}
