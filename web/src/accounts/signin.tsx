// Signing in (accounts-design §3, "B2 — Sign-in"): the ways in, the email link and its page, and
// what went wrong; then Account settings. Every word as the design gives it.

import type { FormEvent } from 'react'
import { useEffect, useState } from 'react'
import { get, post, providerMono, providerName } from './api'
import { Actions, AppPage, AuthPage, Btn, Dialog, Field, H, Loading, Notice, P, Q, Row, Rows, Section, useSignedIn } from './ui'
import { me } from '../hosted'

type Ways = { github: boolean; gitlab: boolean; bitbucket: boolean; email: boolean }

export function useWays(): Ways | undefined {
  const [w, setW] = useState<Ways>()
  useEffect(() => void get<Ways>('/auth/ways').then((a) => setW(a.ok ? a.body : { github: false, gitlab: false, bitbucket: false, email: true })), [])
  return w
}

/** "Continue with GitHub", for each provider this archdoc offers. */
export function Providers(props: { ways?: Ways; next: string; add?: boolean; only?: string[] }) {
  const offered = (['github', 'gitlab', 'bitbucket'] as const).filter((p) => props.ways?.[p] && (!props.only || props.only.includes(p)))
  if (!offered.length) return null
  return (
    <div className="acc-providers">
      {offered.map((p) => (
        <a key={p} className="acc-provider" href={`/api/auth/${p}/start?next=${encodeURIComponent(props.next)}${props.add ? '&add=1' : ''}`}>
          <span className="acc-av">{providerMono[p]}</span> Continue with {providerName[p]}
        </a>
      ))}
    </div>
  )
}

/** "Email me a sign-in link", and, once asked, "Check your email". */
export function EmailLink(props: { next: string; initial?: string; label?: string; primary?: boolean; onSent?: (email: string) => void }) {
  const [email, setEmail] = useState(props.initial ?? '')
  const [sent, setSent] = useState<string>()
  const [error, setError] = useState<string>()
  const [busy, setBusy] = useState(false)
  const ask = async (e?: FormEvent) => {
    e?.preventDefault()
    setBusy(true)
    const a = await post<{ email: string }>('/auth/email', { email, next: props.next })
    setBusy(false)
    if (!a.ok) return setError(a.body.error)
    setError(undefined)
    setSent(a.body.email)
    props.onSent?.(a.body.email)
  }
  if (sent)
    return (
      <div className="acc-check">
        <div className="acc-check-icon" aria-hidden="true">
          ✉
        </div>
        <Q>Check your email</Q>
        <H big>A sign-in link is on its way to {sent}</H>
        <P>It works once, for fifteen minutes. Open it on this device or another.</P>
        <Actions>
          <Btn kind="link" onClick={() => setSent(undefined)}>
            Use another email
          </Btn>
        </Actions>
        <P small>Nothing arrived? Check your spam folder. You can ask for a new link in a minute.</P>
      </div>
    )
  return (
    <form className="acc-email" onSubmit={ask}>
      <Field label="Your email" type="email" value={email} onChange={setEmail} />
      {error && <p className="acc-error">{error}</p>}
      <Actions>
        <Btn kind={props.primary ? 'primary' : 'secondary'} type="submit" busy={busy}>
          ✉ {props.label ?? 'Email me a sign-in link'}
        </Btn>
      </Actions>
    </form>
  )
}

export function SignIn() {
  const ways = useWays()
  const q = new URLSearchParams(location.search)
  const next = q.get('next') ?? ''
  const problem = q.get('problem')
  const way = providerName[q.get('way') ?? 'github'] ?? 'GitHub'
  const [checking, setChecking] = useState(false)
  useEffect(() => {
    // Signed in already: on to where they were going.
    me().then((m) => m.signed_in && !problem && location.replace(next || `/o/${m.organisations?.[0]?.slug ?? ''}`))
  }, [next, problem])

  if (problem === 'exists') {
    const email = q.get('email') ?? ''
    return (
      <AuthPage>
        <Q>Sign in</Q>
        <H big>An account with {email} already exists</H>
        <P>You signed in with {way}, and its email matches an account that signs in another way. archdoc doesn’t join accounts on its own.</P>
        <ol className="acc-steps">
          <li>Sign in the way you usually do.</li>
          <li>In Account settings, choose Add {way}.</li>
        </ol>
        <Providers ways={ways} next={next} only={['github', 'gitlab', 'bitbucket'].filter((p) => providerName[p] !== way)} />
        <EmailLink next={next} initial={email} />
        <P small>Nothing was created and nothing was linked.</P>
      </AuthPage>
    )
  }
  if (problem === 'cancelled' || problem === 'failed' || problem === 'unavailable') {
    return (
      <AuthPage>
        <Q>Sign in</Q>
        <H big>{way} didn’t sign you in</H>
        <P>
          {problem === 'unavailable'
            ? `Signing in with ${way} isn’t set up on this archdoc. An email link works.`
            : `Cancel was pressed on ${way}’s page, or ${way} couldn’t answer. Nothing was shared with archdoc.`}
        </P>
        <Providers ways={ways} next={next} />
        <EmailLink next={next} />
      </AuthPage>
    )
  }
  return (
    <AuthPage>
      {!checking && (
        <>
          <Q>Sign in</Q>
          <H big>Sign in to archdoc</H>
          <P>archdoc asks only who you are, never for your repositories. Your team’s CI sends us the documentation.</P>
          <Providers ways={ways} next={next} />
          {ways && (ways.github || ways.gitlab || ways.bitbucket) && <div className="acc-or">or</div>}
        </>
      )}
      <EmailLink next={next} onSent={() => setChecking(true)} />
      {!checking && <P small>No password, ever. Reading a public repository needs no account.</P>}
    </AuthPage>
  )
}

