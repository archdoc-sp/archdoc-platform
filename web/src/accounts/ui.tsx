// The pieces every account screen is made of (accounts-design §1): one question per screen, in small
// capitals above its answer; rows; notices; what a role may not do absent, never disabled.

import type { ReactNode } from 'react'
import { useEffect, useRef, useState } from 'react'
import { AccountButton, BrandLockup, ThemeButton } from '@archdoc/app'
import type { Org, Role } from './api'
import { me } from '../hosted'
import type { Me } from '../hosted'

export const Q = ({ children }: { children: ReactNode }) => <div className="acc-q">{children}</div>
export const H = ({ children, big }: { children: ReactNode; big?: boolean }) => <h1 className={`acc-h ${big ? 'big' : ''}`}>{children}</h1>
export const P = ({ children, small }: { children: ReactNode; small?: boolean }) => <p className={small ? 'acc-p small muted' : 'acc-p'}>{children}</p>
export const Section = ({ children }: { children: ReactNode }) => <h2 className="acc-section">{children}</h2>
export const Actions = ({ children }: { children: ReactNode }) => <div className="acc-acts">{children}</div>

export function Notice(props: { title: string; children?: ReactNode; quiet?: boolean; actions?: ReactNode }) {
  return (
    <div className={`acc-notice ${props.quiet ? 'quiet' : ''}`} role="status">
      <div className="acc-notice-title">{props.title}</div>
      {props.children && <div className="acc-notice-text">{props.children}</div>}
      {props.actions && <Actions>{props.actions}</Actions>}
    </div>
  )
}

export function Rows(props: { head?: string; sub?: string; children: ReactNode }) {
  return (
    <div className="acc-rows">
      {props.head && (
        <div className="acc-rows-head">
          {props.head} {props.sub && <span className="muted">· {props.sub}</span>}
        </div>
      )}
      <div className="acc-rows-list">{props.children}</div>
    </div>
  )
}

export function Row(props: { av?: string; label: ReactNode; sub?: ReactNode; meta?: ReactNode; tag?: string; quietTag?: boolean; actions?: ReactNode; big?: boolean }) {
  return (
    <div className={`acc-row ${props.big ? 'big' : ''}`}>
      {props.av !== undefined && <span className="acc-av">{props.av}</span>}
      <div className="acc-row-main">
        <div className="acc-row-label">
          {props.label}
          {props.tag && <span className={`acc-tag ${props.quietTag ? 'quiet' : ''}`}>{props.tag}</span>}
        </div>
        {props.sub && <div className="acc-row-sub">{props.sub}</div>}
        {props.meta && <div className="acc-row-meta">{props.meta}</div>}
      </div>
      {props.actions && <div className="acc-row-acts">{props.actions}</div>}
    </div>
  )
}

export function Field(props: { label: string; value: string; onChange: (v: string) => void; type?: string; hint?: string; mono?: boolean; autoFocus?: boolean; placeholder?: string }) {
  return (
    <label className="acc-field">
      <span className="acc-field-label">{props.label}</span>
      <input
        className={props.mono ? 'mono' : ''}
        type={props.type ?? 'text'}
        value={props.value}
        autoFocus={props.autoFocus}
        placeholder={props.placeholder}
        onChange={(e) => props.onChange(e.target.value)}
      />
      {props.hint && <span className="acc-field-hint">{props.hint}</span>}
    </label>
  )
}

export function Choice<T extends string>(props: { label: string; value: T; items: { value: T; label: string; says?: string }[]; onChange: (v: T) => void }) {
  return (
    <div className="acc-choice" role="radiogroup" aria-label={props.label}>
      <span className="acc-field-label">{props.label}</span>
      {props.items.map((i) => (
        <button key={i.value} type="button" role="radio" aria-checked={props.value === i.value} className={`acc-choice-item ${props.value === i.value ? 'on' : ''}`} onClick={() => props.onChange(i.value)}>
          <span className="acc-choice-label">{i.label}</span>
          {i.says && <span className="acc-choice-says">{i.says}</span>}
        </button>
      ))}
    </div>
  )
}

/** A question asked before something that can't be taken back, or a form of its own. */
export function Dialog(props: { title: string; children: ReactNode; actions: ReactNode; onClose: () => void }) {
  const box = useRef<HTMLDivElement>(null)
  useEffect(() => {
    const esc = (e: KeyboardEvent) => e.key === 'Escape' && props.onClose()
    document.addEventListener('keydown', esc)
    box.current?.querySelector<HTMLElement>('input, button')?.focus()
    return () => document.removeEventListener('keydown', esc)
  }, [props])
  return (
    <div className="acc-dialog-back" onMouseDown={(e) => e.target === e.currentTarget && props.onClose()}>
      <div className="acc-dialog" role="dialog" aria-modal="true" aria-label={props.title} ref={box}>
        <h2 className="acc-dialog-title">{props.title}</h2>
        {props.children}
        <Actions>{props.actions}</Actions>
      </div>
    </div>
  )
}

export function Btn(props: { children: ReactNode; onClick?: () => void; kind?: 'primary' | 'secondary' | 'link' | 'danger'; href?: string; busy?: boolean; type?: 'button' | 'submit' }) {
  const cls = { primary: 'btn btn-ink', secondary: 'btn btn-outline', link: 'acc-link', danger: 'btn acc-danger' }[props.kind ?? 'primary']
  if (props.href)
    return (
      <a className={cls} href={props.href}>
        {props.children}
      </a>
    )
  return (
    <button className={cls} type={props.type ?? 'button'} onClick={props.onClick} disabled={props.busy}>
      {props.children}
    </button>
  )
}

