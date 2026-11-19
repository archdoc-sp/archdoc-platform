// Accounts in a real browser (platform-plan §8.10, signing in and organisations): an email link read
// from Mailpit signs a person in; the session cookie is __Host-, HttpOnly; an organisation, a project
// and an invite are made on the screens; a second person — in a browser of their own — accepts the
// invite with another address than the one invited, and reads the one project; the owner's audit log
// says who accepted, and with which address; signing out ends it.
//
// By hand, not in CI — it needs the stack, the web app and Chrome:
//   task api   and   task web          (the Dev Container forwards :5173 and Mailpit's :8025)
//   "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless=new \
//     --remote-debugging-port=9333 --user-data-dir="$(mktemp -d)" about:blank
//   node web/test/accounts.browser.mjs 9333 http://localhost:5173 http://localhost:8025 [screenshots-dir]
import { writeFileSync } from 'node:fs'

const [port, base, mailpit, shots] = process.argv.slice(2)
const sleep = (ms) => new Promise((r) => setTimeout(r, ms))
const stamp = Date.now().toString(36)
const ownerEmail = `owner-${stamp}@example.com`
const invitedAt = `guest-${stamp}@work.example`
const guestEmail = `guest-${stamp}@home.example`
const orgName = `Acme ${stamp}`

let failed = 0
const pass = (what, ok, detail) => {
  if (!ok) failed++
  console.log(`${ok ? 'ok  ' : 'FAIL'} ${what}${ok || detail === undefined ? '' : `\n     got: ${JSON.stringify(detail)}`}`)
}

// One tab, in a browser context of its own: its own cookies, as another person's browser.
async function tab(isolated) {
  const browser = await (await fetch(`http://127.0.0.1:${port}/json/version`)).json()
  const root = new WebSocket(browser.webSocketDebuggerUrl)
  await new Promise((r) => root.addEventListener('open', r))
  let n = 0
  const rootSend = (method, params = {}) =>
    new Promise((r) => {
      const id = ++n
      const on = (m) => {
        const d = JSON.parse(m.data)
        if (d.id === id) (root.removeEventListener('message', on), r(d.result))
      }
      root.addEventListener('message', on)
      root.send(JSON.stringify({ id, method, params }))
    })
  const ctx = isolated ? (await rootSend('Target.createBrowserContext')).browserContextId : undefined
  const { targetId } = await rootSend('Target.createTarget', { url: 'about:blank', ...(ctx ? { browserContextId: ctx } : {}) })
  await sleep(300)
  const page = (await (await fetch(`http://127.0.0.1:${port}/json/list`)).json()).find((t) => t.id === targetId)
  const ws = new WebSocket(page.webSocketDebuggerUrl)
  await new Promise((r) => ws.addEventListener('open', r))
  let id = 0
  const pending = new Map()
  ws.addEventListener('message', (m) => {
    const d = JSON.parse(m.data)
    if (d.id && pending.has(d.id)) (pending.get(d.id)(d), pending.delete(d.id))
  })
  const send = (method, params = {}) => new Promise((r) => { const i = ++id; pending.set(i, r); ws.send(JSON.stringify({ id: i, method, params })) })
  const js = async (expr) => {
    const r = await send('Runtime.evaluate', { expression: expr, awaitPromise: true, returnByValue: true })
    if (r.result?.exceptionDetails) throw new Error(JSON.stringify(r.result.exceptionDetails))
    return r.result?.result?.value
  }
  await send('Network.enable')
  await send('Page.enable')
  await send('Emulation.setDeviceMetricsOverride', { width: 1280, height: 860, deviceScaleFactor: 1, mobile: false })
  const t = {
    js,
    send,
    async open(path) {
      await send('Page.navigate', { url: base + path })
      await sleep(1800)
    },
    // Waits until expr is truthy, up to six seconds.
    async until(expr) {
      for (let i = 0; i < 40; i++) {
        try {
          const v = await js(expr)
          if (v) return v
        } catch {}
        await sleep(150)
      }
      return js(expr).catch(() => undefined)
    },
    text: (sel) => js(`document.querySelector(${JSON.stringify(sel)})?.textContent ?? null`),
    click: (sel, label) =>
      js(`(() => { const all = [...document.querySelectorAll(${JSON.stringify(sel)})]; const b = ${label ? `all.find(e => e.textContent.includes(${JSON.stringify(label)}))` : 'all[0]'}; if (!b) return false; b.click(); return true })()`),
    // Types into an input the way a person does, so React sees it.
    type: (sel, value) =>
      js(`(() => { const el = [...document.querySelectorAll('.acc-field')].find(f => f.textContent.includes(${JSON.stringify(sel)}))?.querySelector('input'); if (!el) return false;
        const set = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set; set.call(el, ${JSON.stringify(value)}); el.dispatchEvent(new Event('input', { bubbles: true })); return true })()`),
    path: () => js('location.pathname + location.hash'),
    async shot(name) {
      if (!shots) return
      const r = await send('Page.captureScreenshot', { format: 'png' })
      writeFileSync(`${shots}/${name}.png`, Buffer.from(r.result.data, 'base64'))
    },
    close: () => (ws.close(), root.close()),
  }
  return t
}

