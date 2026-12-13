// A private repository through CI, in a real browser (platform-plan §8.10, publishing): an Owner
// creates a project; its setup writes the workflow, naming the project; a publish — the real
// ci/publish.sh, with a token from the local fake CI — becomes version 1, built from the record alone
// and sealed; the documentation opens in the shared app, Private in its bar, no Share, files without
// lines; a branch that doesn't publish is refused, on the Versions page and by email; the same commit
// again makes nothing new; someone outside sees nothing at all.
//
// By hand, not in CI. It needs the stack, the API taking the fake CI's tokens, the web app, Chrome, and a
// command that publishes — {project} and {branch} filled in:
//   go run ./cmd/fakeci
//   PUBLISH_TEST_ISSUERS=github=http://localhost:9900/github task api      and   task web
//   node web/test/private.browser.mjs 9333 http://localhost:5173 http://localhost:8025 "<publish command>" [shots] ["<age command>"]
// The age command, given, makes the project's versions 41 days old ({project} filled in), for the
// banner of a project that stopped updating.
// The publish command, in the Dev Container, on a repository generated and exported (archdoc
// generate . && archdoc export . --record):
//   T=$(curl -s "localhost:9900/mint?provider=github&repo=cruzambrociogl/archdoc&id={id}&branch={branch}&sha=$(git rev-parse HEAD)&aud=http://localhost:5173")
//   ARCHDOC_URL=http://localhost:5173 ARCHDOC_PROJECT={project} ARCHDOC_TOKEN=$T sh ci/publish.sh
import { execSync } from 'node:child_process'
import { setup } from './browser.mjs'

const [port, base, mailpit, publishCmd, shots, ageCmd] = process.argv.slice(2)
const { tab, linkFor, sleep } = setup(port, base, mailpit, shots)
const stamp = Date.now().toString(36)
const ownerEmail = `owner-${stamp}@example.com`
const orgName = `Acme ${stamp}`
// The repository's id at GitHub, this run's own: a repository publishes to one project at a time.
const repoID = String(Date.now())

let failed = 0
const pass = (what, ok, detail) => {
  if (!ok) failed++
  console.log(`${ok ? 'ok  ' : 'FAIL'} ${what}${ok || detail === undefined ? '' : `\n     got: ${JSON.stringify(detail)}`}`)
}
const publish = (project, branch) => {
  try {
    const cmd = publishCmd.replaceAll('{project}', project).replaceAll('{branch}', branch).replaceAll('{id}', repoID)
    return { ok: true, out: execSync(cmd, { encoding: 'utf8', stdio: 'pipe' }) }
  } catch (e) {
    return { ok: false, out: `${e.stdout ?? ''}${e.stderr ?? ''}` }
  }
}
async function signIn(t, email) {
  await t.open('/signin')
  await t.type('Your email', email)
  await t.click('button', 'Email me a sign-in link')
  await t.until(`document.body.textContent.includes('Check your email')`)
  const l = await linkFor(email, 'signin/link')
  await t.open(l.link.slice(base.length))
  await t.until(`[...document.querySelectorAll('button')].some(b => b.textContent.includes('Sign in as'))`)
  await t.click('button', 'Sign in as')
  await t.until(`location.pathname.startsWith('/o/')`)
}

const owner = await tab(true)
await signIn(owner, ownerEmail)
await owner.open('/o/new')
await owner.type('Organisation name', orgName)
await owner.click('button', 'Create the organisation')
const orgPath = await owner.until(`location.pathname !== '/o/new' && location.pathname`)
await owner.open(`${orgPath}/new`)
await owner.type('Project name', 'archdoc')
await owner.type('Repository', 'cruzambrociogl/archdoc')
await owner.click('button', 'Create the project')

// Setup: waiting, and the workflow naming the project.
pass('a new project opens on its setup', (await owner.until(`location.pathname.endsWith('/archdoc/setup')`)) === true, await owner.path())
pass('waiting for the first publish', (await owner.until(`[...document.querySelectorAll('.acc-h')].some(h => h.textContent === 'Waiting for the first publish…')`)) === true)
const workflow = await owner.until(`document.querySelector('.acc-code pre')?.textContent`)
const project = (workflow ?? '').match(/project: (prj_[a-z0-9]+)/)?.[1]
pass('the workflow names the project, in two jobs', !!project && workflow.includes('mode: generate') && workflow.includes('mode: publish') && workflow.includes('id-token: write'), workflow)
await owner.click('.acc-tab', 'GitLab')
pass('GitLab’s file, on its tab', (await owner.until(`document.querySelector('.acc-code-head .mono')?.textContent`)) === '.gitlab-ci.yml')
await owner.click('.acc-tab', 'Bitbucket')
pass('Bitbucket’s, with archdoc’s audience', (await owner.until(`document.querySelector('.acc-code pre')?.textContent.includes('audiences:')`)) === true)
await owner.shot('p1-setup')

// The publish, by the real script.
const first = publish(project, 'main')
pass('the publish is taken', first.ok && first.out.includes('Received main'), first.out)
// Built at once here, without AI: the notice while it builds ("· building it") may never show.
pass('the setup page sees it arrive, built', (await owner.until(`document.querySelector('.acc-notice-title')?.textContent === 'The first publish arrived'`)) === true)
pass('bound to the repository, by its first publish', (await owner.until(`document.body.textContent.includes('github.com/cruzambrociogl/archdoc · id ${repoID}')`)) === true)
await owner.shot('p2-arrived')