/** The pages before anyone is signed in: sign in, the link's page, an invite. */
export function AuthPage({ children }: { children: ReactNode }) {
  return (
    <div className="acc">
      <header className="topbar">
        {/* The lockup alone in its bar, with nothing after it to divide from (Accounts, sign in). */}
        <BrandLockup href="/" className="acc-brand-alone" />
        <div className="topbar-spacer" />
        <ThemeButton />
      </header>
      <main className="acc-auth">{children}</main>
    </div>
  )
}

/** The signed-in pages: the bar, with the organisation and its menu where there is one. */
export function AppPage(props: { org?: Org; at?: 'projects' | 'people' | 'audit' | 'settings'; crumb?: ReactNode; children: ReactNode }) {
  return (
    <div className="acc">
      <header className="topbar">
        <BrandLockup href="/" />
        <OrgSwitcher current={props.org?.slug} />
        {props.org && <OrgNav org={props.org} at={props.at} />}
        <div className="topbar-spacer" />
        <ThemeButton />
        <AccountButton />
      </header>
      <main className="acc-main">
        {props.crumb && <div className="acc-crumb">{props.crumb}</div>}
        {props.children}
      </main>
    </div>
  )
}

const manages = (r: Role) => r === 'owner' || r === 'admin'

/** Projects · People · Audit log · Settings — as the role allows; a Guest has Projects alone. */
function OrgNav({ org, at }: { org: Org; at?: string }) {
  const items: [string, string, string][] = [['projects', 'Projects', `/o/${org.slug}`]]
  if (org.role !== 'guest') items.push(['people', 'People', `/o/${org.slug}/people`])
  if (manages(org.role)) items.push(['audit', 'Audit log', `/o/${org.slug}/audit`], ['settings', 'Settings', `/o/${org.slug}/settings`])
  return (
    <nav className="acc-orgnav">
      {items.map(([k, label, href]) => (
        <a key={k} className={`acc-orgnav-item ${at === k ? 'on' : ''}`} href={href} aria-current={at === k ? 'page' : undefined}>
          {label}
        </a>
      ))}
    </nav>
  )
}

const roleNames = { owner: 'Owner', admin: 'Admin', member: 'Member', guest: 'Guest' } as const

/** An organisation's tile: the first letters of its first two words, "Acme Labs" → "AL". */
const tileOf = (name: string) =>
  name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((w) => w[0]!.toUpperCase())
    .join('')

/** The organisation switcher: the personal space first, then the others; and a new one. */
function OrgSwitcher({ current }: { current?: string }) {
  const [m, setM] = useState<Me>()
  const [open, setOpen] = useState(false)
  const anchor = useRef<HTMLDivElement>(null)
  useEffect(() => void me().then(setM), [])
  useEffect(() => {
    if (!open) return
    const away = (e: MouseEvent) => anchor.current && !anchor.current.contains(e.target as Node) && setOpen(false)
    document.addEventListener('mousedown', away)
    return () => document.removeEventListener('mousedown', away)
  }, [open])
  const orgs = m?.organisations ?? []
  if (!m?.signed_in) return null
  const here = orgs.find((o) => o.slug === current)
  return (
    <div className="pop-anchor" ref={anchor}>
      {/* Accounts: the organisation's square tile, its name and your role in it, in one bordered button. */}
      <button className={`acc-switcher ${open ? 'on' : ''}`} onClick={() => setOpen(!open)} aria-expanded={open} aria-label="Switch organisation">
        {here && (
          <span className={`acc-switcher-tile ${here.personal ? 'personal' : ''}`} aria-hidden="true">
            {here.personal ? (m.user?.initials ?? '') : tileOf(here.name)}
          </span>
        )}
        <span className="acc-switcher-name">{here ? (here.personal ? 'Your personal space' : here.name) : 'Your organisations'}</span>
        {here && <span className="acc-switcher-role">{here.personal ? 'personal' : roleNames[here.role]}</span>}
        <svg aria-hidden="true" width="10" height="10" viewBox="0 0 12 12" fill="none" stroke="currentColor" strokeWidth="1.5">
          <path d="M3 4.5l3 3 3-3" />
        </svg>
      </button>
      {open && (
        <div className="pop more-pop acc-switcher-pop">
          {orgs.map((o) => (
            <a key={o.slug} className="more-item" href={`/o/${o.slug}`}>
              <span className="more-label">{o.personal ? 'Your personal space' : o.name}</span>
              <span className="more-right">{o.personal ? '' : roleNames[o.role]}</span>
            </a>
          ))}
          <a className="more-item acc-switcher-new" href="/o/new">
            <span className="more-label">Create an organisation</span>
          </a>
        </div>
      )}
    </div>
  )
}

/** Signed in, or sent to sign in and brought back here. */
export function useSignedIn(): Me | undefined {
  const [m, setM] = useState<Me>()
  useEffect(() => {
    me().then((x) => {
      if (!x.signed_in) location.replace(`/signin?next=${encodeURIComponent(location.pathname + location.search)}`)
      else setM(x)
    })
  }, [])
  return m
}

export function Loading() {
  return <div className="acc-loading muted">Loading…</div>
}

/** What someone without access sees: word for word what nothing there shows (accounts-design §2). */
export function NothingHere() {
  return (
    <AppPage>
      <Q>Not found</Q>
      <H>There’s nothing here.</H>
      <P>The address may be mistyped, or what it named was deleted.</P>
      <Actions>
        <Btn kind="secondary" href="/">
          Go to archdoc
        </Btn>
      </Actions>
    </AppPage>
  )
}