// The newest email to an address, from Mailpit, and the link in it.
async function linkFor(to, kind) {
  for (let i = 0; i < 30; i++) {
    const list = await (await fetch(`${mailpit}/api/v1/search?query=${encodeURIComponent(`to:"${to}"`)}`)).json()
    for (const m of list.messages ?? []) {
      const full = await (await fetch(`${mailpit}/api/v1/message/${m.ID}`)).json()
      const link = full.Text.match(new RegExp(`${base}/${kind}#[^\\s]+`))
      if (link) return { subject: full.Subject, link: link[0] }
    }
    await sleep(300)
  }
  throw new Error(`no ${kind} email to ${to}`)
}

const owner = await tab(false)

// Sign in by email.
await owner.open('/signin')
pass('the sign-in page asks one question', (await owner.text('.acc-h')) === 'Sign in to archdoc')
const ways = await (await fetch(`${base}/api/auth/ways`)).json()
const offered = ['github', 'gitlab', 'bitbucket'].filter((w) => ways[w]).length
pass('the ways in offered are the ones configured', (await owner.js(`document.querySelectorAll('.acc-provider').length`)) === offered)
await owner.type('Your email', ownerEmail)
await owner.shot('1-signin')
await owner.click('button', 'Email me a sign-in link')
pass('check your email', (await owner.until(`document.querySelector('.acc-h')?.textContent.includes(${JSON.stringify(ownerEmail)})`)) === true)
const signIn = await linkFor(ownerEmail, 'signin/link')
pass('the sign-in email', signIn.subject === 'Your archdoc sign-in link', signIn.subject)
await owner.open(signIn.link.slice(base.length))
pass('the link’s page: one button, naming the address', (await owner.until(`[...document.querySelectorAll('button')].some(b => b.textContent.includes('Sign in as ${ownerEmail}'))`)) === true)
pass('the token leaves the address bar', !(await owner.path()).includes('#t='), await owner.path())
const notYet = await owner.js(`fetch('/api/me').then(r => r.json()).then(m => m.signed_in)`)
pass('opening the link signs no one in', notYet === false)
await owner.shot('2-link')
await owner.click('button', 'Sign in as')
pass('lands in the personal space', (await owner.until(`location.pathname.startsWith('/o/') && document.querySelector('.acc-h')?.textContent === 'Your personal space has no projects yet.'`)) === true, await owner.path())
const cookies = (await owner.send('Network.getCookies', { urls: [base] })).result.cookies
const session = cookies.find((c) => c.name === '__Host-archdoc')
pass('the session cookie: __Host-, HttpOnly, Secure, Lax', !!session && session.httpOnly && session.secure && session.sameSite === 'Lax' && session.path === '/', session)
pass('the avatar shows the initials', (await owner.until(`document.querySelector('.avatar-initials')?.textContent`)) === 'O', await owner.text('.avatar-initials'))
await owner.shot('3-personal')

