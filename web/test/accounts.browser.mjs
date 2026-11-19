// Accounts in a real browser (platform-plan §8.10, signing in and organisations): an email link read
// from Mailpit signs a person in; the session cookie is __Host-, HttpOnly; an organisation, a project
// and an invite are made on the screens; a second person — in a browser of their own — accepts the
// invite with another address than the one invited, and reads the one project; the owner's audit log
// says who accepted, and with which address; Start lists each person's spaces; signing out ends it,
// and says so — on Start, when the page needed the account.
//
// By hand, not in CI — it needs the stack, the web app and Chrome:
//   task api   and   task web          (the Dev Container forwards :5173 and Mailpit's :8025)
//   "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless=new \
//     --remote-debugging-port=9333 --user-data-dir="$(mktemp -d)" about:blank
//   node web/test/accounts.browser.mjs 9333 http://localhost:5173 http://localhost:8025 [screenshots-dir]
import { setup } from './browser.mjs'

const [port, base, mailpit, shots] = process.argv.slice(2)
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

const { tab, linkFor, sleep } = setup(port, base, mailpit, shots)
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
pass('the project, waiting for its first publish', (await owner.until(`location.pathname.endsWith('/immich/setup') && document.body.textContent.includes('Waiting for the first publish…')`)) === true)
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

// Start, signed in: the person's spaces under the box, and making a project where they may.
await owner.open('/')
const offer = await owner.until(`document.querySelector('.start-offer')?.textContent`)
pass('Start lists the spaces, with their projects', !!offer && offer.includes('Your private projects') && offer.includes('Your personal space0 projects') &&
  offer.includes(`${orgName}1 project · Owner`), offer)
await owner.click('.start-offer .btn', 'Create a private project')
const where = await owner.until(`document.querySelector('.start-offer-pop')?.textContent`)
pass('creating asks where, when there are several', !!where && where.includes('Your personal space') && where.includes(orgName), where)
await owner.shot('10-start')
await owner.click('.start-offer-pop .more-item', orgName)
pass('and opens that space’s new project', (await owner.until(`location.pathname === ${JSON.stringify(`${orgPath}/new`)}`)) === true, await owner.path())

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
pass('and told so', (await owner.until(`document.querySelector('.toast')?.textContent`)) === 'You’ve signed out.')
await owner.shot('11-signed-out')
pass('Start, signed out, lists nothing', (await owner.js(`!document.querySelector('.start-offer')`)) === true)
pass('the session is over on the server', (await owner.js(`fetch('/api/me').then(r => r.json()).then(m => m.signed_in)`)) === false)

// A Guest: a space they read, and one of their own to create in — straight there, nothing to choose.
await guest.open('/')
const guestOffer = await guest.until(`document.querySelector('.start-offer')?.textContent`)
pass('a Guest’s Start: the project they read, as a Guest', !!guestOffer && guestOffer.includes(`${orgName}1 project · Guest`), guestOffer)
pass('creating goes straight to their own space', (await guest.js(`document.querySelector('.start-offer a.btn')?.getAttribute('href')`))?.endsWith('/new') === true &&
  (await guest.js(`!document.querySelector('.start-offer button.btn')`)) === true)

// Signing out on a page that needs an account leaves it for Start, and says so there.
await guest.open(orgPath)
await guest.until(`!!document.querySelector('.avatar-btn')`)
await guest.click('.avatar-btn')
await guest.until(`!!document.querySelector('.account-out')`)
await guest.click('.account-out')
pass('signed out of an organisation’s page, on Start', (await guest.until(`location.pathname === '/' && document.querySelector('.toast')?.textContent === 'You’ve signed out.'`)) === true, await guest.path())

owner.close()
guest.close()
console.log(failed ? `\n${failed} failed` : '\nall passed')
process.exit(failed ? 1 : 0)
