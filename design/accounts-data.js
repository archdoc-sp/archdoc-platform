// Sample content and screens for Accounts.dc.html: signing in, organisations, people and roles, and private projects published from CI.
// Each screen is a function of the page's context, returning its layout and a list of blocks the page knows how to draw.
(function () {
  const A = window.ACC = {};

  // ---------- people, organisations, projects ----------
  A.people = {
    ana: { id: 'ana', name: 'Ana Ruiz', ini: 'AR', email: 'ana@acme.dev', role: 'Owner', ways: [['GitHub', 'ana-ruiz'], ['Email link', 'ana@acme.dev']], joined: 'created Acme Labs on 2 Oct' },
    ben: { id: 'ben', name: 'Ben Ortiz', ini: 'BO', email: 'ben@acme.dev', role: 'Admin', ways: [['GitLab', 'bortiz'], ['Email link', 'ben@acme.dev']], joined: 'joined 3 Oct' },
    chen: { id: 'chen', name: 'Chen Li', ini: 'CL', email: 'chen@acme.dev', role: 'Member', ways: [['GitHub', 'chenli']], joined: 'joined 20 Oct' },
    dana: { id: 'dana', name: 'Dana Park', ini: 'DP', email: 'dana.park@gmail.com', role: 'Guest', guestOn: 'immich', ways: [['Email link', 'dana.park@gmail.com']], joined: 'joined 16 Nov', invitedAs: 'd.park@northwind.example' }
  };
  A.order = ['ana', 'ben', 'chen', 'dana'];
  // The AI allowance (platform-plan §8.6b): $3 an organisation a calendar month, explanations and questions together.
  A.month = {
    now: { total: '2.41', ex: ['0.38', 31], q: ['2.03', 300, 96], proj: [['immich', 'GitHub', '1.92'], ['billing-api', 'GitLab', '0.41'], ['mobile-app', 'Bitbucket', '0.08']] },
    near: { total: '2.62', ex: ['0.40', 32], q: ['2.22', 322, 99], proj: [['immich', 'GitHub', '2.09'], ['billing-api', 'GitLab', '0.44'], ['mobile-app', 'Bitbucket', '0.09']] },
    used: { total: '3.00', ex: ['0.41', 33], q: ['2.59', 358, 101], proj: [['immich', 'GitHub', '2.38'], ['billing-api', 'GitLab', '0.52'], ['mobile-app', 'Bitbucket', '0.10']] }
  };
  A.org = { name: 'Acme Labs', slug: 'acme-labs' };
  A.projects = [
    { id: 'immich', name: 'immich', prov: 'GitHub', repo: 'acme-labs/immich', repoId: '701458223', updated: 'Updated 2 hours ago', last: 'main · 9c3e7d1 · today, 12:04', versions: 14, pid: 'prj_7Kq2mX9vB4c', bound: '2 Oct' },
    { id: 'billing', name: 'billing-api', prov: 'GitLab', repo: 'acme-labs/billing-api', repoId: '58210944', updated: 'Updated 3 days ago', last: 'main · e81c40b · 15 Nov, 17:40', versions: 31, pid: 'prj_9Pd4rT2kW8n', bound: '9 Oct' },
    { id: 'mobile', name: 'mobile-app', prov: 'Bitbucket', repo: 'acme-labs/mobile-app', repoId: '{8c1f2e4a-6b3d-4f7e-9a2c-5d8e1b0f3a6c}', updated: 'Updated 40 days ago', last: 'main · 2d7f9a1 · 9 Oct, 11:02', stale: 'No update in 40 days', versions: 6, pid: 'prj_5Jv7nB3xQ6m', bound: '1 Oct' }
  ];
  A.newProject = { name: 'web-dashboard', pid: 'prj_3Hn8wQ5tZ1d', repo: { GitHub: 'acme-labs/web-dashboard', GitLab: 'acme-labs/web-dashboard', Bitbucket: 'acme-labs/web-dashboard' }, uuid: '{2b6e9d14-0c7a-4e3f-b851-7a9d2c4f6e10}', repoId: '812734551' };
  A.pending = [
    { email: 'eli@northwind.example', role: 'Guest', on: 'billing-api', by: 'Ana Ruiz', sent: '15 Nov', expires: 'expires 22 Nov' },
    { email: 'farah@acme.dev', role: 'Member', on: '', by: 'Ben Ortiz', sent: '12 Nov', expires: 'expires tomorrow' }
  ];
  A.roles = {
    Owner: 'Everything, deleting the organisation included. There is always at least one.',
    Admin: 'Creates and deletes projects, invites and removes people, changes roles below Owner, changes project settings.',
    Member: 'Reads every project of Acme Labs.',
    Guest: 'Reads one project, and nothing else of Acme Labs. For a client or a manager.'
  };
  A.audit = [
    ['18 Nov', '12:04', 'CI', 'GitHub Actions, for acme-labs/immich', 'published version 14 of immich', 'main · 9c3e7d1', 'pub'],
    ['18 Nov', '09:41', 'CI', 'GitHub Actions, for acme-labs/web-dashboard', 'bound web-dashboard to its repository', 'github.com/acme-labs/web-dashboard · id 812734551 · by its first publish', 'proj'],
    ['17 Nov', '16:20', 'BO', 'Ben Ortiz', 'changed Chen Li’s role', 'Admin → Member', 'people'],
    ['16 Nov', '10:02', 'DP', 'Dana Park', 'accepted an invite', 'Guest on immich · invited as d.park@northwind.example · signed in as dana.park@gmail.com, with an email link', 'people'],
    ['15 Nov', '18:30', 'AR', 'Ana Ruiz', 'invited eli@northwind.example', 'Guest on billing-api', 'people'],
    ['14 Nov', '11:15', 'AR', 'Ana Ruiz', 'invited d.park@northwind.example', 'Guest on immich', 'people'],
    ['12 Nov', '09:05', 'BO', 'Ben Ortiz', 'invited farah@acme.dev', 'Member', 'people'],
    ['11 Nov', '15:48', 'BO', 'Ben Ortiz', 'removed Gus Moreno', 'was a Member', 'people'],
    ['3 Nov', '10:30', 'AR', 'Ana Ruiz', 'deleted old-site', 'read-only until 3 Dec, then gone', 'proj']
  ];

  // ---------- the setup: one workflow per provider ----------
  const SHA = '3f2a9c1e8b7d4a6f0c5e2b9a1d7f3c6e8a4b2d0f';
  A.workflow = (prov, pid, branch) => ({
    GitHub: { file: '.github/workflows/archdoc.yml', lines: [
      'name: archdoc', 'on:', '  push:', '    branches: [' + branch + ']', '  workflow_dispatch:', '', 'permissions: {}', '', 'jobs:',
      '  generate:', '    runs-on: ubuntu-latest', '    permissions:', '      contents: read', '    steps:', '      - uses: actions/checkout@v4',
      '      - uses: cruzambrociogl/archdoc@' + SHA + '  # v0.6.0', '        with:', '          mode: generate', '',
      '  publish:', '    needs: generate', '    runs-on: ubuntu-latest', '    permissions:', '      id-token: write', '    steps:',
      '      - uses: cruzambrociogl/archdoc@' + SHA + '  # v0.6.0', '        with:', '          mode: publish', '          project: ' + pid] },
    GitLab: { file: '.gitlab-ci.yml', lines: [
      'include:', '  - component: gitlab.com/archdoc/ci/archdoc@1.0.0', '    inputs:', '      project: ' + pid, '      branch: ' + branch, '',
      '# The component adds two jobs:', '#   archdoc-generate  reads the code and keeps .archdoc/record.json as an artifact', '#   archdoc-publish   asks GitLab for an id_token for archdoc, and sends the artifact'] },
    Bitbucket: { file: 'bitbucket-pipelines.yml', lines: [
      'pipelines:', '  branches:', '    ' + branch + ':', '      - step:', '          name: archdoc generate', '          script:', '            - pipe: archdoc/generate:1.0.0',
      '          artifacts:', '            - .archdoc/record.json', '      - step:', '          name: archdoc publish', '          oidc: true', '          clone:', '            enabled: false',
      '          script:', '            - pipe: archdoc/publish:1.0.0', '              variables:', '                PROJECT: ' + pid] }
  }[prov]);
  A.jobs = prov => [
    { n: '1', title: 'generate', s: 'Reads your code on your own runner, offline, and keeps one file with the run: the record. It has no way to send anything to us.' },
    { n: '2', title: 'publish', s: 'Takes only that file, gets a token from ' + prov + ' that says which repository it comes from, and sends it to archdoc.' }
  ];

  // ---------- versions, and the refusals, in §8.5's order of checks ----------
  A.fails = {
    repo: { l: 'Another repository', s: 'The token came from acme-labs/immich-experiments, and this project is bound to acme-labs/immich.', todo: 'Publish from acme-labs/immich, or create a project for acme-labs/immich-experiments.', who: 'acme-labs/immich-experiments', branch: 'main', commit: 'a41f0c2',
      log: ['archdoc publish: refused (403)', '  The token is from github.com/acme-labs/immich-experiments.', '  Project prj_7Kq2mX9vB4c is bound to github.com/acme-labs/immich.', '  Publish from that repository, or create a project for this one.'] },
    old: { l: 'An archdoc too old', s: 'The record was made by archdoc 0.3.1, in format 0, and this platform reads format 1.', todo: 'Move the workflow’s archdoc to the commit Setup shows, then run it again.', who: 'acme-labs/immich', branch: 'main', commit: 'c93b2e7',
      log: ['archdoc publish: refused (422)', '  The record is format 0, written by archdoc 0.3.1.', '  This platform reads record format 1.', '  Update cruzambrociogl/archdoc in .github/workflows/archdoc.yml.'] },
    large: { l: 'Too large', s: 'The record is 31 MB once unzipped, and the limit is 25 MB.', todo: 'Write to us with the run’s link. The limit is set from the largest records we’ve measured, and yours is larger.', who: 'acme-labs/immich', branch: 'main', commit: 'f02d8b5',
      log: ['archdoc publish: refused (413)', '  The record is 31.4 MB uncompressed; the limit is 25 MB.', '  Nothing was stored.'] },
    branch: { l: 'A branch that doesn’t publish', s: 'The push was to feature/ocr-off, and this project publishes only main.', todo: 'Switch on feature/ocr-off in Project settings › Branches, or leave it: pushes to main still publish.', who: 'acme-labs/immich', branch: 'feature/ocr-off', commit: '7be4a90',
      log: ['archdoc publish: refused (409)', '  Branch feature/ocr-off does not publish to project prj_7Kq2mX9vB4c.', '  It publishes: main.', '  To add a branch: Project settings › Branches.'] },
    new: { l: 'An archdoc too new', s: 'The record was made by an archdoc newer than this platform, in format 2, and this platform reads format 1.', todo: 'Pin the workflow to the commit Setup shows. archdoc updates the platform before a new format is released, so the workflow is running an archdoc that isn’t released yet.', who: 'acme-labs/immich', branch: 'main', commit: '5f0d2b8',
      log: ['archdoc publish: refused (422)', '  The record is format 2; this platform reads record format 1.', '  Pin cruzambrociogl/archdoc to the commit the project’s Setup shows.'] },
    invalid: { l: 'A record archdoc can’t read', s: 'The record has a field archdoc doesn’t know, model.nodes[3].note. archdoc reads only what its own engine writes, exactly.', todo: 'Don’t change the record between the two jobs. If nothing did, the workflow may not run the pinned archdoc: check the commit in .github/workflows/archdoc.yml.', who: 'acme-labs/immich', branch: 'main', commit: '3d8e1f6',
      log: ['archdoc publish: refused (422)', '  The record could not be read: unknown field model.nodes[3].note.', '  The platform reads records exactly as archdoc writes them.', '  Nothing was stored.'] },
    expired: { l: 'An expired token', s: 'The token from GitHub was 7 minutes old when it reached archdoc, and archdoc takes them for 5.', todo: 'Run the publish job again: it asks GitHub for a fresh token. If it keeps happening, write to us with the run’s link.', who: 'acme-labs/immich', branch: 'main', commit: 'b52c0e9',
      log: ['archdoc publish: refused (401)', '  The token expired 2 minutes before it arrived.', '  Run the publish job again for a fresh one.'] },
    seen: { l: 'A token used twice', s: 'This token already published once, at 10:58. Each token works once.', todo: 'Run the publish job again: a new run gets a new token. If nobody sent it twice, someone may have copied it from the run, so check who can read your CI’s logs.', who: 'acme-labs/immich', branch: 'main', commit: '9a7f4c1',
      log: ['archdoc publish: refused (401)', '  This token was already used, at 10:58:12.', '  Each token publishes once. Run the publish job again for a new one.'] },
    issuer: { l: 'A CI archdoc doesn’t take', s: 'The token came from github.acme.internal, and archdoc takes tokens only from github.com, gitlab.com and Bitbucket Cloud.', todo: 'Run the workflow on github.com. A CI you host yourself can’t publish yet.', who: 'acme-labs/immich', branch: 'main', commit: '0e6b3d2', logOnly: true,
      log: ['archdoc publish: refused (401)', '  Tokens from https://github.acme.internal/_services/token are not accepted.', '  archdoc accepts github.com, gitlab.com and Bitbucket Cloud.'] },
    audience: { l: 'A token meant for someone else', s: 'The token was made for sts.amazonaws.com, not for archdoc.', todo: 'Leave the archdoc step’s token as the workflow asks for it. Another step that needs a token gets its own.', who: 'acme-labs/immich', branch: 'main', commit: '6c1a8f0', logOnly: true,
      log: ['archdoc publish: refused (401)', '  The token’s audience is sts.amazonaws.com; archdoc needs https://archdoc.dev.', '  Use the token the archdoc step requests.'] },
    signature: { l: 'A token GitHub didn’t sign', s: 'The token says it’s from GitHub, but GitHub’s keys don’t match its signature.', todo: 'Nothing to change in your workflow. Someone may be trying to publish as your repository: write to us with the run’s link.', who: 'acme-labs/immich', branch: 'main', commit: '—', logOnly: true,
      log: ['archdoc publish: refused (401)', '  The token’s signature does not match token.actions.githubusercontent.com.', '  Nothing was read.'] }
  };
  A.failOrder = ['large', 'issuer', 'signature', 'audience', 'expired', 'seen', 'repo', 'branch', 'old', 'new', 'invalid'];
  A.versions = [
    ['Today, 12:04', 'main', '9c3e7d1', '14', '14 s', 'current'],
    ['16 Oct', 'main', '51b0a2e', '13', '12 s', ''],
    ['14 Oct', 'main', 'e4d19f3', '12', '13 s', ''],
    ['9 Oct', 'main', '2fa6c3b', '11', '12 s', '']
  ];

  // ---------- small builders ----------
  const q = s => ({ t: 'q', s }), h = (s, big) => ({ t: 'h', s, size: big ? '26px' : '22px' }), p = (s, o) => ({ t: 'p', s, ...(o || {}) });
  const acts = (...items) => ({ t: 'acts', items: items.filter(Boolean) });
  const btn = (l, go, kind, icon) => ({ l, go, kind: kind || 'primary', icon: icon || '' });
  const notice = (title, lines, ac, o) => ({ t: 'notice', title, lines: lines || [], acts: ac || [], ...(o || {}) });
  const rows = (head, sub, items, o) => ({ t: 'rows', head: head || '', sub: sub || '', items, ...(o || {}) });
  const field = (c, k, label, o) => ({ t: 'field', k, label, value: c.F(k, (o && o.init) || ''), change: c.onF(k), ...(o || {}) });
  const PROV = ['GitHub', 'GitLab', 'Bitbucket'];
  const provBtns = (c, map) => ({ t: 'providers', items: PROV.map(pr => ({ l: 'Continue with ' + pr, mono: { GitHub: 'GH', GitLab: 'GL', Bitbucket: 'BB' }[pr], go: map[pr] })) });
  const emailLink = (c, go) => [{ t: 'or' }, field(c, 'signEmail', 'Your email', { init: 'ana@acme.dev', type: 'email' }), acts(btn('Email me a sign-in link', go, 'secondary', 'mail'))];
  A.mono = pr => ({ GitHub: 'GH', GitLab: 'GL', Bitbucket: 'BB', 'Email link': '@' }[pr] || '?');
  const projBy = id => A.projects.find(x => x.id === id);

  // what each role may do, as §8.4 says it
  A.can = (role, what) => ({
    manage: role === 'Owner' || role === 'Admin', invite: role === 'Owner' || role === 'Admin', create: role === 'Owner' || role === 'Admin',
    audit: role === 'Owner' || role === 'Admin', people: role !== 'Guest', export: role === 'Owner' || role === 'Admin', allProjects: role !== 'Guest',
    orgSettings: role === 'Owner' || role === 'Admin', deleteOrg: role === 'Owner'
  })[what];

  // ---------- screens ----------
  const S = A.screens = {};

  // 1 · sign in
  S.signin = c => ({ kind: 'auth', blocks: [
    q('Sign in'), h('Sign in to archdoc', true),
    p('archdoc asks only who you are, never for your repositories. Your team’s CI sends us the documentation.'),
    provBtns(c, { GitHub: c.go('projects', { who: 'ana' }), GitLab: c.go('exists'), Bitbucket: c.go('projects', { who: 'ana' }) }),
    ...emailLink(c, c.go('check')),
    p('No password, ever. Reading a public repository needs no account.', { small: true }),
    { t: 'foot' }
  ] });
  S.check = c => ({ kind: 'auth', blocks: [
    { t: 'icon', icon: 'mail' }, q('Check your email'), h('A sign-in link is on its way to ' + c.F('signEmail', 'ana@acme.dev'), true),
    p('It works once, for fifteen minutes. Open it on this device or another.'),
    acts(btn('Open the email', c.go('emails', { mailOpen: 'signin' }), 'secondary'), btn('Use another email', c.go('signin'), 'link')),
    p('Nothing arrived? Check your spam folder. You can ask for a new link in a minute.', { small: true })
  ] });
  S.link = c => ({ kind: 'auth', blocks: [
    q('Your sign-in link'), h('Sign in to archdoc', true),
    acts(btn('Sign in as ana@acme.dev', c.go('projects', { who: 'ana', toast: 'Signed in as ana@acme.dev' }), 'primary', 'arrow')),
    p('Not you, or didn’t ask? Close this page. Nothing happens until the button is pressed.', { small: true })
  ] });
  S.exists = c => ({ kind: 'auth', blocks: [
    q('Sign in'), h('An account with ana@acme.dev already exists', true),
    p('You signed in with GitLab, and its email matches an account that signs in another way. archdoc doesn’t join accounts on its own.'),
    { t: 'steps', items: [{ n: '1', s: 'Sign in the way you usually do.' }, { n: '2', s: 'In Account settings, choose Add GitLab.' }] },
    { t: 'providers', items: [{ l: 'Continue with GitHub', mono: 'GH', go: c.go('account', { who: 'ana' }) }, { l: 'Continue with Bitbucket', mono: 'BB', go: c.go('account', { who: 'ana' }) }] },
    acts(btn('Email me a sign-in link', c.go('check'), 'secondary', 'mail')),
    p('Nothing was created and nothing was linked.', { small: true })
  ] });
  S.expired = c => ({ kind: 'auth', blocks: [
    q('Your sign-in link'), h('This link can’t be used any more', true),
    p('Sign-in links work once, for fifteen minutes. This one was used, or its time ran out.'),
    field(c, 'signEmail', 'Your email', { init: 'ana@acme.dev', type: 'email' }),
    acts(btn('Email me a new link', c.go('check'), 'primary', 'mail'), btn('Other ways to sign in', c.go('signin'), 'link'))
  ] });
  S.refused = c => ({ kind: 'auth', blocks: [
    q('Sign in'), h('GitHub didn’t sign you in', true),
    p('Cancel was pressed on GitHub’s page, or GitHub couldn’t answer. Nothing was shared with archdoc.'),
    acts(btn('Try GitHub again', c.go('projects', { who: 'ana' }), 'primary'), btn('Other ways to sign in', c.go('signin'), 'link'))
  ] });

  // 4 · the organisation's projects
  const projCards = c => {
    const list = A.can(c.role, 'allProjects') ? A.projects : A.projects.filter(x => x.name === c.me.guestOn);
    return { t: 'cards', items: list.map(pr => {
      const deleted = c.s.deleted && pr.id === 'immich';
      const lines = deleted ? [{ icon: 'bang', s: 'Deleted · read-only until 18 Dec, then gone', strong: true }]
        : [{ icon: 'dot', s: pr.updated + ' · ' + pr.last.split(' · ').slice(0, 2).join(' · ') }].concat(pr.stale ? [{ icon: 'bang', s: pr.stale + '. Its CI may have stopped running.', strong: true }] : [])
          .concat(c.s.fail && pr.id === 'immich' ? [{ icon: 'bang', s: 'The last publish was refused, an hour ago', strong: true }] : []);
      return { title: pr.name, tag: 'Private', mono: A.mono(pr.prov), sub: pr.prov + ' · ' + pr.repo, lines, open: c.docs(pr.id), hasManage: A.can(c.role, 'manage'), manage: c.go('publishes', { proj: pr.id }) };
    }) };
  };
  S.projects = c => {
    const n = A.can(c.role, 'allProjects') ? A.projects.length : 1;
    const M = A.month[c.s.aiMonth || 'now'], aiLine = A.can(c.role, 'orgSettings') && (c.s.aiMonth === 'near' || c.s.aiMonth === 'used')
      ? { t: 'line', s: c.s.aiMonth === 'used' ? 'Acme Labs’ AI for November is used up. It starts again on 1 Dec.' : '$' + M.total + ' of this month’s $3 of AI is spent.', l: 'The month’s AI', go: c.go('orgai') } : null;
    const head = c.role === 'Guest' ? 'You’re a Guest of Acme Labs, on one project: immich.'
      : 'Acme Labs documents ' + ['', 'one', 'two', 'three'][n] + ' private repositories. ' + (c.s.deleted ? 'immich is deleted and read-only.' : 'mobile-app hasn’t had an update in 40 days.');
    return { kind: 'app', nav: 'projects', crumb: [], blocks: [
      q('What does Acme Labs document?'), h(head),
      aiLine,
      A.can(c.role, 'create') ? acts(btn('Create a project', c.go('create'), 'primary', 'plus')) : null,
      projCards(c),
      c.role === 'Member' ? p('Admins and Owners create projects. You can read every one of Acme Labs.', { small: true }) : null
    ].filter(Boolean) };
  };
  S.empty = c => {
    const personal = c.s.org === 'personal', name = personal ? 'Your personal space' : 'Acme Labs';
    return { kind: 'app', nav: 'projects', crumb: [], org: personal ? 'personal' : 'new', blocks: [
      q('What does ' + (personal ? 'your personal space' : 'Acme Labs') + ' document?'), h(name + ' has no projects yet.'),
      p('A project documents one private repository. Its CI runs archdoc and sends us the documentation; your code stays where it is.'),
      A.can(personal ? 'Owner' : c.role, 'create') ? acts(btn('Create a project', c.go('create'), 'primary', 'plus')) : p('Ask an Admin of Acme Labs to create one.', { small: true }),
      { t: 'steps', items: [{ n: '1', s: 'Name the project and its repository.' }, { n: '2', s: 'Add the workflow file archdoc writes for it.' }, { n: '3', s: 'Push. The first run publishes the documentation, and it opens here.' }] }
    ] };
  };

  // 5 · create a project, then its setup
  S.create = c => {
    const pv = c.s.cprov || 'GitHub', np = A.newProject;
    return { kind: 'app', nav: 'projects', crumb: [{ l: 'Projects', go: c.go('projects') }, { l: 'Create a project' }], blocks: [
      q('Create a project'), h('Which repository should Acme Labs document?'),
      field(c, 'pname', 'Name', { init: np.name, hint: 'How the project is called here. Lower case, no spaces.' }),
      { t: 'choice', label: 'Where the repository is', items: PROV.map(x => ({ l: x === 'GitLab' ? 'GitLab (gitlab.com)' : x, s: x === 'GitLab' ? 'Self-managed GitLab isn’t supported yet.' : '', mono: A.mono(x), on: x === pv, go: () => c.set({ cprov: x }) })) },
      field(c, 'prepo' + pv, pv === 'GitLab' ? 'Group and project' : pv === 'Bitbucket' ? 'Workspace and repository' : 'Owner and repository', { init: np.repo[pv], mono: true, hint: pv === 'GitLab' ? 'As in its address on gitlab.com, subgroups included.' : 'As in its address on ' + pv.toLowerCase() + (pv === 'Bitbucket' ? '.org.' : '.com.') }),
      pv === 'Bitbucket' ? field(c, 'puuid', 'Repository UUID', { init: np.uuid, mono: true, hint: 'Bitbucket names the repository by this UUID when it publishes. It’s in Repository settings › Repository details.' }) : null,
      p('Nothing is read yet. The first publish from this repository’s CI binds the project to it.', { small: true }),
      acts(btn('Create the project', c.go('setup', { setupProv: pv, live: 'wait', waitFrom: c.tick }), 'primary'), btn('Cancel', c.go('projects'), 'link'))
    ].filter(Boolean) };
  };
  S.setup = c => {
    const np = A.newProject, pv = c.s.setupProv || 'GitHub', wf = A.workflow(pv, np.pid, 'main'), L = c.s.live || 'wait', arrived = L === 'done';
    // Before the first version, what became of the last publish (built 27–28 Nov, platform project.tsx): archdoc sees a publish
    // arrive, never CI start — so nothing moves until one has arrived; then a moving bar while it is waited on and built.
    const from = 'From main at 4f1e2a9, ';
    const state = arrived ? { t: 'arrived', title: 'The first publish arrived', lines: ['Version 1, from main at 4f1e2a9, 12 seconds ago. Read from the code alone; Enhance with AI, in its documentation, writes the rest when an Admin or Owner asks.', 'web-dashboard is now bound to ' + np.repo[pv] + '. Renaming or moving it keeps the binding.'], go: c.docs('web'), l: 'Read the documentation' }
      : L === 'queued' ? { t: 'live', s: 'The first publish arrived · building it', sub: from + 'just now. It waits for the worker to start building it.', bar: true, steps: [['done', 'Arrived'], ['now', 'Waiting for the worker'], ['next', 'Building'], ['next', 'Opens here']] }
      : L === 'build' ? { t: 'live', s: 'The first publish arrived · building it', sub: from + '20 seconds ago. Building the documentation from it — usually well under a minute; it opens here when it’s done.', bar: true, steps: [['done', 'Arrived'], ['done', 'Picked up'], ['now', 'Building'], ['next', 'Opens here']] }
      : L === 'failed' ? notice('The first publish arrived, but its build failed', [from + '4 minutes ago. Its record says schema version 4, which this platform doesn’t read yet. The next publish builds it again.'], [], { warn: true })
      : L === 'refused' ? notice('The last publish was refused', [from + '2 minutes ago. Another project, web-dashboard-old, already has acme-labs/web-dashboard. Remove it there, or publish from a different repository.'], [], { warn: true })
      : { t: 'live', s: 'No publish has arrived yet.', sub: 'Commit the workflow below, or run it again from your CI. Its publish shows here as soon as it arrives, and is built at once.', still: true };
    return { kind: 'app', nav: 'projects', crumb: [{ l: 'Projects', go: c.go('projects') }, { l: np.name }, { l: 'Setup' }], blocks: [
      q('How does web-dashboard publish?'), h('Add this file to ' + np.repo[pv] + ', and push it to main.'),
      p('Its first run publishes the documentation. This page shows it arriving.'),
      state,
      { t: 'tabs', items: PROV.map(x => ({ l: x, mono: A.mono(x), on: x === pv, go: () => c.set({ setupProv: x }) })) },
      { t: 'code', file: wf.file, lines: wf.lines, copy: c.toastFn('Copied ' + wf.file) },
      { t: 'two', head: 'What its two jobs do', items: A.jobs(pv) },
      { t: 'promise', s: 'Your code never leaves your CI. We receive one file that describes your architecture, with short excerpts it cites. Download it from any run and read exactly what we got.', link: 'What the file holds, field by field' },
      p('Project id ' + np.pid + '. It’s written into the file, and it isn’t a secret.', { small: true, mono: true })
    ] };
  };

  // the project's own pages, for Admins and Owners: publishes, setup, settings
  const projTabs = (c, on) => ({ t: 'tabs', items: [['publishes', 'Versions'], ['psetup', 'Setup'], ['psettings', 'Settings']].map(([id, l]) => ({ l, on: id === on, go: c.go(id, { proj: c.s.proj || 'immich' }) })) });
  const delBanner = c => c.s.deleted && (c.s.proj || 'immich') === 'immich' ? { title: 'immich was deleted by Ana Ruiz on 18 Nov.', s: 'Its documentation is read-only until 18 Dec, when it and its 14 versions are deleted. New publishes are refused.' } : null;
  const projHead = (c, pr) => [q(pr.name + ' · private · ' + pr.prov), h(pr.updated + ', from ' + pr.repo + '.'), projTabs(c, c.screen)];
  S.publishes = c => {
    const pr = projBy(c.s.proj || 'immich'), f = c.s.fail ? A.fails[c.s.failKind || 'repo'] : null;
    const av = c.s.aiVer, vs = av ? [['Today, 13:20', 'main', '7c4d0e2', '15', '11 s', 'current']].concat(A.versions.map(x => x.slice(0, 5).concat(['']))) : A.versions;
    const items = vs.map((x, i) => ({ l: 'Version ' + x[3], s: x[0] + ' · ' + x[1] + ' · ' + x[2], m: 'built in ' + x[4] + (av && i === 0 ? ' · not explained' : ''), tag: x[5], tagKind: 'mu' }));
    const notExplained = !av ? null : notice(av === 'paused' ? 'Not explained yet: archdoc’s AI is paused for the rest of the day. Version 15 is explained when it comes back, at 18:00.' : 'Not explained yet: Acme Labs’ AI for November is used up. Version 15 is explained when it starts again, on 1 Dec.',
      (av === 'paused' ? ['That is archdoc’s own limit for the day, across everyone, not Acme Labs’: its allowance isn’t spent.'] : []).concat(['Until then its documentation is complete without it: everything proven is there, and the parts the AI writes are absent.']),
      [btn('The month’s AI', c.go('orgai', { aiMonth: av === 'paused' ? 'now' : 'used' }), 'link')], { quiet: true });
    return { kind: 'app', nav: 'projects', banner: delBanner(c), crumb: [{ l: 'Projects', go: c.go('projects') }, { l: pr.name }, { l: 'Versions' }], blocks: [
      ...projHead(c, pr),
      notExplained,
      f && f.logOnly ? { t: 'section', s: 'Only in the CI log' } : null,
      f && f.logOnly ? p('This refusal never reaches this page or anyone’s email. The token didn’t prove it came from acme-labs/immich, so archdoc can’t tell it’s yours, and anyone could send one. Only the run that sent it shows why, like this:', { small: true }) : null,
      f && !f.logOnly ? { t: 'section', s: 'The last publish was refused, an hour ago' } : null,
      f ? { t: 'refused', when: 'Today, 11:02', who: f.who, branch: f.branch, commit: f.commit, title: f.l, s: f.s, todo: f.todo,
        log: ['Run cruzambrociogl/archdoc@3f2a9c1 · publish', '##[group]Send the record', 'archdoc publish: record.json, 2.5 MB, gzipped to 236 KB', 'archdoc publish: project prj_7Kq2mX9vB4c, branch ' + f.branch + ', commit ' + f.commit].concat(f.log).concat(['##[endgroup]', '##[error]Process completed with exit code 1.']) } : null,
      f ? acts(btn('Open the run on GitHub', c.toastFn('Opens the run on GitHub, in a new tab'), 'secondary')) : null,
      rows('Every version', av ? 'the latest five of ' + (pr.versions + 1) : 'the latest four of ' + pr.versions, items),
      p('A publish that changes nothing in the architecture makes no new version: the one of 12 Oct, for example.', { small: true })
    ].filter(Boolean) };
  };
  S.psetup = c => {
    const pr = projBy(c.s.proj || 'immich'), wf = A.workflow(pr.prov, pr.pid, 'main');
    return { kind: 'app', nav: 'projects', banner: delBanner(c), crumb: [{ l: 'Projects', go: c.go('projects') }, { l: pr.name }, { l: 'Setup' }], blocks: [
      ...projHead(c, pr),
      rows('', '', [{ l: 'Bound to', s: pr.prov.toLowerCase() + (pr.prov === 'Bitbucket' ? '.org/' : '.com/') + pr.repo, m: (pr.prov === 'Bitbucket' ? 'UUID ' : 'id ') + pr.repoId + ' · since ' + pr.bound + ', by its first publish' }]),
      { t: 'code', file: wf.file, lines: wf.lines, copy: c.toastFn('Copied ' + wf.file) },
      { t: 'two', head: 'What its two jobs do', items: A.jobs(pr.prov) }
    ] };
  };
  S.psettings = c => {
    const pr = projBy(c.s.proj || 'immich'), del = !!delBanner(c), other = !!c.s.otherBranches;
    return { kind: 'app', nav: 'projects', banner: delBanner(c), crumb: [{ l: 'Projects', go: c.go('projects') }, { l: pr.name }, { l: 'Settings' }], blocks: [
      ...projHead(c, pr),
      del ? p('Nothing here can change while immich is deleted. Its versions can still be exported until 18 Dec.') : null,
      del ? null : { t: 'section', s: 'Branches that publish' },
      del ? null : rows('', '', [{ l: 'main', s: 'The default branch. It always publishes.', tag: 'default', tagKind: 'mu' }]),
      del ? null : { t: 'switch', l: 'Publish other branches too', s: 'Each is documented on its own, with its own history. Pull requests never publish.', on: other, go: () => c.set({ otherBranches: !other }) },
      del || !other ? null : field(c, 'branches', 'Branches, separated by commas', { init: 'release, staging', mono: true }),
      del ? null : { t: 'section', s: 'Name' },
      del ? null : field(c, 'rename', 'Project name', { init: pr.name, hint: 'Its address changes with it.' }),
      del ? null : acts(btn('Rename', c.toastFn('Renamed'), 'secondary')),
      A.can(c.role, 'export') ? { t: 'section', s: 'Export' } : null,
      A.can(c.role, 'export') ? rows('', '', [{ l: 'Every version', s: pr.versions + ' versions, each its record and its site, in one archive.', acts: [btn('Download', c.toastFn('Preparing the archive. It downloads when ready.'), 'secondary', 'down')] }]) : null,
      del ? null : { t: 'section', s: 'Delete' },
      del ? null : rows('', '', [{ l: 'Delete ' + pr.name, s: 'Its documentation turns read-only for 30 days, then it and every version are deleted. New publishes are refused at once.', acts: [btn('Delete…', c.dlg('delproj'), 'danger')] }])
    ].filter(Boolean) };
  };

  // 7 · people
  S.people = c => {
    const mg = A.can(c.role, 'manage'), me = c.me.id, iOwner = c.role === 'Owner';
    const roleActs = id => {
      const x = A.people[id];
      if (!mg || id === me || x.role === 'Owner') return [];
      return [btn('Change role', c.dlg('role', { target: id }), 'link'), btn('Remove', c.dlg('remove', { target: id }), 'link')];
    };
    const mrow = id => { const x = A.people[id]; return { av: x.ini, l: x.name + (id === me ? ' · you' : ''), s: x.email + ' · ' + x.ways[0][0], m: x.joined, tag: x.role, tagKind: 'ink', acts: roleActs(id) }; };
    const members = ['ana', 'ben', 'chen'].map(mrow);
    const g = A.people.dana, guests = [{ av: g.ini, l: g.name + (me === 'dana' ? ' · you' : ''), s: g.email + ' · ' + g.ways[0][0], m: g.joined + ' · invited as ' + g.invitedAs, tag: 'Guest on immich', tagKind: 'ink', acts: mg ? [btn('Change project', c.toastFn('Opens the same dialog as Change role'), 'link'), btn('Remove', c.dlg('remove', { target: 'dana' }), 'link')] : [] }];
    const pend = A.pending.map(x => ({ av: '@', l: x.email, s: (x.role === 'Guest' ? 'Guest on ' + x.on : x.role) + ' · invited by ' + x.by + ', ' + x.sent, m: x.expires, tag: 'pending', tagKind: 'mu', acts: [btn('Resend', c.toastFn('Sent again to ' + x.email + '. The old link no longer works.'), 'link'), btn('Revoke', c.toastFn('Revoked. The link no longer works.'), 'link')] }));
    const last = iOwner ? notice('You’re the only Owner of Acme Labs', ['An organisation always has an Owner, so you can’t leave it or stop being its Owner. Hand ownership over first.'], [btn('Hand ownership over', c.dlg('handover'), 'secondary')], { quiet: true }) : null;
    return { kind: 'app', nav: 'people', crumb: [], blocks: [
      q('Who can read Acme Labs’s documentation?'),
      h('Three members read every project. One guest reads immich' + (mg ? ', and two invites are waiting.' : '.')),
      mg ? acts(btn('Invite someone', c.dlg('invite'), 'primary', 'plus')) : p('Admins and Owners manage people. You can see who is here.', { small: true }),
      rows('Members', 'every project', members),
      rows('Guests', 'one project each', guests),
      mg ? rows('Invites waiting', 'they work once, for seven days', pend) : null,
      last,
      { t: 'legend', items: Object.keys(A.roles).map(r => ({ l: r, s: A.roles[r] })) },
      iOwner ? null : acts(btn('Leave Acme Labs', c.toastFn('You’d lose access on your next request. Confirmed in a dialog.'), 'secondary'))
    ].filter(Boolean) };
  };

  // 8 · accepting an invite
  S.accept = c => ({ kind: 'auth', blocks: [
    q('An invite'), h('Ana Ruiz invited you to Acme Labs as a Guest on immich', true),
    p('As a Guest you can read immich’s documentation, and nothing else of Acme Labs.'),
    p('Sign in to accept. Any way works, and the account can use another email than d.park@northwind.example.'),
    provBtns(c, { GitHub: c.go('joined', { who: 'dana' }), GitLab: c.go('joined', { who: 'dana' }), Bitbucket: c.go('joined', { who: 'dana' }) }),
    ...emailLink(c, c.go('joined', { who: 'dana' })),
    p('This invite works once, until 21 Nov.', { small: true })
  ] });
  // A private project's documentation is Nav F, unchanged but for its bar. Here, its first screen under that bar.
  S.joined = c => {
    const id = c.s.proj || 'immich', web = id === 'web', name = web ? A.newProject.name : projBy(id).name;
    return { kind: 'docs', docName: name, banner: id === 'immich' ? delBanner(c) : null, blocks: [
      { t: 'tourstrip' },
      q('1 · What is it?'),
      h(id === 'immich' && window.NAV ? window.NAV.data.thesis : web ? 'web-dashboard’s first version: read from main · 4f1e2a9, sent by its CI 12 seconds ago.' : name + '’s documentation, read from its last publish: ' + projBy(id).last + '.', false),
      { t: 'aimark' },
      p('The rest is Nav F as it is: the same nine entries, the same views. Only the bar above changes when you’re signed in, and the Private mark beside the name.', { small: true }),
      acts({ l: 'Open the full documentation, in Nav F', href: 'Nav F - Sections.dc.html', go: c.navf(id), kind: 'secondary', icon: 'arrow' })
    ] };
  };
  S.inviteGone = c => {
    const rev = c.s.gone === 'revoked';
    return { kind: 'auth', blocks: [
      q('An invite'), h(rev ? 'This invite was withdrawn' : 'This invite has expired', true),
      p(rev ? 'Ana Ruiz withdrew it on 17 Nov.' : 'Invites work once, for seven days. This one ended on 12 Nov.'),
      p('Ask Ana Ruiz for a new one. If you already belong to Acme Labs, sign in as usual.'),
      acts(btn('Sign in', c.go('signin'), 'secondary'))
    ] };
  };

  // 3 · account settings
  S.account = c => {
    const me = c.me, extra = c.s.added || [], ways = me.ways.concat(extra.map(x => [x, x === 'GitLab' ? 'ana-ruiz' : 'aruiz'])), only = ways.length === 1;
    const wayRows = ways.map(w => ({ av: A.mono(w[0]), l: w[0], s: w[1], m: w[0] === 'Email link' ? 'a link to this address signs you in' : 'linked ' + (extra.includes(w[0]) ? 'just now' : '2 Oct'), acts: only ? [] : [btn('Remove', c.dlg('rmway', { way: w[0] }), 'link')] }));
    const missing = PROV.filter(x => !ways.some(w => w[0] === x));
    return { kind: 'app', nav: null, crumb: [{ l: 'Account settings' }], account: true, blocks: [
      q('How do you sign in to archdoc?'), h('Signed in as ' + me.name + ', with ' + ways.length + (ways.length === 1 ? ' way in.' : ' ways in.')),
      { t: 'section', s: 'Profile' },
      { t: 'profile', av: me.ini, name: me.name, email: me.email, s: 'Your name and picture come from ' + me.ways[0][0] + ' when you sign in with it.' },
      { t: 'section', s: 'Ways to sign in' },
      rows('', '', wayRows),
      only ? p('Your only way in. Add another before you can remove it.', { small: true }) : null,
      missing.length ? acts(...missing.map(x => btn('Add ' + x, () => c.set({ added: extra.concat([x]), toast: x + ' is now a way into this account.' }), 'secondary', 'plus'))) : null,
      { t: 'section', s: 'Sessions' },
      rows('', '', [{ l: 'Sign out everywhere', s: 'Ends every session of this account, this one included. Signed in on 3 devices.', acts: [btn('Sign out everywhere', c.dlg('signoutall'), 'secondary')] }]),
      { t: 'section', s: 'Emails' },
      rows('', '', [{ l: 'Emails archdoc sends you', s: 'Sign-in links and invites always come. Refused publishes and stale projects, if you manage them, you choose.', acts: [btn('Choose…', c.go('notify'), 'secondary')] }]),
      { t: 'section', s: 'Delete my account' },
      rows('', '', [{ l: 'Delete my account', s: 'Your sessions, ways in and memberships go at once. The organisations stay with their other people.', acts: [btn('Delete…', c.dlg('delacct'), 'danger')] }])
    ].filter(Boolean) };
  };

  // 16 · the month's AI: what Acme Labs' private projects spent, for Admins and Owners only
  S.orgai = c => {
    if (!A.can(c.role, 'orgSettings')) return S.projects(c);
    const k = c.s.aiMonth || 'now', M = A.month[k], used = k === 'used', paid = M.q[1] - M.q[2];
    return { kind: 'app', nav: 'orgsettings', crumb: [{ l: 'Settings', go: c.go('orgsettings') }, { l: 'The month’s AI' }], blocks: [
      q('What has Acme Labs’ AI cost this month?'),
      h(used ? '$3.00 of $3 this month: Acme Labs’ AI for November is used up.' : '$' + M.total + ' of $3 this month.'),
      p(used ? 'It starts again on 1 Dec. Until then, versions publish and read without their explanations, questions wait, and answers already given still open, free. On 1 Dec the newest version of each branch is explained, main first.' : 'It starts again on 1 Dec, at $3. archdoc pays for it while there is no subscription.'),
      { t: 'section', s: 'What it went on' },
      rows('', '', [
        { l: 'Explanations: $' + M.ex[0], s: M.ex[1] + ' versions explained. A version is explained when its architecture changes; one that changes nothing costs nothing.' },
        { l: 'Questions: $' + M.q[0], s: M.q[1] + ' asked. ' + M.q[2] + ' were answered from memory, for free; the other ' + paid + ' cost $' + M.q[0] + '.' }
      ]),
      { t: 'section', s: 'By project' },
      rows('', '', M.proj.map(x => ({ av: A.mono(x[1]), l: x[0], m: '$' + x[2] + ' this month' }))),
      { t: 'section', s: 'Limits that aren’t Acme Labs’' },
      notice('These don’t spend Acme Labs’ $3', [
        'Each person asks up to 50 questions a day, in all their organisations.',
        'A question that would cost more than 3¢ isn’t sent. archdoc asks for one part instead, and nothing is spent.',
        'archdoc’s own AI pauses everywhere when archdoc’s daily limit is reached, until the day ends at 18:00 your time. Acme Labs’ allowance isn’t touched.'
      ], [], { quiet: true }),
      p('Counted from what each explanation and question cost, never from estimates, by months and days in UTC. Members and Guests don’t see these amounts.', { small: true })
    ] };
  };

  // 13 · the organisation's settings: its name for Admins and Owners; its Owners and deleting it for Owners
  S.orgsettings = c => {
    const own = A.can(c.role, 'deleteOrg');
    return { kind: 'app', nav: 'orgsettings', crumb: [], blocks: [
      q('What is Acme Labs, on archdoc?'), h('Acme Labs, since 2 Oct. Four people, three projects, 51 versions.'),
      { t: 'section', s: 'Name' },
      field(c, 'orgName', 'Organisation name', { init: 'Acme Labs', hint: 'Its address stays app.archdoc.dev/o/acme-labs, so links already sent keep working.' }),
      acts(btn('Rename', c.toastFn('Renamed'), 'secondary')),
      { t: 'section', s: 'AI' },
      rows('', '', [{ l: 'The month’s AI', s: '$' + A.month[c.s.aiMonth || 'now'].total + ' of $3 this month. It starts again on 1 Dec.', acts: [btn('See the month', c.go('orgai'), 'link')] }]),
      own ? { t: 'section', s: 'Owner' } : null,
      own ? rows('', '', [{ av: 'AR', l: 'Ana Ruiz · you', s: 'The only Owner. An organisation always has one.', acts: [btn('Hand ownership over', c.go('people', { dialog: 'handover' }), 'link')] }]) : null,
      own ? { t: 'section', s: 'Delete Acme Labs' } : null,
      own ? rows('', '', [{ l: 'Delete Acme Labs', s: 'Everything in it goes at once: its three projects and their versions, its invites and its audit log. Unlike a project, there is no read-only month.', acts: [btn('Delete…', c.dlg('delorg'), 'danger')] }]) : null
    ].filter(Boolean) };
  };

  // 14 · the emails a person gets: some always; the organisation's, for those who manage it, chosen
  S.notify = c => {
    const mg = A.can(c.role, 'manage') && !c.s.orgGone, N = c.s.ntf || { ref: true, stale: true, mute: {} };
    const setN = o => c.set({ ntf: { ...N, ...o } });
    const proj = A.projects.map(pr => { const off = !!N.mute[pr.id]; return { av: A.mono(pr.prov), l: pr.name, s: off ? 'Nothing from this project' : [N.ref ? 'refused publishes' : '', N.stale ? 'no update in 40 days' : ''].filter(Boolean).join(' · ') || 'Nothing: both are off above', acts: [btn(off ? 'Send again' : 'Stop for ' + pr.name, () => setN({ mute: { ...N.mute, [pr.id]: !off } }), 'link')] }; });
    return { kind: 'app', nav: null, crumb: [{ l: 'Account settings', go: c.go('account') }, { l: 'Emails' }], account: true, blocks: [
      q('Which emails does archdoc send you?'), h(mg ? 'Sign-in links and invites always come. What Acme Labs sends, you choose.' : 'Sign-in links and invites. Nothing else.'),
      { t: 'section', s: 'Always' },
      rows('', '', [
        { l: 'Sign-in links', s: 'When you ask for one. Each works once, for 15 minutes.' },
        { l: 'Invites', s: 'When someone invites you to an organisation or a project.' },
        { l: 'Your account changing', s: 'A way in added or removed; every session signed out.' }
      ]),
      mg ? { t: 'section', s: 'Acme Labs' } : null,
      mg ? { t: 'switch', l: 'A publish was refused', s: 'The first refusal in a row for a project. The next comes only after a publish succeeds.', on: N.ref, go: () => setN({ ref: !N.ref }) } : null,
      mg ? { t: 'switch', l: 'A project stopped updating', s: 'Once, when a project has had no new version for 40 days.', on: N.stale, go: () => setN({ stale: !N.stale }) } : null,
      mg ? rows('Per project', 'what each sends you', proj) : null,
      mg ? null : notice('Nothing else comes from Acme Labs', ['Refused publishes and stale projects go to its Admins and Owners, who can fix them.'], [], { quiet: true })
    ].filter(Boolean) };
  };

  // 15 · the trust page: public, read before or after signing in
  S.trust = c => ({ kind: 'auth', wide: true, label: 'Trust', blocks: [
    q('What does archdoc receive from a private repository?'), h('One file, made in your CI. Never your code.', true),
    p('Your code never leaves your CI. We receive one file that describes your architecture, with short excerpts it cites. Download it from any run and read exactly what we got.'),
    { t: 'section', s: 'What happens, step by step' },
    { t: 'steps', items: [
      { n: '1', s: 'The generate job reads your code on your own runner, offline, and keeps one file with the run: .archdoc/record.json. It holds no credential that can send anything.' },
      { n: '2', s: 'The publish job checks out nothing. It takes that file, asks your CI for a token that says which repository and branch it comes from, and sends both to archdoc.' },
      { n: '3', s: 'archdoc checks the token, the project, the branch and the file, in that order. At the first that fails it refuses, and your CI log prints why.' },
      { n: '4', s: 'archdoc builds the documentation from the file with its own engine, and keeps it sealed with your organisation’s key.' }
    ] },
    { t: 'section', s: 'What the file holds' },
    rows('', '', [
      { l: 'The model of your architecture', s: 'Its parts and how they connect, with the evidence for each.' },
      { l: 'What archdoc wrote about it', s: 'archdoc’s own sentences: the documents, the coverage report, the diagrams’ arrangement.' },
      { l: 'Two answers about your repository', s: 'What your rules.yaml did, and which of your own sections exist: their names, never their contents.' },
      { l: 'Where it came from', s: 'The commit and the remote.' },
      { l: 'Names', s: 'Of services, routes, tables, columns, classes, methods and packages, as your code writes them.' },
      { l: 'Paths and line numbers', s: 'Where each fact was found. The documentation shows the paths, never the lines.' },
      { l: 'Short excerpts, as written', s: 'The four fields below, and nothing else. Each is cut at 300 characters, and a test in archdoc’s engine keeps it so.' },
      { l: 'Never', s: 'Whole files, function bodies, your repository’s history, the raw facts archdoc extracts.' }
    ]),
    rows('Fields that carry your repository’s own words', 'all four, each cut at 300 characters', [
      { l: 'What the project is for', s: 'What the root manifest says, like “Monorepo for Immich”.', m: 'description' },
      { l: 'What each package is for', s: 'What the package’s own manifest says.', m: 'nodes[].description' },
      { l: 'A route’s one-line summary', s: 'From its decorator or docstring, like “Change database file paths to align with a new media location”.', m: 'entries[].summary' },
      { l: 'A call archdoc couldn’t follow, as written', s: 'The one field that holds code itself: the call, cut at 300 characters, and only where archdoc couldn’t tell where it goes. Like fetch(new URL(`/api/v1/activate/${licenseKey}`, PUBLIC_IMMICH_PAY_HOST)).', m: 'unresolved[].what' }
    ]),
    { t: 'section', s: 'Who reads it' },
    rows('', '', [
      { l: 'archdoc’s engine', s: 'Builds the site from the file. One engine version builds every page of a version.' },
      { l: 'The AI that writes the explanations', s: 'Gets the facts and excerpts each page needs, through Anthropic’s API, which doesn’t train on them. archdoc pays for it.' },
      { l: 'The people you invite', s: 'As their role allows: an organisation’s Members read every project, a Guest one.' },
      { l: 'No one else', s: 'Without access, every address answers that the page doesn’t exist.' }
    ]),
    { t: 'section', s: 'How long it is kept' },
    rows('', '', [
      { l: 'Every version', s: 'While the project exists. An Owner or an Admin can export them all.' },
      { l: 'A deleted project', s: 'Read-only for 30 days, then deleted, with every copy.' },
      { l: 'A deleted organisation', s: 'At once, with its key, so no copy can be read again, backups included.' },
      { l: 'The audit log', s: '12 months.' },
      { l: 'Our logs', s: 'Never a token, a model or anything you send.' }
    ]),
    { t: 'section', s: 'What isn’t ours to control' },
    notice('Said plainly', [
      'A publish is as trustworthy as push access to your repository: anyone who can change its workflow can publish to its project.',
      'Your runner is yours. To be sure the generate job sends nothing, block its network: StepSecurity’s harden-runner on GitHub, or your CI’s own. archdoc needs none.',
      'On Bitbucket, your workspace sets a token’s audience, not archdoc, so that one check is weaker there.',
      'Self-hosted GitHub and GitLab can’t publish yet.'
    ], [], { quiet: true }),
    acts(btn('Back', c.go(c.s.trustBack || 'setup'), 'secondary'))
  ] });

  // 10 · the audit log
  S.audit = c => {
    const kinds = [['all', 'Everything'], ['people', 'People'], ['proj', 'Projects'], ['pub', 'Versions']], k = c.s.auditKind || 'all';
    return { kind: 'app', nav: 'audit', crumb: [], blocks: [
      q('Who changed what in Acme Labs?'), h('Every invite, removal, role change, binding, publish and deletion, newest first.'),
      { t: 'tabs', small: true, items: kinds.map(([id, l]) => ({ l, on: id === k, go: () => c.set({ auditKind: id }) })) },
      { t: 'audit', items: A.audit.filter(x => k === 'all' || x[6] === k).map(x => ({ d: x[0], t: x[1], av: x[2], who: x[3], what: x[4], m: x[5], ci: x[2] === 'CI' })) },
      p('Kept for 12 months. Admins and Owners read it.', { small: true })
    ] };
  };

  // 12 · three emails. A refusal only the CI log shows sends no email, so the email shows the last one that did.
  const mailFail = c => { const k = c.s.failKind || 'repo'; return A.fails[A.fails[k].logOnly ? 'repo' : k]; };
  S.emails = c => ({ kind: 'mail', blocks: [
    { t: 'mail', label: 'An invite', from: 'archdoc', when: '14 Nov, 11:15', to: 'd.park@northwind.example', subject: 'Ana Ruiz invited you to Acme Labs on archdoc',
      q: 'An invite', h: 'Ana Ruiz invited you to read immich’s documentation, as a Guest of Acme Labs.', ps: ['immich is a private project: its architecture, drawn from the code and every part cited.', 'Sign in any way to accept: GitHub, GitLab, Bitbucket, or a link sent to this address.'], btn: 'Accept the invite', btnGo: c.go('accept'),
      small: ['This invite works once, until 21 Nov. If you didn’t expect it, ignore it: nothing happens.', 'Sent by archdoc for Acme Labs, at Ana Ruiz’s request.'] },
    { t: 'mail', label: 'A sign-in link', from: 'archdoc', when: 'Today, 12:10', to: 'ana@acme.dev', subject: 'Your sign-in link for archdoc',
      q: 'Sign in', h: 'Here is the link you asked for.', ps: ['It opens a page with one button. Press it to sign in.'], btn: 'Sign in to archdoc', btnGo: c.go('link'),
      small: ['The link works once, for fifteen minutes.', 'Didn’t ask for it? Ignore this email: nothing changes, and no one is signed in.'] },
    { t: 'mail', label: 'A failed publish', from: 'archdoc', when: 'Today, 11:03', to: 'ben@acme.dev', subject: 'immich: a publish was refused',
      q: 'A publish was refused', h: mailFail(c).s, ps: ['What to do: ' + mailFail(c).todo, 'The documentation still shows the 18 Nov push · 9c3e7d1. Nothing changed for its readers.'], btn: 'See why it was refused', btnGo: c.go('publishes', { who: 'ben', proj: 'immich', fail: true }),
      small: ['You get this because you’re an Admin of Acme Labs, and the refusal was the first in a row for immich.', 'Stop these emails for immich · All notification settings'] }
  ] });

  // ---------- dialogs ----------
  A.dialogs = {
    invite: c => {
      const r = c.s.invRole || 'Member';
      return { title: 'Invite someone to Acme Labs', blocks: [
        field(c, 'invEmail', 'Their email', { init: 'gina@northwind.example', type: 'email' }),
        { t: 'choice', label: 'Role', items: ['Admin', 'Member', 'Guest'].map(x => ({ l: x, s: A.roles[x], on: x === r, go: () => c.set({ invRole: x }) })), stack: true },
        r === 'Guest' ? { t: 'choice', label: 'On which project', items: A.projects.map(x => ({ l: x.name, on: x.id === (c.s.invProj || 'immich'), go: () => c.set({ invProj: x.id }) })) } : null,
        p('The invite works once, for seven days. They can accept with any way to sign in, and you’ll see which account did.', { small: true })
      ].filter(Boolean), acts: [btn('Send the invite', c.closeToast('Invite sent to ' + c.F('invEmail', 'gina@northwind.example')), 'primary'), btn('Cancel', c.close, 'link')] };
    },
    role: c => {
      const x = A.people[c.s.target || 'chen'], r = c.s.newRole || x.role;
      return { title: 'Change ' + x.name + '’s role', blocks: [
        { t: 'choice', label: 'Role in Acme Labs', items: ['Admin', 'Member'].map(y => ({ l: y, s: A.roles[y], on: y === r, go: () => c.set({ newRole: y }) })), stack: true },
        p('It takes effect on their next request. To make someone an Owner, the Owner hands ownership over.', { small: true })
      ], acts: [btn('Change the role', c.closeToast(x.name + ' is now ' + (r === 'Admin' ? 'an Admin' : 'a Member')), 'primary'), btn('Cancel', c.close, 'link')] };
    },
    remove: c => {
      const x = A.people[c.s.target || 'chen'], guest = x.role === 'Guest';
      return { title: 'Remove ' + x.name + ' from Acme Labs?', blocks: [
        p(guest ? x.name + ' loses access to immich on their next request.' : x.name + ' loses access to Acme Labs’s three projects on their next request.'),
        p('Their account stays, with any other organisation they belong to.', { small: true })
      ], acts: [btn('Remove ' + x.name, c.closeToast(x.name + ' was removed. It’s in the audit log.'), 'danger'), btn('Cancel', c.close, 'link')] };
    },
    handover: c => {
      const t = c.s.heir || 'ben';
      return { title: 'Hand ownership of Acme Labs over', blocks: [
        { t: 'choice', label: 'The new Owner', items: ['ben', 'chen'].map(id => ({ l: A.people[id].name, s: A.people[id].role + ' · ' + A.people[id].email, on: id === t, go: () => c.set({ heir: id }) })), stack: true },
        p(A.people[t].name + ' becomes the Owner. You become an Admin, and then you can leave.')
      ], acts: [btn('Hand it over', c.closeToast(A.people[t].name + ' is now the Owner of Acme Labs'), 'primary'), btn('Cancel', c.close, 'link')] };
    },
    delproj: c => {
      const pr = projBy(c.s.proj || 'immich'), ok = c.F('confirm', '') === pr.name;
      return { title: 'Delete ' + pr.name + '?', blocks: [
        p('Its documentation turns read-only now, for 30 days, and every reader sees it is deleted. On 18 Dec it and its ' + pr.versions + ' versions are deleted for good. New publishes are refused from now on.'),
        field(c, 'confirm', 'Type ' + pr.name + ' to confirm', { mono: true, ph: pr.name })
      ], acts: [ok ? btn('Delete ' + pr.name, () => c.set({ dialog: null, deleted: true, f: { ...c.s.f, confirm: '' }, toast: pr.name + ' is deleted, read-only until 18 Dec' }), 'danger') : { l: 'Delete ' + pr.name, kind: 'off', go: null }, btn('Cancel', c.close, 'link')] };
    },
    rmway: c => ({ title: 'Remove ' + c.s.way + '?', blocks: [p('You won’t be able to sign in with ' + c.s.way + ' any more. Your other ways in still work.')],
      acts: [btn('Remove ' + c.s.way, c.closeToast(c.s.way + ' was removed from this account'), 'danger'), btn('Cancel', c.close, 'link')] }),
    signoutall: c => ({ title: 'Sign out everywhere?', blocks: [p('Every session of this account ends, on all 3 devices, this one included.')],
      acts: [btn('Sign out everywhere', c.go('signin', { toast: 'Signed out everywhere' }), 'primary'), btn('Cancel', c.close, 'link')] }),
    delorg: c => {
      const ok = c.F('confirmOrg', '') === 'Acme Labs';
      return { title: 'Delete Acme Labs?', blocks: [
        p('Its three projects and their 51 versions, its invites and its audit log are deleted now, not in 30 days. Its key goes with them, so no copy can be read again, backups included.'),
        p('Ben Ortiz, Chen Li and Dana Park lose access on their next request. Their accounts stay.'),
        p('To keep anything, export it first: each project’s Settings › Export.', { small: true }),
        field(c, 'confirmOrg', 'Type Acme Labs to confirm', { ph: 'Acme Labs' })
      ], acts: [ok ? btn('Delete Acme Labs', () => c.set({ dialog: null, orgGone: true, org: 'personal', screen: 'empty', f: { ...c.s.f, confirmOrg: '' }, toast: 'Acme Labs was deleted, with everything in it' }), 'danger') : { l: 'Delete Acme Labs', kind: 'off', go: null }, btn('Cancel', c.close, 'link')] };
    },
    delacct: c => c.role === 'Owner' && !c.s.orgGone
      ? { title: 'You can’t delete your account yet', blocks: [p('You’re the only Owner of Acme Labs, and an organisation always has one.'), p('Hand it over to someone else, or delete Acme Labs with everything in it. Then come back.')],
        acts: [btn('Hand ownership over', c.go('people', { dialog: 'handover' }), 'primary'), btn('Delete Acme Labs…', c.go('orgsettings', { dialog: 'delorg' }), 'danger'), btn('Close', c.close, 'link')] }
      : { title: 'Delete your account?', blocks: [p(c.s.orgGone ? 'Your sessions, ways in and personal space are deleted at once.' : 'Your sessions, ways in and memberships are deleted at once. Acme Labs and its projects stay.'), field(c, 'confirmMe', 'Type your email to confirm', { mono: true, ph: c.me.email })],
        acts: [btn('Delete my account', c.go('signin', { toast: 'Your account was deleted' }), 'danger'), btn('Cancel', c.close, 'link')] }
  };

  // ---------- the review bar ----------
  A.review = [
    ['1 · Sign in', [['signin', 'Sign in'], ['check', 'Check your email'], ['link', 'The link’s page'], ['exists', 'Account exists'], ['expired', 'Link expired'], ['refused', 'Provider refused']]],
    ['2 · The bar', [['bar-avatar', 'Avatar menu'], ['bar-orgs', 'Organisations']]],
    ['3 · Account', [['account', 'Account settings'], ['acct-refused', 'Delete refused']]],
    ['4 · Projects', [['projects', 'Projects'], ['empty', 'No projects yet']]],
    ['5 · Create', [['create', 'Create a project'], ['setup', 'Setup, nothing yet'], ['setup-queued', 'Arrived, waiting'], ['setup-build', 'Building'], ['setup-failed', 'Build failed'], ['setup-refused', 'Refused'], ['setup-done', 'First publish']]],
    ['6 · Failed', [['fail', 'A refused publish'], ['fail-mail', 'Its email']]],
    ['7 · People', [['people', 'People'], ['invite', 'Invite'], ['role', 'Change a role'], ['remove', 'Remove'], ['handover', 'Hand over']]],
    ['8 · Invites', [['inv-mail', 'The email'], ['accept', 'Accept'], ['joined', 'Landing'], ['gone', 'Expired or revoked']]],
    ['9 · Settings', [['psettings', 'Project settings'], ['delproj', 'Delete'], ['deleted', 'Deleted']]],
    ['10 · Audit', [['audit', 'Audit log']]],
    ['12 · Emails', [['emails', 'Three emails']]],
    ['13 · Organisation', [['orgsettings', 'Organisation settings'], ['delorg', 'Delete it'], ['orggone', 'Deleted']]],
    ['14 · Emails you get', [['notify', 'Email settings']]],
    ['15 · Trust', [['trust', 'Trust page']]],
    ['16 · The AI allowance', [['orgai', 'The month’s AI'], ['orgai-used', 'Used up'], ['ver-used', 'A version not explained'], ['ver-paused', 'Paused: a version'], ['near', 'Close to the limit']]]
  ];
})();