// The documentation, private.
await owner.open(`${orgPath}/archdoc`)
await owner.until(`!!document.querySelector('.topbar .crumbs')`)
pass('Private beside its name', (await owner.until(`document.querySelector('.private-mark')?.textContent`)) === 'Private')
pass('no Share on a private project', (await owner.js(`[...document.querySelectorAll('.topbar button')].some(b => b.textContent.trim() === 'Share')`)) === false)
pass('its organisation above it', (await owner.until(`document.querySelector('.crumbs')?.textContent.includes(${JSON.stringify(orgName)})`)) === true)
await owner.shot('p3-docs')
await owner.js(`location.hash = '/reference/dependencies'`)
await sleep(2500)
const cites = await owner.until(`document.querySelectorAll('.cite').length`)
pass('citations name files, never lines', cites > 0 && (await owner.js(`document.querySelectorAll('.cite-line').length`)) === 0, { cites })
await owner.shot('p4-files')
await owner.js(`location.hash = '/features'`)
pass('without AI here, it says why', (await owner.until(`document.querySelector('.not-explained')?.textContent.includes('no AI is set up')`)) === true,
  await owner.js(`document.querySelector('.not-explained')?.textContent`))

// Versions, a refusal, the same commit again.
const refused = publish(project, 'feature')
pass('a branch that doesn’t publish is refused, saying what to do', !refused.ok && refused.out.includes('feature doesn’t publish') && refused.out.includes('what to do'), refused.out)
const again = publish(project, 'main')
pass('the same commit again: nothing new', again.ok && again.out.includes('published before'), again.out)
await owner.open(`${orgPath}/archdoc/versions`)
pass('Version 1, current', (await owner.until(`[...document.querySelectorAll('.acc-h')].some(h => h.textContent.startsWith('Version 1 · current, from main'))`)) === true)
pass('the refusal on Versions', (await owner.until(`document.body.textContent.includes('Refused: feature doesn’t publish to this project.')`)) === true)
pass('and the same commit, said', (await owner.js(`document.body.textContent.includes('The same commit again')`)) === true)
const mail = await (await fetch(`${mailpit}/api/v1/search?query=${encodeURIComponent(`to:"${ownerEmail}" subject:"refused"`)}`)).json()
pass('the refusal emailed to the Owner', (mail.messages ?? []).length === 1, mail.messages?.length)
await owner.shot('p5-versions')

// The month's AI.
await owner.open(`${orgPath}/settings/ai`)
pass('the month’s AI', (await owner.until(`document.querySelector('.acc-h')?.textContent`)) === '$0.00 of $3.00 this month.', await owner.text('.acc-h'))

// Export: every version, as one archive.
await owner.open(`${orgPath}/archdoc/settings`)
const exportHref = await owner.until(`[...document.querySelectorAll('a')].find(a => a.textContent === 'Download')?.getAttribute('href')`)
const zip = await owner.js(`fetch(${JSON.stringify(exportHref ?? '')}).then(async r => ({ status: r.status, type: r.headers.get('content-type'), size: (await r.arrayBuffer()).byteLength, disposition: r.headers.get('content-disposition') }))`)
pass('Export downloads every version as a zip', zip.status === 200 && zip.type === 'application/zip' && zip.size > 1000 && (zip.disposition ?? '').includes('archdoc-archdoc.zip'), zip)

// The emails the Owner chooses.
await owner.open('/account/emails')
pass('the emails page, for one who manages', (await owner.until(`document.querySelector('.acc-h')?.textContent.startsWith('Sign-in links and invites always come.')`)) === true)
await owner.click('button[role=switch][aria-label="A project stopped updating"]')
await owner.click('.acc-link', 'Stop for archdoc')
await sleep(800)
await owner.open('/account/emails')
pass('a switch turned off stays off', (await owner.until(`document.querySelector('button[aria-label="A project stopped updating"]')?.getAttribute('aria-checked')`)) === 'false')
pass('a project stopped stays stopped', (await owner.until(`[...document.querySelectorAll('.acc-link')].some(b => b.textContent === 'Send again')`)) === true)
await owner.shot('p6-emails')

// No update in 40 days: the documentation says so, on every screen.
if (ageCmd) {
  execSync(ageCmd.replaceAll('{project}', project), { stdio: 'pipe' })
  await owner.open(`${orgPath}/archdoc`)
  pass('no update in 40 days: the banner', (await owner.until(`document.querySelector('.acc-banner')?.textContent.startsWith('No update in 40 days.')`)) === true,
    await owner.js(`document.querySelector('.acc-banner')?.textContent`))
  await owner.shot('p7-stale')
}

// The trust page, signed out.
const visitor = await tab(true)
await visitor.open('/trust')
pass('the trust page, for anyone', (await visitor.until(`document.querySelector('.acc-h')?.textContent.startsWith('Your code never leaves your CI.')`)) === true)
pass('it names the four fields that carry the repository’s words', (await visitor.js(`['description', 'nodes[].description', 'entries[].summary', 'unresolved[].what'].every(f => [...document.querySelectorAll('.mono')].some(m => m.textContent === f))`)) === true)
await visitor.shot('p8-trust')
visitor.close()

// Someone outside.
const run = await owner.js(`fetch('/api${orgPath.replace('/o/', '/orgs/')}/projects/archdoc/versions').then(r => r.json()).then(v => v.versions[0].id)`)
const eve = await tab(true)
await signIn(eve, `eve-${stamp}@example.com`)
await eve.open(`${orgPath}/archdoc`)
pass('outside: the page of nothing there', (await eve.until(`document.querySelector('.acc-h')?.textContent`)) === 'There’s nothing here.')
const status = await eve.js(`fetch('/api${orgPath.replace('/o/', '/orgs/')}/projects/archdoc/runs/${run}/data/summary.json').then(r => r.status)`)
pass('outside: its files answer 404', status === 404, status)

owner.close()
eve.close()
console.log(failed ? `\n${failed} failed` : '\nall passed')
process.exit(failed ? 1 : 0)