// An organisation, a project.
await owner.open('/o/new')
await owner.type('Organisation name', orgName)
await owner.click('button', 'Create the organisation')
const orgPath = await owner.until(`location.pathname !== '/o/new' && location.pathname`)
pass('a new organisation, empty', (await owner.until(`document.querySelector('.acc-h')?.textContent === ${JSON.stringify(`${orgName} has no projects yet.`)}`)) === true)
await owner.open(`${orgPath}/new`)
await owner.type('Project name', 'immich')
await owner.type('Repository', 'acme-labs/immich')
await owner.click('button', 'Create the project')
pass('the project, waiting for its first publish', (await owner.until(`document.body.textContent.includes('Not bound yet')`)) === true)
await owner.shot('4-project')
await owner.open(orgPath)
pass('its card on Projects', (await owner.until(`document.querySelector('.acc-card-title')?.textContent`)) === 'immich')
await owner.shot('5-projects')

// Invite a Guest.
await owner.open(`${orgPath}/people`)
await owner.click('button', 'Invite someone')
await owner.until(`!!document.querySelector('.acc-dialog')`)
await owner.type('Their email', invitedAt)
await owner.click('.acc-choice-item', 'Guest')
await owner.shot('6-invite')
await owner.click('button', 'Send the invite')
pass('the invite waits', (await owner.until(`document.body.textContent.includes(${JSON.stringify(invitedAt)}) && document.body.textContent.includes('pending')`)) === true)
const invite = await linkFor(invitedAt, 'invite')
pass('the invite email', invite.subject.endsWith(`invited you to ${orgName} on archdoc`), invite.subject)

// The Guest, in a browser of their own, accepts with another address.
const guest = await tab(true)
await guest.open(invite.link.slice(base.length))
pass('the invite says who, to what, as what', (await guest.until(`document.querySelector('.acc-h')?.textContent.endsWith(${JSON.stringify(`invited you to ${orgName} as a Guest on immich`)})`)) === true, await guest.text('.acc-h'))
await guest.shot('7-invited')
await guest.type('Your email', guestEmail)
await guest.click('button', 'Email me a sign-in link')
await guest.until(`document.body.textContent.includes('Check your email')`)
const guestLink = await linkFor(guestEmail, 'signin/link')
await guest.open(guestLink.link.slice(base.length))
await guest.until(`[...document.querySelectorAll('button')].some(b => b.textContent.includes('Sign in as'))`)
await guest.click('button', 'Sign in as')
pass('signed in, the invite accepted, the project open', (await guest.until(`location.pathname.endsWith('/immich')`)) === true, await guest.path())
await guest.open(orgPath)
pass('a Guest reads the one project', (await guest.until(`document.querySelector('.acc-h')?.textContent.startsWith('You’re a Guest of')`)) === true, await guest.text('.acc-h'))
pass('a Guest has no People, Audit log or Settings', (await guest.js(`[...document.querySelectorAll('.acc-orgnav-item')].map(a => a.textContent).join(',')`)) === 'Projects')
await guest.shot('8-guest')

// The owner's audit log.
await owner.open(`${orgPath}/audit`)
const accepted = await owner.until(`[...document.querySelectorAll('.acc-row')].find(r => r.textContent.includes('accepted an invite'))?.textContent`)
pass('the audit log: who accepted, and with which address', !!accepted && accepted.includes(`invited as ${invitedAt}`) && accepted.includes(`signed in as ${guestEmail}`), accepted)
await owner.shot('9-audit')

// The documentation's own bar knows who is signed in.
await owner.open('/')
pass('the shared app’s bar shows the person', (await owner.until(`document.querySelector('.avatar-initials')?.textContent`)) === 'O')
await owner.click('.avatar-btn')
const menu = await owner.until(`document.querySelector('.account-pop')?.textContent`)
pass('its menu: the organisations, Account settings, Sign out', !!menu && menu.includes(orgName) && menu.includes('Your personal space') && menu.includes('Account settings') && menu.includes('Sign out'), menu)
await owner.shot('10-menu')
await owner.click('.account-out')
await sleep(1500)
pass('signed out', (await owner.until(`document.querySelector('.account-signin')?.textContent`)) === 'Sign in')
pass('the session is over on the server', (await owner.js(`fetch('/api/me').then(r => r.json()).then(m => m.signed_in)`)) === false)

owner.close()
guest.close()
console.log(failed ? `\n${failed} failed` : '\nall passed')
process.exit(failed ? 1 : 0)