/** The link's page: one button, a POST, so a scanner that fetches the link signs no one in. */
export function LinkPage() {
  // Read once: the address is cleaned of them on the first render.
  const [{ token, next }] = useState(() => {
    const hash = new URLSearchParams(location.hash.slice(1))
    return { token: hash.get('t') ?? '', next: hash.get('next') ?? '' }
  })
  const [email, setEmail] = useState<string | null>()
  const [busy, setBusy] = useState(false)
  useEffect(() => {
    // The token leaves the address bar, and so the history.
    history.replaceState(null, '', location.pathname)
    post<{ email: string }>('/auth/email/peek', { token }).then((a) => setEmail(a.ok ? a.body.email : null))
  }, [token])
  if (email === undefined) return <AuthPage><Loading /></AuthPage>
  if (email === null)
    return (
      <AuthPage>
        <Q>Your sign-in link</Q>
        <H big>This link can’t be used any more</H>
        <P>Sign-in links work once, for fifteen minutes. This one was used, or its time ran out.</P>
        <EmailLink next={next} label="Email me a new link" primary />
        <Actions>
          <Btn kind="link" href="/signin">
            Other ways to sign in
          </Btn>
        </Actions>
      </AuthPage>
    )
  const go = async () => {
    setBusy(true)
    const a = await post<{ next: string }>('/auth/email/confirm', { token, next })
    if (a.ok) location.replace(a.body.next)
    else setEmail(null)
  }
  return (
    <AuthPage>
      <Q>Your sign-in link</Q>
      <H big>Sign in to archdoc</H>
      <Actions>
        <Btn onClick={go} busy={busy}>
          Sign in as {email} →
        </Btn>
      </Actions>
      <P small>Not you, or didn’t ask? Close this page. Nothing happens until the button is pressed.</P>
    </AuthPage>
  )
}

/** Account settings: the profile, the ways in, sessions, and deleting the account. */
export function AccountSettings() {
  const m = useSignedIn()
  const ways = useWays()
  const [dialog, setDialog] = useState<null | { kind: 'remove'; id: number; name: string } | { kind: 'everywhere' } | { kind: 'delete' }>(null)
  const [error, setError] = useState<string>()
  const q = new URLSearchParams(location.search)
  if (!m?.user) return <AppPage><Loading /></AppPage>
  const mine = m.ways ?? []
  const only = mine.length === 1
  const missing = (['github', 'gitlab', 'bitbucket'] as const).filter((p) => ways?.[p] && !mine.some((w) => w.provider === p))
  const first = providerName[mine[0]?.provider ?? 'email']
  const sole = m.sole_owner_of ?? []
  const refresh = () => location.replace('/account')
  const added = q.get('added')
  return (
    <AppPage crumb={<span>Account settings</span>}>
      <Q>How do you sign in to archdoc?</Q>
      <H>
        Signed in as {m.user.name}, with {mine.length} {mine.length === 1 ? 'way in' : 'ways in'}.
      </H>
      {added && <Notice quiet title={`${providerName[added]} is now a way into this account.`} />}
      {q.get('problem') === 'taken' && (
        <Notice title={`That ${providerName[q.get('way') ?? 'github']} account is another archdoc account’s way in`}>Nothing was linked. Sign in with it to use that account.</Notice>
      )}
      {error && <Notice title={error} />}

      <Section>Profile</Section>
      <Row big av={m.user.initials} label={m.user.name} sub={m.user.email} meta={`Your name and picture come from ${first} when you sign in with it.`} />

      <Section>Ways to sign in</Section>
      <Rows>
        {mine.map((w) => (
          <Row
            key={w.id}
            av={providerMono[w.provider]}
            label={providerName[w.provider]}
            sub={w.provider === 'email' ? w.email : w.login}
            meta={w.provider === 'email' ? 'a link to this address signs you in' : `linked ${new Date(w.since).toLocaleDateString('en-GB', { day: 'numeric', month: 'short' })}`}
            actions={!only && <Btn kind="link" onClick={() => setDialog({ kind: 'remove', id: w.id, name: providerName[w.provider] })}>Remove</Btn>}
          />
        ))}
      </Rows>
      {only && <P small>Your only way in. Add another before you can remove it.</P>}
      {missing.length > 0 && (
        <Actions>
          {missing.map((p) => (
            <Btn key={p} kind="secondary" href={`/api/auth/${p}/start?add=1`}>
              + Add {providerName[p]}
            </Btn>
          ))}
        </Actions>
      )}

      <Section>Sessions</Section>
      <Row
        label="Sign out everywhere"
        sub={`Ends every session of this account, this one included. Signed in on ${m.sessions ?? 1} ${m.sessions === 1 ? 'device' : 'devices'}.`}
        actions={<Btn kind="secondary" onClick={() => setDialog({ kind: 'everywhere' })}>Sign out everywhere</Btn>}
      />

      <Section>Emails</Section>
      <Row
        label="Emails archdoc sends you"
        sub="Sign-in links, invites and changes to your account always come. Refused publishes and stale projects, if you manage them, you choose."
        actions={<Btn kind="secondary" href="/account/emails">Choose…</Btn>}
      />

      <Section>Delete my account</Section>
      <Row
        label="Delete my account"
        sub="Your sessions, ways in and memberships go at once. The organisations stay with their other people."
        actions={<Btn kind="danger" onClick={() => setDialog({ kind: 'delete' })}>Delete…</Btn>}
      />

      {dialog?.kind === 'remove' && (
        <Dialog
          title={`Remove ${dialog.name}?`}
          onClose={() => setDialog(null)}
          actions={
            <>
              <Btn kind="danger" onClick={async () => { const a = await post(`/me/ways/${dialog.id}/remove`); if (!a.ok) setError(a.body.error); setDialog(null); if (a.ok) refresh() }}>
                Remove {dialog.name}
              </Btn>
              <Btn kind="link" onClick={() => setDialog(null)}>Cancel</Btn>
            </>
          }
        >
          <P>You won’t be able to sign in with {dialog.name} any more. Your other ways in still work.</P>
        </Dialog>
      )}
      {dialog?.kind === 'everywhere' && (
        <Dialog
          title="Sign out everywhere?"
          onClose={() => setDialog(null)}
          actions={
            <>
              <Btn onClick={async () => { await post('/auth/signout-everywhere'); location.replace('/signin') }}>Sign out everywhere</Btn>
              <Btn kind="link" onClick={() => setDialog(null)}>Cancel</Btn>
            </>
          }
        >
          <P>Every session of this account ends, this one included. You sign in again on each device.</P>
        </Dialog>
      )}
      {dialog?.kind === 'delete' &&
        (sole.length > 0 ? (
          <Dialog title={`You’re the only Owner of ${sole[0].name}`} onClose={() => setDialog(null)} actions={
            <>
              <Btn href={`/o/${sole[0].slug}/people`}>Hand ownership over</Btn>
              <Btn kind="danger" href={`/o/${sole[0].slug}/settings`}>Delete {sole[0].name}…</Btn>
              <Btn kind="link" onClick={() => setDialog(null)}>Close</Btn>
            </>
          }>
            <P>An organisation always has an Owner, so your account can’t go while you’re the only one. Hand ownership over, or delete {sole[0].name}, first.</P>
          </Dialog>
        ) : (
          <Dialog title="Delete your account?" onClose={() => setDialog(null)} actions={
            <>
              <Btn kind="danger" onClick={async () => { const a = await post('/me/delete'); if (a.ok) location.replace('/'); else { setError(a.body.error); setDialog(null) } }}>Delete my account</Btn>
              <Btn kind="link" onClick={() => setDialog(null)}>Cancel</Btn>
            </>
          }>
            <P>Your sessions, ways in, memberships and personal space go at once, and can’t be brought back. The organisations stay with their other people.</P>
          </Dialog>
        ))}
    </AppPage>
  )
}
