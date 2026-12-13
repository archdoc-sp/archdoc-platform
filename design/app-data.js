// archdoc app — sample content for App.dc.html.
// Loaded in <head> beside support.js. App.dc.html keeps the template, the state and the shell's behaviour;
// everything a screen says about Immich, Supabase, Mastodon, the systems, the timeline, the plan and the
// §4.8 notices is built here. Each builder takes the component's current state (c / ctx) and the component
// itself (self), whose S(), g(), goTo() and toastOn() its handlers call.
(function () {
  const ARCHDOC = window.ARCHDOC = window.ARCHDOC || {};

  // Immich: the Map's levels, the inspector, Impact, the Overview, What changed and the plan.
  ARCHDOC.immich = function (ctx, self) {
    const { st, cmp, level, isL, loading, noop, go, dark, set, web, mk, legend, tb, screen, rail, menu, sel, view, sub, ev, part, phone, viewer, isH, isC, isP, isOut } = ctx;
    // diagrams
    const B = dark ? ['#7FA6C9', '#1C2A35', '#9FBAD3'] : ['#3F5B72', '#EDF2F6', '#2C4658'], T = dark ? ['#6DB8B0', '#163330', '#9FD6CF'] : ['#1E6B66', '#D7ECE8', '#0E4643'], G = dark ? ['#8FA96F', '#1F2A1A', '#B5CC98'] : ['#4A6B3F', '#F1F4EE', '#33502A'], X = dark ? ['#A39BD0', '#25233A', '#C3BDE6'] : ['#5D5580', '#EFEEF7', '#4A4468'], U = dark ? ['#D9B45A', '#2B2A1C', '#E8CB85'] : ['#8A6512', '#FBF4E2', '#6E500C'];
    const pick = id => () => self.S({ sel: id, rail: 'inspector', menu: '' });
    const INSIDE_KEYS = ['immich-server', 'immich-web', 'immich-mobile', 'machine-learning'];
    const goInsideOf = id => () => self.S({ screen: 'map', level: 'inside', part: id, sel: '', rail: '', cmp: false, view: 'all', menu: '', sub: '' });
    const N = (id, n, x, y, w, h, t, c, o = {}) => ({ id, n, x, y, w, h, t, s: c[0], f: c[1], ink: c[2], dash: 'solid', bw: 1.5, unres: false, uq: '', tagged: false, tag: '', tb: 'var(--inv)', tf: 'var(--invf)', op: 1, sel: sel === id && rail ? '2px solid var(--ac)' : 'none', on: pick(id), dbl: INSIDE_KEYS.includes(id) ? goInsideOf(id) : noop, mk: mk('unres'), ...o });
    const E = (d, o = {}) => ({ d, w: 1.25, c: dark ? '#98A2A0' : '#46514F', da: 'none', ...o });
    const effLevel = cmp ? 'containers' : level;
    const dimC = view === 'stores' && effLevel === 'containers';
    const contN = [N('user', 'user', 40, 175, 90, 50, 'person', G, { op: dimC ? .3 : 1 }), N('immich-web', 'immich-web', 190, 110, 150, 56, 'SvelteKit', B, { op: dimC ? .3 : 1 }), N('immich-mobile', 'immich-mobile', 190, 234, 150, 56, 'Flutter', B, { op: dimC ? .3 : 1 }), N('immich-server', 'immich-server', 400, 166, 170, 68, 'NestJS · :2283', B, { unres: true, uq: '? 11' }), N('database', 'database', 640, 90, 160, 56, 'PostgreSQL', T), N('redis', 'redis', 640, 174, 160, 56, 'job queue', T), N('machine-learning', 'machine-learning', 640, 258, 170, 56, 'FastAPI', B)];
    const contE = ['M130 200 H160 V138 H188', 'M130 200 H160 V262 H188', 'M340 138 H370 V192 H398', 'M340 262 H370 V208 H398', 'M570 188 H605 V118 H638', 'M570 200 H638', 'M570 212 H605 V286 H638'].map(d => E(d));
    const ovd = { nodes: contN.map(n => ({ ...n, y: n.y - 50, op: 1, dbl: INSIDE_KEYS.includes(n.id) ? () => self.goTo('map', { level: 'inside', part: n.id }) : noop })), edges: ['M130 150 H160 V88 H188', 'M130 150 H160 V212 H188', 'M340 88 H370 V142 H398', 'M340 212 H370 V158 H398', 'M570 138 H605 V68 H638', 'M570 150 H638', 'M570 162 H605 V236 H638'].map(d => E(d)) };
    const area = (list, cols, w, hh, gx, gy) => list.map(([n, t, o], i) => N('area-' + n, n, 20 + (i % cols) * gx, 20 + Math.floor(i / cols) * gy, w, hh, t, B, o || {}));
    const INSIDE = {
      'immich-server': { short: 'NestJS · nine areas, 98 components', s: 'Inside immich-server, most of the work passes through two areas, assets and jobs; nine areas hold its 98 components.', nodes: area([['assets', 'asset, asset-media, timeline, …\n18 components'], ['albums', 'album, album-comment, shared-link, …\n8 components'], ['auth and users', 'auth, user, user-admin, session, …\n12 components'], ['search', 'search, smart-info, map, …\n7 components'], ['people and faces', 'person, face, …\n9 components'], ['jobs', 'job, queue, thumbnail, metadata, …\n17 components'], ['library', 'library, storage-template, …\n8 components'], ['notifications', 'notification, email, fcm\n5 components'], ['system', 'server-info, system-config, …\n14 components']].map(r => view === 'jobs' && r[0] !== 'jobs' ? [r[0], r[1], { op: .3 }] : r), 3, 260, 92, 290, 128), legend: 'each box is an area of components, grouped by name', ev: 'the 98 files that declare them' },
      'immich-web': { short: 'SvelteKit · pages grouped by what people do', s: 'Inside immich-web, the pages are grouped by what people do: look at the timeline, sort albums, search, share, and manage the server. Every page calls immich-server.', nodes: area([['timeline', 'photos, the map, memories, …\n12 pages'], ['albums', 'album list, one album, …\n8 pages'], ['search', 'search, explore, people\n6 pages'], ['sharing', 'shared links, partners\n7 pages'], ['admin', 'users, jobs, settings, …\n15 pages'], ['sign-in', 'login, onboarding, …\n7 pages']], 3, 260, 86, 290, 120), legend: 'each box is a group of pages, by route', ev: 'the 55 files under web/src/routes/' },
      'immich-mobile': { short: 'Flutter · the phone app', s: 'Inside immich-mobile, the phone app shows the same photos as the web, and backs the phone up in the background.', nodes: area([['backup', 'background upload, …\n9 components'], ['timeline', 'photos, memories\n11 components'], ['albums', 'albums, sharing\n7 components'], ['sync', 'GET /sync/stream\n4 components'], ['settings', 'app settings\n6 components']], 3, 260, 86, 290, 120), legend: 'each box is a group of Dart components · the Kotlin and Swift shells are not read', ev: 'the 1,231 Dart files under mobile/lib/' },
      'machine-learning': { short: 'FastAPI · three models', s: 'Inside machine-learning, three models answer the server’s /predict calls: faces, smart search and duplicates. Which model is used is only known when it runs.', nodes: area([['faces', 'finds and recognises faces'], ['smart search', 'reads what is in a photo'], ['duplicates', 'finds near-identical photos'], ['model cache', 'model chosen at run time', { s: U[0], f: U[1], ink: U[2], dash: 'dotted', unres: true, uq: '?' }]], 2, 300, 72, 330, 104), legend: 'each box is a model the service runs · dotted = couldn’t be resolved', ev: 'the 4 routes and model loaders in immich_ml/' },
    };
    const ins = INSIDE[part] || INSIDE['immich-server'];
    const LVL = {
      context: { p: 'The outside world', t: 'context', sentence: 'People use immich in a browser or on a phone. It reaches four outside services; one, the sign-in provider, couldn’t be resolved.', nodes: [N('user', 'user', 40, 170, 90, 50, 'person', G), N('immich', 'immich', 250, 120, 270, 150, 'photo and video app\n6 apps and services inside', B, { dbl: () => set({ level: 'containers', sel: '', rail: '' }) }), N('oidc', 'identity provider', 640, 30, 210, 56, 'address known only at run time', U, { dash: 'dotted', unres: true, uq: '?' }), N('smtp', 'email over SMTP', 640, 112, 210, 52, 'outside · referenced', X, { dash: 'dashed' }), N('fcm', 'Firebase Cloud Messaging', 640, 190, 210, 52, 'outside · new on 18 Oct', X, { dash: 'dashed' }), N('tiles', 'map tiles', 640, 268, 210, 52, 'tiles.immich.cloud', X, { dash: 'dashed' })], edges: ['M130 195 H248', 'M520 160 H580 V58 H638', 'M520 180 H580 V138 H638', 'M520 205 H580 V216 H638', 'M520 230 H580 V294 H638'].map((d, i) => E(d, i === 1 ? { c: (dark ? '#D9B45A' : '#8A6512'), da: '3 3' } : {})), labels: [{ x: 136, y: 174, t: 'in a browser or on a phone' }], bounds: [], legend: 'solid = part of immich · dashed = outside · dotted = couldn’t be resolved · double-click immich to go in', ev: 'the 5 lines that name these services' },
      containers: { p: 'Apps and services', t: 'containers', sentence: cmp ? 'Compared with 12 Oct, when you last looked: the server gained a route and a job, the database a table, and the server now calls Firebase Cloud Messaging.' : 'immich is six parts: two clients call one server, which keeps data in Postgres, queues work in Redis and hands heavy work to a machine-learning service.', nodes: contN, edges: contE, labels: [{ x: 578, y: 268, t: '/predict' }], bounds: [], legend: 'blue = app · teal = data store or queue · ? = couldn’t be resolved · double-click a part to go inside it', ev: 'the 7 lines that declare these parts' },
      inside: { p: 'Inside ' + part, t: 'components', sentence: ins.s, nodes: ins.nodes, edges: [], labels: [], bounds: [], legend: ins.legend, ev: ins.ev },
      data: { p: 'What it stores', t: 'entities', sentence: 'Everything is kept in one Postgres database; most of its 68 tables hang off two: assets, one row per photo or video, and users, who owns them.', legend: 'teal = table · grouped by name · + = new on 18 Oct', ev: 'all 68 tables, 65 keys, and the file each is declared in' },
      dataflow: { p: 'How data moves', t: 'data flow', sentence: 'When a photo is uploaded, the server keeps the file, writes one row to assets, and queues the jobs that read it back.', nodes: [N('immich-mobile', 'immich-mobile', 20, 150, 140, 56, 'Flutter', B), N('immich-server', 'immich-server', 230, 146, 150, 64, 'NestJS · steps 2, 6', B), N('database', 'database', 480, 40, 150, 56, 'assets · asset_faces', T), N('upload', 'upload location', 480, 150, 150, 56, 'files on disk', T), N('redis', 'redis', 480, 262, 150, 56, 'queue · 5 jobs', T), N('machine-learning', 'machine-learning', 720, 262, 160, 56, 'FastAPI', B)], edges: ['M160 178 H228', 'M380 178 H478', 'M380 166 H420 V68 H478', 'M380 192 H420 V290 H478', 'M630 290 H718', 'M800 260 V68 H632'].map(d => E(d)), labels: [{ x: 166, y: 158, t: '1 POST /assets' }, { x: 388, y: 158, t: '3 the file' }, { x: 426, y: 98, t: '4 a row' }, { x: 426, y: 250, t: '5 five jobs' }, { x: 640, y: 270, t: '7 /predict' }, { x: 690, y: 46, t: '8 faces back' }], bounds: [], legend: 'Upload a photo · steps 2 and 6 happen inside immich-server', ev: 'the 8 lines, one per step' },
      deployment: { p: 'Where it runs', t: 'deployment', sentence: 'One Compose file runs four services on one machine, sharing two volumes.', nodes: [N('immich-server', 'immich-server', 50, 70, 210, 64, 'immich-server:release\nport 2283', B), N('machine-learning', 'immich-machine-learning', 50, 250, 210, 64, 'immich-machine-learning:release', B), N('redis', 'redis', 350, 70, 180, 56, 'valkey 9', T), N('database', 'database', 350, 250, 180, 64, 'postgres 14 + vectorchord', T), N('upload', 'upload location', 630, 70, 210, 56, 'volume', T), N('cache', 'model cache', 630, 250, 210, 56, 'volume', T)], edges: ['M260 100 H348', 'M260 118 H305 V282 H348', 'M155 134 V248', 'M260 84 H300 V36 H735 V68', 'M260 296 H300 V346 H735 V308'].map(d => E(d)), labels: [], bounds: [{ x: 20, y: 18, w: 860, h: 360, t: 'one machine · docker/docker-compose.yml' }], legend: 'what runs, and on what · from docker-compose.yml', ev: 'the 4 services and 2 volumes, by line' },
    };
    if (cmp) {
      LVL.containers.nodes = contN.map(n => n.id === 'immich-server' ? { ...n, unres: false, bw: 3, tagged: true, tag: '±', tb: 'var(--cv)', tf: 'var(--inv)', t: '+1 route · +1 job' } : n.id === 'database' ? { ...n, bw: 3, tagged: true, tag: '±', tb: 'var(--cv)', tf: 'var(--inv)', t: '+ album_comment' } : n).concat([N('fcm', 'Firebase Cloud Messaging', 640, 342, 190, 52, 'outside · new', X, { dash: 'dashed', bw: 3, tagged: true, tag: '+' })]);
      LVL.containers.edges = contE.concat([E('M570 224 H590 V368 H638', { w: 3, c: dark ? '#E3E6E5' : '#15201E' })]);
      LVL.containers.legend = '+ added · ± changed · thick line = new call';
      LVL.containers.ev = 'both sides of each change, 12 Oct and 18 Oct';
    }
    const L0 = LVL[effLevel] || LVL.containers;
    const views = [['all', 'Everything at this level', 'the default'], ['jobs', 'Jobs only', 'yours · saved 14 Oct'], ['stores', 'The server and its stores', 'yours · saved 9 Oct']];
    const vLevel = { jobs: 'inside', stores: 'containers' };
    const lv = k => () => set({ level: k, cmp: false, view: 'all', menu: '', rail: '', sel: '' });
    const mp = {
      sentence: L0.sentence, legend: L0.legend, evNote: L0.ev, isGraph: effLevel !== 'data', isData: effLevel === 'data',
      nodes: L0.nodes || [], edges: L0.edges || [], labels: L0.labels || [], bounds: L0.bounds || [],
      zoom: ['context', 'containers', 'inside'].map((k, i) => { const on = k === effLevel; return { sep: i > 0, p: LVL[k].p, t: LVL[k].t, sw: k === 'inside' ? '▾' : '', bg: on ? 'var(--inv)' : 'transparent', fg: on ? 'var(--invf)' : 'var(--inv)', tc: on ? 'var(--ln)' : 'var(--mu)', pick: k === 'inside' && on ? () => self.S({ menu: menu === 'part' ? '' : 'part' }) : lv(k) }; }),
      lenses: ['data', 'dataflow', 'deployment'].map(k => { const on = k === effLevel; return { p: LVL[k].p, t: LVL[k].t, bg: on ? 'var(--inv)' : 'var(--cv)', fg: on ? 'var(--invf)' : 'var(--inv)', tc: on ? 'var(--ln)' : 'var(--mu)', bd: on ? 'var(--inv)' : 'var(--ln)', pick: lv(k) }; }),
      parts: INSIDE_KEYS.map(k => ({ l: k, s: INSIDE[k].short, w: k === part ? 600 : 400, bg: k === part ? 'var(--cmp)' : 'transparent', pick: goInsideOf(k) })),
      cmp, flow: effLevel === 'dataflow', cmpBg: cmp ? 'var(--inv)' : 'var(--cv)', cmpFg: cmp ? 'var(--invf)' : 'var(--inv)', cmpBd: cmp ? 'var(--inv)' : 'var(--ln)',
      views: views.map(([k, l, s]) => ({ l, s, w: k === view ? 600 : 400, bg: k === view ? 'var(--cmp)' : 'transparent', pick: () => set({ view: k, level: vLevel[k] || level, part: k === 'jobs' ? 'immich-server' : part, cmp: false, menu: '' }) })),
      viewLabel: view === 'all' ? 'Saved views' : views.find(v => v[0] === view)[1], vbg: view === 'all' ? 'var(--cv)' : 'var(--cmp)',
    };
    const tbl = (n, o = {}) => ({ n, bw: 1.2, sel: sel === n && rail ? '2px solid var(--ac)' : 'none', isNew: false, on: pick(n), ...o });
    const clusters = [
      { n: 'assets', count: 15, span: 'span 1', tables: ['assets', 'asset_exif', 'asset_files', 'asset_job_status', 'asset_faces', 'smart_search'].map(n => tbl(n)), more: '+9' },
      { n: 'users and sign-in', count: 8, span: 'span 1', tables: [tbl('users', { bw: 2 }), tbl('sessions'), tbl('api_keys'), tbl('user_metadata'), tbl('partners')], more: '+3' },
      { n: 'albums', count: 6, span: 'span 1', tables: [tbl('albums'), tbl('albums_assets'), tbl('albums_users'), tbl('album_comment', { isNew: true }), tbl('shared_links')], more: '+1' },
      { n: 'people and faces', count: 5, span: 'span 1', tables: ['person', 'face_search', 'person_audit'].map(n => tbl(n)), more: '+2' },
      { n: 'library and system', count: 34, span: 'span 2', tables: ['libraries', 'system_metadata', 'move_history', 'audit', 'notifications'].map(n => tbl(n)), more: '+29' },
    ];

    const INS = {
      'immich-server': { kind: 'App or service', tech: 'container · NestJS', store: false, s: 'The one server everything goes through. Both clients call it, and it starts every background job.', ai: true, facts: [['Called by', 'immich-web, immich-mobile'], ['Keeps data in', 'database'], ['Queues work in', 'redis'], ['Hands heavy work to', 'machine-learning']], ref: 'docker/docker-compose.yml:12', unres: '11 calls whose target is only known when it runs, so they can’t be drawn.' },
      'machine-learning': { kind: 'App or service', tech: 'container · FastAPI', store: false, s: 'Does the heavy work the server hands it: face detection, smart search and finding duplicates.', ai: true, facts: [['Called by', 'immich-server, at /predict'], ['Does', 'faces, smart search, duplicates']], ref: 'server/src/dtos/config.dto.ts:624' },
      'immich-web': { kind: 'App or service', tech: 'container · SvelteKit', store: false, s: 'The web app people use in a browser. Every page calls immich-server.', ai: true, facts: [['Calls', 'immich-server']], ref: 'web/svelte.config.js:1' },
      'immich-mobile': { kind: 'App or service', tech: 'container · Flutter', store: false, s: 'The phone app. It backs photos up in the background and calls immich-server.', ai: true, facts: [['Calls', 'immich-server'], ['Not read', 'its Kotlin and Swift shells']], ref: 'mobile/pubspec.yaml:1' },
      database: { kind: 'Data store', tech: 'container · PostgreSQL', store: true, s: 'Keeps everything immich stores; most of its 68 tables hang off assets and users.', ai: false, facts: [['Runs', 'postgres 14 + vectorchord'], ['Read and written by', 'immich-server']], ref: 'docker/docker-compose.yml:57' },
      users: { kind: 'Table', tech: 'entity · in database', store: true, s: 'One row per person who can sign in; 14 other tables point to it.', ai: false, facts: [['Written by', 'auth, users, user-admin'], ['Pointed to by', 'albums, assets, sessions and 11 more']], ref: 'server/src/schema/tables/user.table.ts:18' },
      album_comment: { kind: 'Table', tech: 'entity · new on 18 Oct', store: true, s: 'One row per comment: who wrote it, on which album, and when.', ai: false, facts: [['Points to', 'albums, users'], ['Added in', 'the 18 Oct push · 9c3e7d1']], ref: 'server/src/schema/tables/album-comment.table.ts:12' },
    };
    const i0 = INS[sel] || { kind: sel.startsWith('area-') ? 'Area' : 'Part', tech: '', store: false, s: 'Selected on the map. Its full page is in Reference.', ai: false, facts: [], ref: '' };
    const insp = { name: sel.replace('area-', ''), ...i0, kc: i0.store ? 'var(--tl)' : 'var(--ip)', facts: i0.facts.map(([k, v]) => ({ k, v })), hasUnres: !!i0.unres, correct: isL || isH, correctNote: isL ? 'Writes a rule to rules.yaml after you preview it' : 'Opens a pull request that adds the rule', canIn: INSIDE_KEYS.includes(sel) && !(screen === 'map' && effLevel === 'inside'), inLabel: 'Go inside ' + sel };

    const ii = (s, ref, o = {}) => ({ s, ref, note: '', ff: "'Public Sans',sans-serif", fsz: 13, c: 'var(--ink)', bg: 'transparent', ...o });
    const mo = (s, ref, o = {}) => ii(s, ref, { ff: "'JetBrains Mono',monospace", fsz: 12, ...o });
    const nw = { note: '  + new on 18 Oct' };
    const impact = [
      { k: 'Flows · 6', more: 'See all 6', hc: 'var(--mu)', items: [ii('change password', 'flow · 4 steps'), ii('comment on an album', 'flow · 5 steps', nw), ii('delete a user', 'flow · 9 steps'), ii('log in', 'flow · 7 steps'), ii('share an album', 'flow · 6 steps')] },
      { k: 'Background jobs · 4', more: '', hc: 'var(--mu)', items: [mo('album-comment.notify', 'album-comment.service.ts:64', nw), mo('notifySignup', 'notification.service.ts:96'), mo('userDeleteCheck', 'user.service.ts:142'), mo('userDeletion', 'user.service.ts:168')] },
      { k: 'Read by · 5', more: 'See all 5', hc: 'var(--mu)', items: [mo('album-comment', 'album-comment.service.ts:71', nw), mo('albums', 'album.service.ts:118'), mo('auth', 'auth.service.ts:82'), mo('users', 'user.service.ts:40')] },
      { k: 'Written by · 3', more: '', hc: 'var(--mu)', items: [mo('auth · sign-up', 'auth.service.ts:214'), mo('user-admin · create, delete', 'user-admin.service.ts:44'), mo('users · update profile', 'user.service.ts:61')] },
      { k: 'Routes through it · 19', more: 'See all 19', hc: 'var(--mu)', items: [mo('GET /users/me', 'user.controller.ts:47'), mo('POST /albums/:id/comments', 'album-comment.controller.ts:28', nw), mo('POST /auth/admin-sign-up', 'auth.controller.ts:58'), mo('POST /auth/login', 'auth.controller.ts:41'), mo('PUT /users/me', 'user.controller.ts:66')] },
      { k: 'Outside services · 2', more: '', hc: 'var(--mu)', items: [ii('email over SMTP', 'email.repository.ts:52', { note: '  via notifySignup' }), ii('Firebase Cloud Messaging', 'fcm.repository.ts:19', { note: '  via album-comment.notify' })] },
      { k: 'Couldn’t be resolved · 1', more: '', hc: 'var(--oc)', items: [ii('An identity provider whose address is read at run time', 'oauth.repository.ts:38', { c: 'var(--oc)', fsz: 12.5, bg: 'repeating-linear-gradient(135deg,var(--hat) 0 4px,transparent 4px 8px)' })] },
    ];

    // overview
    const noai = st === 'noai' || isC;
    const evg = m2 => m2 ? { gf: 'transparent', gb: '1.2px solid var(--ipl)', rot: 'rotate(45deg)', c: 'var(--ip)' } : { gf: 'var(--ink)', gb: '0', rot: 'none', c: 'var(--ink)' };
    const evRows = [['1', noai ? '“Self-hosted photo and video management solution” — the app’s own description' : 'A photo app — written by AI from the app’s own description', 'mobile/pubspec.yaml:3', !noai], ['2', 'immich-web · SvelteKit', 'web/svelte.config.js:1'], ['3', 'immich-mobile · Flutter', 'mobile/pubspec.yaml:1'], ['4', 'immich-server · NestJS', 'docker/docker-compose.yml:12'], ['5', 'database · PostgreSQL', 'docker/docker-compose.yml:57'], ['6', 'server → machine-learning', 'server/src/dtos/config.dto.ts:624']].map(([i, what, ref, mm]) => ({ i, what, ref, ...evg(mm) }));
    const ov = { ai: !noai && st !== 'none', noai: noai && st !== 'none', none: st === 'none' && screen === 'overview', hasModel: !(st === 'none' && screen === 'overview'), evRows, invite: isC,
      trust: noai ? 'Everything here is proven from your code; 11 things couldn’t be resolved.' : 'Every part and connection here is proven from your code; the plain sentences are written by AI on top of them. 11 things couldn’t be resolved.' };

    // what changed
    const it = (s, fact, ref, c = 'var(--ink)') => ({ s, fact, ref, c });
    const STORIES = {
      default: { s18: true, story: '', meta: '9c3e7d1 · by cruzambrociogl, from a Claude Code session · 18 Oct, 14:22', g: { cap: [it('Album members can post a comment on an album.', 'POST /albums/:id/comments', 'album-comment.controller.ts:28'), it('When someone comments, a job tells the album’s other members.', 'job album-comment.notify', 'album-comment.service.ts:64')], svc: [it('The job sends push notifications to phones through Firebase Cloud Messaging.', 'fcm.googleapis.com · package firebase-admin', 'fcm.repository.ts:19')], data: [it('A new table holds each comment: who wrote it, on which album, and when.', 'album_comment · 5 columns', 'album-comment.table.ts:12'), it('Two new keys tie a comment to its album and its author.', 'album_comment.albumId → albums · .userId → users', 'album-comment.table.ts:18')], words: [it('The albums component’s description was rewritten.', '“Shares albums with other users” → “Shares albums, and comments on them, with other users”', 'AI · 18 Oct', 'var(--ip)')] } },
      valkey: { s18: false, story: 'This push moved the job queue from Valkey 8 to Valkey 9. Nothing else in the architecture changed.', meta: '51b0a2e · by cruzambrociogl · 16 Oct, 10:47', g: { changed: [it('The job queue, redis, now runs Valkey 9 instead of Valkey 8.', 'image valkey/valkey:8-bookworm → valkey/valkey:9-bookworm', 'docker-compose.yml:48')] } },
      sync: { s18: false, story: 'This push added a way for the phone to stay in sync: a new route that streams what changed since the phone last asked, and a table that remembers where each phone got to. It replaced the old way to sync, asset-sync.', meta: 'e4d19f3 · by cruzambrociogl, from a Claude Code session · 14 Oct, 18:03', g: { cap: [it('The phone can ask for everything that changed since its last sync.', 'GET /sync/stream', 'sync.controller.ts:31')], data: [it('A new table remembers where each phone last synced.', 'session_sync_checkpoints · 4 columns', 'session-sync-checkpoint.table.ts:9')], removed: [it('The old way to sync, asset-sync, and its route are gone.', 'component asset-sync · POST /assets/sync', 'asset.controller.ts:88, before this push')] } },
    };
    const story = STORIES[st] || STORIES.default;
    const changeGroups = [['cap', '+', 'New capability'], ['svc', '+', 'New outside service'], ['data', '±', 'Data changes'], ['changed', '→', 'Changed'], ['removed', '−', 'Removed'], ['words', '~', 'Wording only — doesn’t count as a change']].map(([key, tag, k]) => { const items = story.g[key] || []; return { tag, k, tb: key === 'words' ? 'transparent' : 'var(--ink)', tf: key === 'words' ? 'var(--ink)' : 'var(--sf)', rule: key === 'words' ? 'dashed' : 'solid', items }; }).filter(g => g.items.length);
    const emptyK = ['cap', 'svc', 'data', 'changed', 'removed', 'words'].filter(k => !(story.g[k] || []).length);
    const nounW = { cap: 'capability', svc: 'outside service', data: 'data change' }, verbW = { changed: 'changed', removed: 'removed', words: 'reworded' };
    const lst = a => a.length < 2 ? a.join('') : a.slice(0, -1).join(', ') + ' or ' + a[a.length - 1];
    const nA = emptyK.filter(k => nounW[k]).map(k => nounW[k]), vA = emptyK.filter(k => verbW[k]).map(k => verbW[k]);
    const nothingS = [nA.length ? 'No new ' + lst(nA) : '', vA.length ? (nA.length ? 'nothing ' : 'Nothing ') + lst(vA) : ''].filter(Boolean).join('; ') + '.';
    const pushSt = ['valkey', 'sync'].includes(st) ? st : st === 'quiet' ? 'quiet' : 'default';
    const pushes = (isOut || viewer ? [['18 Oct · 9c3e7d1', 'comments on albums', 'default']] : [['18 Oct · 9c3e7d1', 'comments on albums', 'default'], ['16 Oct · 51b0a2e', 'the job queue moved to Valkey 9', 'valkey'], ['14 Oct · e4d19f3', 'a sync route for the phone', 'sync']]).map(([d, s, v]) => { const on = v === pushSt; return { d, s, pick: () => set({ st: v }), bg: on ? 'var(--inv)' : 'transparent', fg: on ? 'var(--invf)' : 'var(--ink)', bd: on ? 'var(--inv)' : 'var(--ln)' }; });
    const since = isH ? '3 pushes changed the architecture since you last looked, on 12 Oct' : isP ? '3 pushes changed the architecture since the publisher’s baseline, the 12 Oct push · b8d2a40' : isL ? '3 commits changed the architecture since you last opened it here, on 12 Oct' : 'The latest commit, compared with the one before';
    const lo = loading;
    const ch = { push: !lo && ['default', 'onerepo', 'valkey', 'sync'].includes(st), quiet: st === 'quiet', first: st === 'first', advanced: st === 'advanced', strip: !lo && ['default', 'quiet', 'onerepo', 'valkey', 'sync'].includes(st), since, s18: story.s18, sOther: !story.s18, story: story.story, meta: story.meta, nothing: nothingS, hasNothing: emptyK.length > 0 };
    const timeline = [['', '7a91c04', '19 Oct', 'Code only — no new version', 'var(--mu)'], ['v14', '9c3e7d1', '18 Oct', 'Comments on albums: +1 route, +1 job, +1 table, +1 outside service', 'var(--ink)'], ['', '3b6e2aa', '17 Oct', 'Wording only — not counted', 'var(--mu)'], ['v13', '51b0a2e', '16 Oct', 'The job queue moved from Valkey 8 to Valkey 9', 'var(--ink)'], ['v12', 'e4d19f3', '14 Oct', 'A sync route for the phone: GET /sync/stream', 'var(--ink)'], ['v11', 'b8d2a40', '12 Oct', 'You last looked here', 'var(--ink)']].map(([v, c, d, s, fc]) => ({ v, c, d, s, fc, bg: v === 'v11' ? 'var(--pn)' : 'transparent' }));

    // plan
    const R = (req, planRef, ans, fact, o = {}) => ({ req, planRef, ans, fact, ac: 'var(--ink)', fc: 'var(--ac)', bg: 'transparent', ...o });
    const built = [R('Album members can add a comment to an album.', 'album-comments.md:5', 'Looks built: a route that adds a comment, open to album members.', 'POST /albums/:id/comments · album-comment.controller.ts:28'), R('Each comment records who wrote it and when.', 'album-comments.md:6', 'Looks built: the comment table keeps its author and its time.', 'album_comment.userId, .createdAt · album-comment.table.ts:21'), R('Only members of the album can comment.', 'album-comments.md:7', 'Looks built: the route checks album access before it writes.', 'requireAccess(AlbumRead) · album-comment.service.ts:33'), R('Members are notified when someone comments.', 'album-comments.md:8', 'Looks built: a job notifies the other members after each comment.', 'job album-comment.notify · album-comment.service.ts:64')];
    const missing = [R('Members can delete their own comments.', 'album-comments.md:9', 'Looked for a DELETE route under /albums/:id/comments, or any delete on album_comment. Found neither.', 'searched server/src/ · 0 matches', { fc: 'var(--mu)' }), R('Comments show on the album page in the web app.', 'album-comments.md:10', 'Looked for a call to /albums/:id/comments from web/. The album page makes none.', 'web/src/routes/(user)/albums/[albumId]/+page.svelte', { fc: 'var(--mu)' })];
    const vague = [R('Comments should load quickly.', 'album-comments.md:11', 'Couldn’t check. archdoc reads how the code is built, not how fast it runs. A line it could check: “the album page loads its comments in one request”.', 'not checkable from structure', { fc: 'var(--mu)', ac: 'var(--mu)' })];
    const extra = [R('Not in the plan: a new outside service, Firebase Cloud Messaging.', 'fcm.repository.ts:19', 'The plan asks for notifications but not how. The code sends them to phones through Google’s push service, which the server now depends on.', 'package firebase-admin · server/package.json:71')];
    const isV = st === 'vague';
    const pl = { has: st !== 'noplan', none: st === 'noplan', editable: !isP,
      verdict: isV ? 'Reading your plan against the code: 4 of 7 requirements look built, 2 look missing, 1 couldn’t be checked, and 1 thing was built that the plan didn’t ask for.' : 'Reading your plan against the code: 4 of 6 requirements look built, 2 look missing, and 1 thing was built that the plan didn’t ask for.',
      groups: [{ k: 'Looks built', sub: '4 · with the code each matched', hc: 'var(--ink)', lc: 'var(--ink)', rows: built }, { k: 'Looks missing', sub: '2 · with what archdoc looked for', hc: 'var(--ink)', lc: 'var(--ink)', rows: missing }].concat(isV ? [{ k: 'Couldn’t check', sub: '1 · too vague to check', hc: 'var(--mu)', lc: 'var(--ln)', rows: vague }] : []).concat([{ k: 'Built, not asked for', sub: '1 · in this push, in no requirement', hc: 'var(--ink)', lc: 'var(--ink)', rows: extra }]) };

    return { B, T, G, X, U, N, E, goInsideOf, ovd, views, mp, clusters, insp, impact, ov, it, changeGroups, pushes, ch, timeline, pl };
  };

  // The other screens: What it does, Reference, About these docs, the settings, Home, the System map,
  // the Landing and its gallery, Generating (Supabase, linux, Mastodon), Connect a repository.
  ARCHDOC.screens = function (c, self) {
    const { place, screen, st, sub, rail, sel, isL, isH, isC, isP, lvl, set, glyph, signedIn } = c;
    const go = (s, o) => () => self.goTo(s, o);
    const SL = (k, text) => ({ ...glyph[k], text });
    const out = {};
    const lo = c.loading;
    out.is2 = { does: !lo && screen === 'does', reference: !lo && screen === 'reference', about: !lo && screen === 'about', settings: !lo && ['settings', 'account', 'machine'].includes(screen), syschanged: screen === 'syschanged', syssettings: screen === 'syssettings', connect: screen === 'connect', home: screen === 'home', system: screen === 'system', landing: screen === 'landing', generating: screen === 'generating' };
    out.back = (l, s, o) => ({ l, on: go(s, o) });

    // What it does
    const feats = isC ? [['Adds, lists and deletes assets', 'POST, GET, DELETE /assets'], ['Creates, lists, changes and deletes albums', 'POST, GET, PATCH, DELETE /albums'], ['Searches assets by their details, and by what is in them', 'POST /search/metadata, /search/smart'], ['Logs in, logs out, and changes a password', 'POST /auth/login, /auth/logout, /auth/change-password'], ['Lists people, and changes them', 'GET, PUT /people']] : [['Upload photos and videos from the phone or the browser.', '3 flows'], ['Sort them into albums, share an album, and comment on it.', '4 flows'], ['Search photos by what is in them, and group them by the faces it recognises.', '2 flows'], ['Sign in with a password or an outside identity provider.', '3 flows'], ['Do the heavy work in the background: thumbnails, metadata, faces.', '5 flows']];
    out.wd = { index: !sub, feature: sub === 'upload', ai: !isC, tpl: isC,
      sentence: isC ? 'What immich does, said with the verbs of the routes it answers.' : 'immich keeps your photos and videos. It uploads them from the phone or the browser, sorts them into albums you can share, finds them by what is in them, and does the heavy work in the background.',
      rows: feats.map(([s, f], i) => ({ s, f: isC ? f : f + ' →', ff: "'Spectral',serif", fz: 17, on: i === 0 ? go('does', { sub: 'upload' }) : () => {} })),
      more: isC ? 'See all 14 →' : 'See all 14 features →',
      tabs: [['From the phone', 1], ['From the browser'], ['Backing up in the background']].map(([l, on]) => ({ l, w: on ? 600 : 400, bar: on ? 'inset 0 -2px 0 var(--ac)' : 'none', c: on ? 'var(--ink)' : 'var(--mu)' })),
      stages: [['Send', '1–2', [['1', 'immich-mobile → immich-server', 'The phone sends the photo to the server.', 'POST /assets'], ['2', 'inside immich-server', 'The server checks the user may upload, and that the same file isn’t already there.', 'asset-media.service.ts:118']]], ['Keep', '3–4', [['3', 'immich-server → upload location', 'It keeps the file on disk.', 'storage.repository.ts:64'], ['4', 'immich-server → database', 'It writes one row to assets.', 'assets']]], ['Queue', '5', [['5', 'immich-server → redis', 'It queues five jobs: metadata, thumbnails, faces, smart search, duplicates.', '5 jobs']]], ['Read', '6–8', [['6', 'inside immich-server', 'The metadata job reads the camera data from the file.', 'metadata.service.ts:201'], ['7', 'jobs → machine-learning', 'Two jobs send the image to be read for faces and for search.', '/predict'], ['8', 'jobs → database', 'What comes back is written to asset_faces and smart_search.', 'asset_faces, smart_search']]]].map(([k, range, steps]) => ({ k, range: 'steps ' + range, steps: steps.map(([n, a, s, t]) => ({ n, a, s, t })) })) };
    out.goDoesIndex = go('does');

    // Reference
    const CH = [['1', 'Why it exists', 'introduction and goals', 'written'], ['2', 'What it must work within', 'constraints', 'needs you'], ['3', 'What it talks to', 'context and scope', 'written'], ['4', 'How it is approached', 'solution strategy', 'written by AI'], ['5', 'What it is made of', 'building block view', 'written'], ['6', 'How it behaves at run time', 'runtime view', 'written'], ['7', 'Where it runs', 'deployment view', 'written'], ['8', 'Ideas used throughout', 'crosscutting concepts', 'written by AI'], ['9', 'Decisions', 'architecture decisions', 'needs you'], ['10', 'What good looks like', 'quality requirements', 'needs you'], ['11', 'Risks', 'risks and technical debt', 'written'], ['12', 'Words', 'glossary', 'written']];
    const tocSel = self.g('tocSel', '5.1');
    const SEC = [['5.1', 'Apps and services', 'immich is six parts. Two clients, immich-web and immich-mobile, call immich-server. The server keeps its data in database, queues work in redis, and hands heavy work to machine-learning.', 'docker/docker-compose.yml:12'], ['5.2', 'Inside immich-server', 'Most of the server’s work passes through two areas, assets and jobs. Nine areas hold its 98 components; each component’s routes and jobs are on its page.', 'server/src/services/ · 98 files'], ['5.3', 'Inside immich-web', 'The web app is organised by what people do: the timeline, albums, search, sharing, and the admin pages. Every page calls immich-server, and nothing else.', 'web/src/routes/ · 55 pages'], ['5.4', 'Inside machine-learning', 'Three models answer the server’s /predict calls: one finds faces, one reads what is in a photo for search, one finds duplicates. Which model is used is only known when the service runs.', 'machine-learning/immich_ml/main.py:48']].map(([n, t, p, ref]) => ({ n, t, p, ref, bg: n === tocSel ? 'var(--sel)' : 'transparent', bar: n === tocSel ? 'inset 2px 0 0 var(--ac)' : 'none', on: () => set({ tocSel: n }) }));
    const RR = (a, b, cc, o = {}) => ({ a, b, c: cc, ff: "'Spectral',serif", fz: 18, isNew: false, on: () => {}, cc: 'var(--mu)', ...o });
    const RM = (a, b, cc, o = {}) => RR(a, b, cc, { ff: "'JetBrains Mono',monospace", fz: 13, ...o });
    const REF = {
      '': { q: 'Where is the complete detail?', sentence: 'Everything archdoc extracted from immich, in full, for when the plain version isn’t enough.', rows: [RR('Documentation', 'The architecture written out, chapter by chapter · arc42', '12 chapters', { on: go('reference', { sub: 'docs' }) }), RR('Every component', 'What each part of each app does, with its routes and jobs · components', '122', { on: go('reference', { sub: 'components' }) }), RR('Every table', 'What each table holds, its columns and keys, and who reads and writes it · entities', '68', { on: go('reference', { sub: 'tables' }) }), RR('Every entry point', 'Every way in: what the apps call, what people open, what an admin runs, what runs on its own', '443', { on: go('reference', { sub: 'entries' }) }), RR('What it relies on', 'The packages and images it is built on, and their versions · dependencies', '96 packages', { on: go('reference', { sub: 'deps' }) })], more: '', note: '' },
      docs: { q: 'Documentation · arc42', sentence: 'The architecture written out in arc42’s twelve chapters. Most are written from what archdoc read; three need knowledge the code doesn’t hold, and say so.', rows: CH.map(([n, t, tech, s]) => RR(n + ' · ' + t, tech, s, { cc: s === 'written by AI' ? 'var(--ip)' : 'var(--mu)', fz: 17, on: n === '5' ? go('reference', { sub: 'docs-5', rail: 'toc' }) : () => {} })), more: '', note: '' },
      'docs-5': { q: 'Documentation · chapter 5 · building block view', sentence: 'What immich is made of, from the outside in: its six apps and services, then what is inside the three that hold most of the code.', rows: [], more: '', note: '', chapter: true },
      components: { q: 'Every component', sentence: 'What each part of immich does, with its own page; most of them, 98 of 122, are inside immich-server.', rows: [RM('album-comment', 'adds and lists comments on an album · 1 route, 1 job', 'new on 18 Oct', { isNew: true }), RM('albums', 'creates, shares and lists albums · 14 routes', ''), RM('assets', 'uploads, lists and deletes photos and videos · 23 routes, 6 jobs', ''), RM('auth', 'signs people in and out · 12 routes', ''), RM('job', 'runs the background work · 66 jobs, 18 commands', '')], more: 'See all 122 →', note: '' },
      tables: { q: 'Every table', sentence: 'Everything is kept in one Postgres database; most of its 68 tables hang off two, assets and users.', rows: [RM('album_comment', 'one row per comment · 5 columns', 'new on 18 Oct', { isNew: true }), RM('albums', 'one row per album, owned by a user · 14 columns', ''), RM('assets', 'one row per photo or video · 38 columns', ''), RM('asset_exif', 'the camera data read from each file · 31 columns', ''), RM('users', 'one row per person who can sign in · 14 tables point to it', '')], more: 'See all 68 →', note: 'The picture of them is the Map’s What it stores lens.' },
      entries: { q: 'Every entry point', sentence: 'Every way into immich: what the apps call on the server, what people open in the browser, what an admin runs, and what runs on its own.', rows: [RM('Routes', 'what immich-web and immich-mobile call on immich-server', '304'), RM('Pages', 'what people open in immich-web', '55'), RM('Commands', 'what an admin runs on immich-server', '18'), RM('Jobs', 'what runs in the background, queued in redis', '66')], more: '', note: '' },
      deps: { q: 'What it relies on · dependencies', sentence: 'What immich-server is built on, and what the Compose file runs: 96 packages and four images. One package is new since 12 Oct.', rows: [RM('firebase-admin', 'sends push notifications to phones · server · 13.4.0', 'new on 18 Oct', { isNew: true }), RM('@nestjs/core', 'the server framework · server · 11.1.6', ''), RM('kysely', 'builds the database queries · server · 0.28.5', ''), RM('sharp', 'resizes images for thumbnails · server · 0.34.3', ''), RM('ghcr.io/immich-app/immich-server', 'the server image · release', '')], more: 'See all 100 →', note: '' },
    };
    const r0 = REF[sub] || REF[''];
    out.rf = { ...r0, chapter: !!r0.chapter, rule: r0.chapter ? '0' : '1px solid var(--ln)', hasMore: !!r0.more, hasNote: !!r0.note, sections: SEC };
    out.goRefIndex = go('reference'); out.goDocs = go('reference', { sub: 'docs' });
    if (rail === 'toc') out.railTitle = 'On this page';

    // About these docs
    const aboutS = isL ? 'These docs were made on this machine by archdoc 0.5.0, from your working copy at 9c3e7d1, on 18 Oct at 14:22. 139 files were not read, and 11 things couldn’t be resolved.' : isP ? 'This site shows the 18 Oct push (9c3e7d1), made by archdoc 0.5.0 and compared with the publisher’s baseline, the 12 Oct push · b8d2a40. 139 files were not read, and 11 things couldn’t be resolved.' : isC ? 'This is immich at commit 9c3e7d1, read by archdoc 0.5.0 two hours ago, without AI. 139 files were not read, and 11 things couldn’t be resolved.' : 'These docs come from the 18 Oct push (9c3e7d1), made by archdoc 0.5.0 a minute after it. 139 files were not read, and 11 things couldn’t be resolved.';
    const AR = (k, l, s) => ({ l, s, on: () => set({ rail: 'about-' + k }), bg: rail === 'about-' + k ? 'var(--sel)' : 'transparent' });
    const aRows = [AR('read', 'Not read', '139 files in Kotlin and Swift: the native shells of the phone app'), AR('unres', 'Couldn’t be resolved', '11 calls in immich-server whose target is only known when it runs'), AR('gen', 'How it was made', isC ? 'without AI: templates over the extracted facts' : 'facts from the code; plain sentences written by AI, marked')];
    if (isL) aRows.push(AR('egress', 'What left this machine', '2 requests to your model key: facts only, 18 KB, no code'));
    if (isH) aRows.push({ l: 'AI usage', s: '$4.10 of this month’s $10 cap · in Account settings', on: go('account', { sub: 'ai' }), bg: 'transparent' });
    if (isP) { aRows.push(AR('egress', 'What left the publisher’s machine', 'facts only, to their model key; no code')); aRows.push(AR('corr', 'Corrections in force', '2 rules the publisher wrote')); }
    out.ab = { sentence: aboutS, rows: aRows };
    const AP = {
      read: { t: 'Not read', s: 'archdoc doesn’t parse Kotlin or Swift yet, so these 139 files weren’t read. They are the native shells of the phone app. Nothing in them is shown or guessed.', rows: [['mobile/android/ · Kotlin', '74 files'], ['mobile/ios/ · Swift', '61 files'], ['other', '4 files']] },
      unres: { t: 'Couldn’t be resolved', s: 'Each is a call whose target is only known when the app runs. It is shown where it happens, and never guessed.', rows: [['oauth.repository.ts:38', 'the identity provider’s address'], ['machine-learning.repository.ts:31', 'the model URL, from configuration'], ['notification.repository.ts:77', 'a webhook address'], ['map.repository.ts:52', 'the tile server, from settings'], ['storage.repository.ts:118', 'an external library path']], more: 'See all 11 →' },
      gen: { t: 'How it was made', s: isC ? 'Every box, arrow and name was extracted from the code. Without AI, the sentences come from templates over those facts.' : 'Every box, arrow and name was extracted from the code. AI wrote the plain sentences on top, from those facts only, and each such block says so.', rows: [['archdoc', '0.5.0'], ['commit', '9c3e7d1 · 18 Oct'], ['AI', isC ? 'not used' : isL ? 'your Anthropic key' : 'on, within the cap'], ['took', '3 min 12 s']] },
      egress: { t: isP ? 'What left the publisher’s machine' : 'What left this machine', s: 'Only the facts the plain sentences are written from — names, kinds and how parts connect. No file contents, no secrets.', rows: [['18 Oct 14:21 · api.anthropic.com', '11.2 KB'], ['18 Oct 14:22 · api.anthropic.com', '6.9 KB']] },
      corr: { t: 'Corrections in force', s: 'Rules the publisher wrote over what archdoc read. This site shows them; it can’t change them.', rows: [['redis is a queue, not a cache', 'rules.yaml:3'], ['e2e/ is hidden from the map', 'rules.yaml:9']] },
    };
    const ap = AP[(rail || '').replace('about-', '')];
    out.apOpen = rail.startsWith('about-') && !!ap;
    out.ap = ap ? { ...ap, rows: ap.rows.map(([a, b]) => ({ a, b })), hasMore: !!ap.more } : { rows: [] };
    if (out.apOpen) out.railTitle = 'About these docs';

    // Settings: repository · Account settings · This machine
    const SR = (k, v, s2) => ({ k, v, on: go(screen, { sub: s2 }) });
    let L0 = '', IQ = '', IS = '', rows = [];
    if (screen === 'settings') {
      L0 = 'Settings'; IQ = 'How should this repository behave?';
      if (isL) { IS = 'On this machine, immich checks one plan and has 2 corrections in force. Watch mode is off.'; rows = [SR('Plans', 'docs/plans/album-comments.md', 'plans'), SR('Your corrections', '2 rules in rules.yaml', 'corrections'), SR('Watch mode', 'off', 'watch')]; }
      else { IS = 'immich follows main, is private, and checks one plan. For AI and notifications it uses your account’s defaults.'; rows = [SR('Branch and visibility', 'main · private', 'branch'), SR('Plans', 'docs/plans/album-comments.md', 'plans'), SR('Your corrections', '2 rules · a new one opens a pull request', 'corrections'), SR('Notifications', 'your account’s defaults: your agent, and email', 'notify'), SR('AI', 'on · your account’s default', 'ai')]; }
    } else if (screen === 'account') {
      L0 = 'Account settings'; IQ = 'How is archdoc set up for me?';
      IS = st === 'cap' ? 'Signed in as cruzambrociogl, through GitHub. This month’s AI cap was reached on 17 Oct, so plain sentences come from templates until 1 Nov.' : 'Signed in as cruzambrociogl, through GitHub. AI explanations are on, within a $10 monthly cap, and your agent and email tell you what changed.';
      rows = [SR('Profile and GitHub', 'Cruz Ambrocio · cruzambrociogl', 'profile'), SR('AI usage and billing', st === 'cap' ? 'cap reached on 17 Oct · billing not set up' : '$4.10 of $10 this month · billing not set up', 'ai'), SR('Agent tokens', '1 token · Claude Code, on laptop', 'agent'), SR('Notification defaults', 'your agent, and email', 'notify'), SR('Theme default', 'follows the system', 'theme')];
    } else if (screen === 'machine') {
      L0 = 'This machine'; IQ = 'How is archdoc set up on this machine?';
      IS = 'archdoc reads folders where they are and sends nothing, except facts to your own model key when you ask for AI explanations.';
      rows = [SR('AI', 'your Anthropic key, from ANTHROPIC_API_KEY · shown, not changed here', 'ai'), SR('Connect your agent', 'archdoc mcp', 'agent'), SR('Theme default', 'follows the system', 'theme')];
    }
    const SUBS = {
      settings: {
        plans: { q: 'What should the code be checked against?', s: 'One plan is checked on every push: “Comments on albums”. A plan can be a Markdown file, a GitHub issue, or your agent’s task.' },
        corrections: isL ? { q: 'What have you corrected?', s: '2 corrections are in force, in rules.yaml. A new one is shown to you before archdoc writes it.' } : { q: 'What have you corrected?', s: '2 corrections are in force. A new one opens a pull request on immich, and applies when you merge it.' },
        watch: { q: 'Should it update as you work?', s: 'With watch mode on, archdoc updates the docs when files change while the app is open. It is off.' },
        branch: { q: 'Which branch, and who can see it?', s: 'immich follows main and is private: only you, and the people you share a link with.' },
        notify: { q: 'How should archdoc tell you about immich?', s: 'As your account’s defaults say: through your agent after each session, and by email for pushes that didn’t come from one.' },
        ai: { q: 'Should immich use AI explanations?', s: 'Yes, as your account’s default. Turn it off here to write immich’s sentences from templates only.' },
      },
      account: {
        profile: { q: 'Who are you signed in as?', s: 'Cruz Ambrocio, through GitHub, as cruzambrociogl.' },
        ai: st === 'cap' ? { q: 'How much AI may archdoc use?', s: 'The $10 cap was reached on 17 Oct. Since then the plain sentences come from templates, every screen says so, and nothing proven is missing.' } : { q: 'How much AI may archdoc use?', s: 'AI writes the plain sentences on top of the proven facts. This month it has used $4.10 of a $10 cap.' },
        agent: { q: 'How does my coding agent use this?', s: 'Your agent can ask archdoc about your repositories while it works, and is told what changed after each session.' },
        notify: { q: 'How should archdoc tell you?', s: 'Through your agent after each session, and by email for pushes that didn’t come from one. A repository can change this in its own Settings.' },
        theme: { q: 'Which theme?', s: 'archdoc follows your system’s theme. ◐ in the top bar changes it for this visit.' },
      },
      machine: {
        ai: { q: 'Where do the plain sentences come from?', s: 'From your own Anthropic key, read from ANTHROPIC_API_KEY in the environment archdoc starts in. It is shown here, and never changed here.' },
        agent: { q: 'How does my coding agent use this?', s: 'On this machine the agent talks to archdoc directly. Add the server once; no token is needed.' },
        theme: { q: 'Which theme?', s: 'archdoc follows your system’s theme. ◐ in the top bar changes it for this session.' },
      },
    };
    const sb = (SUBS[screen] || {})[sub];
    const SIM = { branch: [['Branch', 'main'], ['Visibility', 'private · link-only · public'], ['Updates', 'on every push to main']], watch: [['Watch mode', 'off'], ['Watches', 'the working copy of ~/code/immich'], ['Waits', '5 seconds after the last change']], profile: [['Name', 'Cruz Ambrocio · from GitHub'], ['GitHub', 'cruzambrociogl'], ['The archdoc app', 'installed on 1 account · cruzambrociogl'], ['Sign out', 'of archdoc in this browser']], theme: [['Theme default', 'follows the system · light · dark']] };
    const simRows = screen === 'settings' && sub === 'ai' ? [['AI explanations for immich', 'on · your account’s default'], ['Or', 'off for immich only · templates only']] : SIM[sub] || [];
    const LINK = screen === 'settings' && sub === 'notify' ? { l: 'Change the defaults → Account settings › Notification defaults', on: go('account', { sub: 'notify' }) } : screen === 'settings' && sub === 'ai' ? { l: 'The cap and this month’s use → Account settings › AI usage and billing', on: go('account', { sub: 'ai' }) } : screen === 'machine' && sub === 'ai' ? { l: 'What left this machine → About these docs', on: go('about') } : null;
    out.ss = { label: sb ? L0 + ' · ' + (sb.q || '') : L0, index: !sb, isSub: !!sb, indexQ: IQ, indexSentence: IS, rows, q: sb ? sb.q : '', sentence: sb ? sb.s : '',
      aiAcct: screen === 'account' && sub === 'ai', cap: st === 'cap', aiL: screen === 'machine' && sub === 'ai', corrL: screen === 'settings' && sub === 'corrections' && isL, corrH: screen === 'settings' && sub === 'corrections' && !isL, agent: sub === 'agent', agentH: screen === 'account', agentL: screen === 'machine', plans: sub === 'plans', notify: sub === 'notify',
      simple: simRows.length > 0, simpleRows: simRows.map(([k, v]) => ({ k, v })), hasLink: !!LINK, link: LINK || { l: '', on: () => {} },
      usage: [['immich', '$3.20'], ['archdoc › engine', '$0.90']].map(([k, v]) => ({ k, v })),
      notifyRows: (screen === 'settings' ? [['Your agent', 'on · after each session', 'default'], ['Email', 'on · for pushes not from an agent', 'default'], ['Pull-request comments', 'off · for work that arrives as pull requests', 'default']] : [['Your agent', 'on · after each session', 'laptop'], ['Email', 'on · for pushes not from an agent', 'cruz@…'], ['Pull-request comments', 'off · for work that arrives as pull requests', '']]).map(([k, v, r]) => ({ k, v, r })),
      notifyNote: screen === 'settings' ? 'Each row follows your account’s default until you change it here, for immich only.' : 'Each says the same thing in the same words: the change story, and the plan check if a plan is set.',
      rules: '- part: redis\n  kind: queue        # not a cache\n- hide: e2e/\n  reason: test harness, not the product',
      newRule: '+ - call: map.repository.ts:52\n+   to: outside "map tiles"\n+   at: tiles.immich.cloud',
      asks: [['who writes the users table?', 'auth at sign-up, users when a profile changes, user-admin when an admin creates or deletes one.'], ['what does POST /albums/:id/comments set off?', 'one write to album_comment and the job album-comment.notify, which calls Firebase Cloud Messaging.'], ['is anything in my plan missing?', 'two requirements look missing: deleting a comment, and showing comments on the album page.']].map(([q, a]) => ({ q, a })),
      tabs: [['Claude Code', 1], ['Cursor'], ['Other MCP clients']].map(([l, on]) => ({ l, w: on ? 600 : 400, c: on ? 'var(--ink)' : 'var(--mu)', bar: on ? 'inset 0 -2px 0 var(--ac)' : 'none' })),
    };
    out.goSettings = go('settings');

    // Home
    const thumb = [[6, 18, 18, 12, '#3F5B72'], [30, 8, 22, 12, '#3F5B72'], [30, 28, 22, 12, '#3F5B72'], [60, 18, 26, 14, '#3F5B72'], [94, 6, 20, 10, '#1E6B66'], [94, 20, 20, 10, '#1E6B66'], [94, 34, 20, 10, '#3F5B72']].map(([x, y, w, h, s]) => ({ x, y, w, h, s }));
    const cardRepo = (name, path, lines, last, on, o = {}) => ({ name, path, lines, last, on, kind: '', hasKind: false, thumb, dash: 'solid', gen: false, ...o });
    const line = (who, k, text) => ({ who, hasWho: !!who, ...SL(k, text) });
    const sysCard = cardRepo('archdoc', isL ? '~/code/archdoc' : '2 repositories', [line('engine', 'changed', isL ? '2 commits changed the architecture since you last opened it' : '2 pushes changed the architecture since you last looked'), line('platform', 'current', 'up to date · uses the engine at v0.3.0')], 'Latest: the engine added archdoc mcp, 17 Oct', go('system'), { kind: 'System', hasKind: true });
    const immCard = cardRepo('immich', isL ? '~/code/immich' : 'immich-app/immich · private fork', (isL ? [line('', 'stale', 'Out of date — your working copy is 14 files ahead'), line('', 'changed', '3 commits changed the architecture since you last opened it')] : [line('', 'changed', '3 pushes changed the architecture since you last looked')]), 'Latest: comments on albums, 18 Oct', go('overview'));
    const third = isL ? cardRepo('side-quest', '~/code/side-quest', [line('', 'pub', 'never read')], '', () => {}, { gen: true, thumb: [], dash: 'dashed' }) : cardRepo('trailnotes', 'cruzambrociogl/trailnotes · private', [line('', 'current', 'up to date')], 'Last changed 14 Oct: a route that exports a trail', () => {});
    out.hm = { empty: st === 'empty', full: st !== 'empty', cards: [sysCard, immCard, third],
      sentence: isL ? 'Two folders changed the architecture since you last opened them: immich and the engine. side-quest has never been read.' : 'Two of your repositories changed since you last looked: immich, three times, and the engine, twice.',
      action: isL ? 'Open a folder' : 'Connect a repository', hasAction: isL || st === 'empty', actionOn: isL ? () => {} : go('connect'), feed: isH, emptySentence: isL ? 'No folders yet. Open one, and archdoc reads it on this machine — free, and nothing is sent.' : 'No repositories yet. Connect one from GitHub, or try a public one first.' };

    // System map
    const sysBox = (id, name, path, k, text, meta, what) => ({ id, name, path, what, ...SL(k, text), gfx: k === 'current' ? '#4A6B3F' : 'transparent', meta, on: () => set({ rail: 'repo', sel: id }), ol: rail === 'repo' && sel === id ? '2px solid #A31F62' : 'none' });
    out.sy = { engine: sysBox('engine', 'engine', isL ? '~/code/archdoc/archdoc' : 'cruzambrociogl/archdoc', 'changed', isL ? '2 commits changed the architecture since you last opened it' : '2 pushes changed the architecture since you last looked', 'Go · at v0.5.0', 'Reads a repository and writes its architecture docs.'), platform: sysBox('platform', 'platform', isL ? '~/code/archdoc/archdoc-platform' : 'cruzambrociogl/archdoc-platform', 'current', 'Up to date', 'Go, TypeScript', 'The archdoc website: accounts, connected repositories, updates on every push.'),
      a1: { on: () => set({ rail: 'arrow', sel: 'go' }), bg: rail === 'arrow' && sel === 'go' ? '#F1E4EA' : '#FFFFFF' }, a2: { on: () => set({ rail: 'arrow', sel: 'app' }), bg: rail === 'arrow' && sel === 'app' ? '#F1E4EA' : '#FFFFFF' }, a3: { on: () => set({ rail: 'arrow', sel: 'brew' }), bg: rail === 'arrow' && sel === 'brew' ? '#F1E4EA' : '#FFFFFF' }, a4: { on: () => set({ rail: 'arrow', sel: 'bundle' }), bg: rail === 'arrow' && sel === 'bundle' ? '#F1E4EA' : '#FFFFFF' } };
    const bundled = st === 'bundled';
    Object.assign(out.sy, { pair: !bundled, bundle: bundled, p1: bundled ? { d: 'M538 136 H344', w: 3.5 } : { d: 'M538 104 H344', w: 1.5 }, p2: bundled ? { d: 'M538 136 H344', w: 3.5 } : { d: 'M538 174 H344', w: 1.5 } });
    const ARW = {
      go: { k: 'Code · the platform imports the engine’s Go module', drift: true, a: 'In the platform', aRef: 'archdoc-platform/go.mod:7', aCode: 'require github.com/cruzambrociogl/archdoc v0.3.0', b: 'In the engine', bRef: 'archdoc/go.mod:1', bCode: 'module github.com/cruzambrociogl/archdoc', c: 'the engine’s latest tag is v0.5.0 · 2 releases ahead' },
      app: { k: 'Code · the platform installs the engine’s app package', drift: true, a: 'In the platform', aRef: 'archdoc-platform/web/package.json:14', aCode: '"@archdoc/app": "0.3.0"', b: 'In the engine', bRef: 'archdoc/web/package.json:2', bCode: '"name": "@archdoc/app", "version": "0.5.0"', c: 'the engine’s package is at 0.5.0 · 2 releases ahead' },
      bundle: { list: true, k: '6 links between the platform and the engine', items: [['Code', 'imports the Go module at v0.3.0', 'archdoc-platform/go.mod:7 ↔ archdoc/go.mod:1'], ['Code', 'installs @archdoc/app at 0.3.0', 'archdoc-platform/web/package.json:14 ↔ archdoc/web/package.json:2'], ['Code', 'uses the engine’s model types', 'archdoc-platform/internal/run/run.go:12 ↔ archdoc/model/model.go:1'], ['Code', 'uses the engine’s progress callback', 'archdoc-platform/internal/run/progress.go:8 ↔ archdoc/engine/progress.go:14'], ['Images', 'runs the engine’s image, 0.3.0', 'archdoc-platform/deploy/compose.yml:22 ↔ archdoc/.goreleaser.yaml:30'], ['Calls', 'calls archdoc serve at ENGINE_URL', 'archdoc-platform/config/platform.go:41 ↔ archdoc/cmd/serve.go:57']] },
      brew: { k: 'Suggested · distribution · the formula installs the engine’s releases', drift: false, a: 'In homebrew-archdoc', aRef: 'homebrew-archdoc/Formula/archdoc.rb:4', aCode: 'url "https://github.com/cruzambrociogl/archdoc/releases/download/v0.5.0/…"', b: 'In the engine', bRef: 'archdoc/.goreleaser.yaml:12', bCode: 'release: { github: { owner: cruzambrociogl, name: archdoc } }', c: 'it isn’t in this system; add it, or not' },
    };
    const aw = ARW[sel] || ARW.go;
    out.arw = { open: rail === 'arrow' && !aw.list, isList: rail === 'arrow' && !!aw.list, ...aw, list: (aw.items || []).map(([a, b, c]) => ({ a, b, c })) };
    const box = sel === 'engine' ? out.sy.engine : out.sy.platform;
    out.rbox = { open: rail === 'repo', ...box, open2: sel === 'platform' };
    if (rail === 'arrow') out.railTitle = 'Evidence for this link';
    if (rail === 'repo') out.railTitle = 'Repository';

    // System what changed / settings
    out.sc = { rows: [{ d: '17 Oct', r: 'engine', s: 'This push added a command, archdoc mcp, that serves the model to coding agents.', v: 'v0.5.0' }, { d: '15 Oct', r: 'engine', s: 'This push added a progress callback, which the platform can relay while generating.', v: 'v0.4.0' }] };
    out.ys = { rows: [{ n: 'engine', p: isL ? '~/code/archdoc/archdoc' : 'cruzambrociogl/archdoc', a: 'Remove' }, { n: 'platform', p: isL ? '~/code/archdoc/archdoc-platform' : 'cruzambrociogl/archdoc-platform', a: 'Remove' }], how: isL ? 'Locally, a system is a folder that holds several repositories — here ~/code/archdoc — or a workspace file that lists them.' : 'A system is the repositories you put in it. archdoc only suggests.' };

    // Landing
    const gal = [['immich-app', 'immich', 'A photo app: web and mobile clients, one NestJS server, Postgres, and a machine-learning service.', 'read at 9c3e7d1 · 18 Oct', false], ['supabase', 'supabase', 'A Postgres platform: a dashboard and an API gateway in front of separate auth, REST, realtime and storage services.', 'read at 1f8e2a9 · 17 Oct', false], ['mastodon', 'mastodon', 'A social network server: a Rails app with a React front end, Postgres, Redis and Sidekiq workers.', 'partly read · its Ruby server is not read', true], ['excalidraw', 'excalidraw', 'A drawing app that runs in the browser, with an optional room server for drawing together.', 'read at 6b04d11 · 16 Oct', false], ['n8n-io', 'n8n', 'A workflow tool: an editor, a server that runs workflows, and workers that take jobs from a queue.', 'read at 22ac7e0 · 12 Oct', false], ['plausible', 'analytics', 'Not read: it is written in Elixir, which archdoc doesn’t parse yet.', 'not read', true]];
    out.ld = { gallery: gal.map(([o, n, s, note, warn]) => ({ o, n, s, note, nc: warn ? 'var(--oc)' : 'var(--mu)', thumb: n === 'analytics' ? [] : thumb, hatch: n === 'analytics' ? 'repeating-linear-gradient(135deg,#E3E6E5 0 4px,#FFFFFF 4px 8px)' : 'none' })), msg: st === 'notgh' || st === 'private', msgText: st === 'notgh' ? 'That isn’t a GitHub repository link. archdoc reads links like github.com/immich-app/immich.' : 'github.com/cruzambrociogl/trailnotes is private, or doesn’t exist. Sign in with GitHub to read a private repository.', input: st === 'notgh' ? 'gitlab.com/fdroid/fdroidclient' : st === 'private' ? 'github.com/cruzambrociogl/trailnotes' : '' , ph: !(st === 'notgh' || st === 'private') };

    // Generating
    const GN = (n, x, y, w, h, t, col, o = {}) => ({ n, x, y, w, h, t, s: col[0], f: col[1], ink: col[2], dash: 'solid', ...o });
    const Bc = c.B, Tc = c.T, Pc = c.dark ? ['#7D8A87', '#111A18', '#98A2A0'] : ['#98A2A0', '#FFFFFF', '#46514F'];
    const genRepo = { toobig: 'torvalds/linux', partial: 'mastodon/mastodon' }[st] || 'supabase/supabase';
    const GS = {
      default: { q: 'Is it working, and what is it finding?', s: 'Reading supabase. 9 apps and services found so far; now reading TypeScript in apps/studio.', lines: ['Cloned main at 1f8e2a9 · 41,212 files', 'Found 9 apps and services in docker/docker-compose.yml', 'Read the Postgres schema: 47 tables so far', 'Reading TypeScript in apps/studio — 212 pages so far'], pic: true },
      toobig: { q: 'Can archdoc read this?', s: 'linux is too big for the hosted reader: about 89,000 files, and the limit is 50,000. On your own machine there is no limit.', lines: [], pic: false, act: 'Run it on your machine', actS: 'brew install archdoc, then archdoc in the folder' },
      timeout: { q: 'What happened?', s: 'The read stopped at the 10-minute limit while reading TypeScript in apps/studio. Nothing was kept.', lines: ['Cloned main at 1f8e2a9 · 41,212 files', 'Found 9 apps and services', 'Read the Postgres schema: 61 tables', 'Stopped at 10:00 in apps/studio/components/ — 486 pages read'], pic: false, act: 'Run it on your machine', actS: 'or try again later; a busy reader is slower' },
      partial: { q: 'What could archdoc read?', s: 'archdoc read mastodon’s front end and how it is deployed, but not its server, which is Ruby. What it read is shown, marked as partial.', lines: [], pic: false, bar: true, act: 'Open what was read', actS: 'the Overview says, first, that it is partial' },
      failed: { q: 'What happened?', s: 'The read failed: GitHub refused the clone three times, with “repository unavailable”. Nothing was kept.', lines: [], pic: false, act: 'Try again', actS: 'if it keeps failing, the repository may have moved' },
      private: { q: 'Can archdoc read this?', s: 'This repository is private, or doesn’t exist. Sign in with GitHub to read a private repository; archdoc only sees what you allow.', lines: [], pic: false, act: 'Sign in with GitHub', actS: 'then pick it from your repositories' },
    };
    const gs = GS[st] || GS.default;
    out.gn = { ...gs, lines: gs.lines.map((t, i) => ({ t, c: i === gs.lines.length - 1 && st === 'default' ? 'var(--ink)' : 'var(--mu)', w: i === gs.lines.length - 1 && st === 'default' ? 600 : 400 })), hasLines: gs.lines.length > 0, hasAct: !!gs.act, bar: !!gs.bar, leave: st === 'default', leaveText: signedIn ? 'You can leave — we’ll tell you when it’s done.' : 'Leave this open, or come back to this link; the result will be here.',
      nodes: [GN('studio', 30, 40, 150, 52, 'Next.js · 212 pages so far', Bc), GN('kong', 230, 40, 150, 52, 'API gateway', Bc), GN('auth', 440, 10, 140, 50, 'Go', Bc), GN('rest', 440, 72, 140, 50, 'PostgREST', Bc), GN('realtime', 440, 134, 140, 50, 'Elixir · not read', Pc, { dash: 'dashed' }), GN('storage', 440, 196, 140, 50, 'TypeScript', Bc), GN('db', 650, 100, 150, 56, 'Postgres · 47 tables', Tc), GN('functions', 230, 170, 150, 52, 'named · not read', Pc, { dash: 'dashed' }), GN('meta', 650, 196, 150, 50, 'named · not read', Pc, { dash: 'dashed' })] };
    if (screen === 'generating') {
      out.tb = { ...c.tb, crumbs: !c.phone, title: c.phone, status: !c.phone && !['toobig', 'private', 'failed', 'timeout'].includes(st), search: false, searchIcon: false, share: false };
      out.phoneTitle = { repo: genRepo, page: st === 'partial' ? 'Partly read' : 'Updating' };
      out.crumbs = [{ l: genRepo, sep: false, sw: '', w: 500, c: 'var(--ink)', bg: 'transparent', ff: "'JetBrains Mono',monospace", fz: 12.5, on: () => {} }];
      out.pill = { ...glyph.gen, text: st === 'partial' ? 'Partly read' : 'Updating…', bg: 'transparent' };
    }
    if (screen === 'landing') out.tb = { ...c.tb, crumbs: false, title: false, burger: false, logo: true, status: false, search: false, searchIcon: false, share: false };
    out.goGallery = go('overview');

    // Connect
    out.cn = { promise: st !== 'pick', pick: st === 'pick',
      repos: [['cruzambrociogl/archdoc', 'public', true], ['cruzambrociogl/archdoc-platform', 'private', true], ['cruzambrociogl/homebrew-archdoc', 'public', false], ['cruzambrociogl/immich', 'private fork', true], ['cruzambrociogl/trailnotes', 'private', true]].map(([n, v, on]) => ({ n, v, bg: on ? 'var(--ink)' : 'transparent', note: on ? 'already connected' : '' })) };
    out.goPick = () => set({ st: 'pick' });
    return out;
  };

  // The §4.8 states: the review bar's state picker, and every notice, progress card, rail wait,
  // toast, dialog and access page they show.
  ARCHDOC.states = function (o, c, self) {
    const { sit, tick, reduced, motion, glyph, set, dark, B, T, G, phone, isH } = c;
    const chipS = (on, label, pick) => ({ label, pick, bg: on ? '#15201E' : '#FBFCFC', fg: on ? '#FBFCFC' : '#15201E', bd: on ? '#15201E' : '#C8CFCD' });
    const H = { place: 'hosted', role: 'owner' };
    const DEF = { rail: '', menu: '', sub: '', sel: '', q: '', drawer: false, aiStep: '', status: undefined, cmp: false, ev: false, tick: 0, stopped: false, stopTick: 0, toastX: null, typed: '', ovList: false, tnGone: false, banOpen: false, level: 'containers', view: 'all', role: 'owner' };
    const GR = [
      ['Loading in a page', [['ask', 'Ask answering', { ...H, screen: 'overview', st: 'default', rail: 'ask', askQ: 'where does face detection happen?' }], ['search', 'Search while typing', { ...H, screen: 'overview', st: 'default', menu: 'search', q: 'album com' }], ['rail', 'Rail opening', { ...H, screen: 'map', st: 'default', rail: 'inspector', sel: 'immich-server' }], ['mapdraw', 'Map drawing Supabase', { place: 'public', screen: 'map', st: 'default' }], ['pr', 'Correction → pull request', { ...H, screen: 'settings', sub: 'corrections', st: 'default' }], ['install', 'GitHub App installing', { ...H, screen: 'connect', st: 'default' }], ['agent', 'Agent’s first call', { ...H, screen: 'account', sub: 'agent', st: 'default' }]]],
      ['Errors', [['offline', 'Offline', { ...H, screen: 'overview', st: 'default' }], ['down', 'archdoc down', { ...H, screen: 'overview', st: 'default' }], ['aikey', 'AI key refused', { place: 'local', screen: 'overview', st: 'noai' }], ['aicredit', 'AI out of credit', { place: 'local', screen: 'overview', st: 'noai' }], ['aidown', 'AI provider down', { ...H, screen: 'overview', st: 'noai' }], ['revoked', 'GitHub access removed', { ...H, screen: 'home', st: 'default' }], ['renamed', 'Repository renamed', { ...H, screen: 'overview', st: 'default' }], ['deleted', 'Repository deleted', { ...H, screen: 'home', st: 'default' }], ['hook', 'Pushes stopped arriving', { ...H, screen: 'home', st: 'default' }]]],
      ['Feedback', [['copied', 'Copied', { ...H, screen: 'overview', st: 'default', menu: 'share' }], ['revoke', 'Revoke a token', { ...H, screen: 'account', sub: 'agent', st: 'default' }], ['remove', 'Remove from a system', { ...H, screen: 'syssettings', st: 'default' }], ['disconnect', 'Disconnect GitHub', { ...H, screen: 'account', sub: 'profile', st: 'default' }], ['delete', 'Delete the account', { ...H, screen: 'account', st: 'default' }]]],
      ['While looking', [['newer', 'A newer version arrives', { ...H, screen: 'changed', st: 'default' }], ['terminal', 'Update running in the terminal', { place: 'local', screen: 'overview', st: 'default' }]]],
      ['Access', [['noaccess', 'Private link, no access', { place: 'hosted', screen: 'overview', st: 'default', role: 'viewer' }], ['gonepart', 'Part gone', { ...H, screen: 'reference', sub: 'components', st: 'default' }], ['gonepage', 'Page gone', { ...H, screen: 'reference', st: 'default' }], ['gonever', 'Version no longer on main', { ...H, screen: 'overview', st: 'default' }]]],
      ['Accessibility', [['list', 'Picture as a list', { ...H, screen: 'overview', st: 'default', ovList: true }]]],
      ['Email and legal', [['signin', 'Sign in', { place: 'public', screen: 'overview', st: 'default' }], ['footer', 'Website footer', { place: 'public', screen: 'landing', st: 'default' }]]],
    ];
    const sitGroups = GR.map(([l, items]) => ({ l, chips: items.map(([id, label, cfg]) => chipS(sit === id, label, () => self.S({ ...DEF, ...cfg, sit: id }))) }));
    sitGroups[0].chips.unshift(chipS(!sit, 'None', () => self.S({ ...DEF, sit: '' })));
    sitGroups[5].chips.push(chipS(motion === 'reduced', 'Reduced motion', () => self.S({ motion: motion === 'reduced' ? 'full' : 'reduced' })));
    sitGroups[6].chips.push(chipS(false, 'Email unsubscribe ↗', () => { window.location.href = 'App Notifications.dc.html'; }));

    const out = { rv: { ...o.rv, sitGroups } };
    const blank = { show: false, acts: [], steps: [], rows: [], lose: [], keep: [], nodes: [], edges: [] };
    Object.assign(out, { ban: blank, act: blank, acc: blank, dlg: blank, mpw: blank, askS: { on: false }, rw: { name: '', line: '', dot: 1 }, rl: { ...o.rl, wait: false } });
    out.sr = { ...o.sr, busy: false, busyDot: 1, busyText: '' };
    const tx = self.g('toastX', null);
    const toastOf = x => ({ show: true, undo: false, ...x, onUndo: () => { const u = x.undoSet || {}; self.S({ toastX: null, ...u }); if (x.undoMsg) setTimeout(() => self.toastOn('Undone', x.undoMsg), 0); } });
    out.toast = tx ? toastOf(tx) : { show: false, onUndo: () => {} };
    out.copyLink = () => self.toastOn('Copied', isH ? 'the link to this page, pinned to the 18 Oct push · 9c3e7d1' : 'the link to this page');
    out.copyWf = () => self.toastOn('Copied', 'the workflow, for .github/workflows/archdoc.yml');

    const A = (l, on, primary) => ({ l, on: on || (() => {}), bg: primary ? 'var(--inv)' : 'transparent', fg: primary ? 'var(--invf)' : 'var(--ac)', pad: primary ? '6px 14px' : '6px 0' });
    const clear = () => self.S({ sit: '' });
    const warn = { g: '!', gb: 'solid', gc: 'var(--ink)', gf: 'transparent', gr: '3px', gt: 'var(--ink)' };
    const info = { g: 'i', gb: 'solid', gc: 'var(--ink)', gf: 'transparent', gr: '50%', gt: 'var(--ink)' };
    const ban = (g, what, still, todo, acts = [], fold) => { const open = !fold || !!self.g('banOpen', false); out.ban = { show: true, ...g, what, still, todo: todo || '', acts, canFold: !!fold, open, foldL: open ? 'Less' : 'What still works', onFold: () => self.S({ banOpen: !open }), showStill: open && !!still, showTodo: open && !!todo, showActs: open && acts.length > 0 }; };
    const dot = reduced ? 1 : (tick % 2 ? .3 : 1);
    const step = (l, state, r = '') => ({ l, r, g: state === 'done' ? '●' : state === 'now' ? '◐' : '○', c: state === 'next' ? 'var(--mu)' : 'var(--ink)', w: state === 'now' ? 600 : 400, op: state === 'now' ? dot : 1 });
    const actCard = (q, s2, steps, acts = []) => { out.act = { show: true, q, s: s2, steps, acts, hasActs: acts.length > 0 }; };
    const gate = a => { const g2 = { show: true, label: 'Access', q: '', s: '', s2: '', foot: '', rows: [], acts: [], parts: [], legal: false, ...a }; g2.rows = g2.rows.map(r => ({ ff: "'Public Sans',sans-serif", on: () => {}, ...r })); g2.hasRows = g2.rows.length > 0; g2.hasParts = g2.parts.length > 0; g2.hasS2 = !!g2.s2; g2.hasFoot = !!g2.foot; g2.hasActs = g2.acts.length > 0; out.acc = g2; out.is = { ...o.is, page: true, overview: false, changed: false, plan: false, map: false }; out.is2 = {}; for (const k in o.is2) out.is2[k] = false; out.loading = false; out.hint = { ...o.hint, show: false }; };
    const bare = crumb => { out.showMenu = false; out.hasMenu = false; out.drawerOpen = false; out.tb = { ...o.tb, burger: false, logo: true, title: false, status: false, search: false, searchIcon: false, share: false, more: false, crumbs: !phone && !!crumb }; out.crumbs = crumb && o.crumbs && o.crumbs.length ? [{ ...o.crumbs[o.crumbs.length - 1], l: crumb, sep: false, sw: '', on: () => {} }] : []; };
    const mono = "'JetBrains Mono',monospace";

    // Overview picture, and the same picture as a list (phone, and the text alternative)
    const listOpen = !!self.g('ovList', false);
    const srOnly = { position: 'absolute', width: 1, height: 1, overflow: 'hidden', clip: 'rect(0 0 0 0)', whiteSpace: 'nowrap' };
    const noaiO = !!(o.ov && o.ov.noai);
    const P = (id, n, k, does, to, col, unres = '') => ({ n, k, does, hasDoes: !noaiO && !!does, to, hasTo: !!to, s: col[0], f: col[1], unres, hasUnres: !!unres, on: () => self.S({ sel: id, rail: 'inspector', menu: '' }) });
    out.ovl = { pic: !phone && !listOpen, toggle: !phone, toggleL: listOpen ? 'Show the picture' : 'Read the picture as a list', onToggle: () => self.S({ ovList: !listOpen }), listStyle: phone || listOpen ? { marginTop: 24 } : srOnly,
      head: 'Seven parts, from the people who use immich to what its server relies on.' + (noaiO ? '' : ' The one-line descriptions are written by AI.'),
      items: [P('user', 'user', 'a person', 'Opens immich in a browser or on a phone.', 'Uses immich-web and immich-mobile.', G), P('immich-web', 'immich-web', 'web app · SvelteKit', 'The site people open in a browser.', 'Calls immich-server.', B), P('immich-mobile', 'immich-mobile', 'phone app · Flutter', 'The app on iOS and Android.', 'Calls immich-server.', B), P('immich-server', 'immich-server', 'server · NestJS', 'Does the work behind every screen: uploads, albums, sharing and search.', 'Stores data in database, queues work in redis, and sends images to machine-learning.', B, '11 of its calls couldn’t be resolved'), P('database', 'database', 'PostgreSQL', 'Keeps everything; most of its 68 tables hang off assets and users.', '', T), P('redis', 'redis', 'job queue · Valkey', 'Holds the jobs waiting to run.', '', T), P('machine-learning', 'machine-learning', 'FastAPI', 'Finds faces, and what is in each photo.', '', B)] };

    // Loading inside a page
    if (sit === 'ask' && o.rl.ask) {
      const ANS = ['In the machine-learning service, started by the server.', 'For each new photo the server queues a face-detection job [1].', 'The job sends the image to machine-learning at /predict [2],', 'and the faces it finds are kept in the asset_face table [3].'];
      const stopped = !!self.g('stopped', false), t = stopped ? (self.g('stopTick', 0) || 0) : tick;
      const words = ANS.join(' ').split(' ');
      const nw = reduced ? ANS.slice(0, Math.min(4, Math.floor(t / 3))).join(' ').split(' ').filter(Boolean).length : Math.min(words.length, Math.max(0, t - 1) * 3);
      if (stopped || nw < words.length) {
        out.askS = { on: true, text: words.slice(0, nw).join(' '), writing: !stopped, isStopped: stopped, caret: stopped ? '' : ' ▍', caretOp: dot, status: stopped ? 'Stopped. What was written stays, and nothing more was asked.' : nw === 0 ? 'Reading the facts about face detection…' : 'Writing from 3 facts archdoc read · about $0.02 · estimate', stop: () => self.S({ stopped: true, stopTick: tick }), again: () => self.S({ stopped: false, tick: 0 }) };
        out.askD = { ...o.askD, known: false, unknown: false };
      }
    }
    if (sit === 'search' && o.m && o.m.search && tick < 6) {
      const hits = (o.sr.hits || []).slice(0, Math.min(2, tick));
      out.sr = { ...out.sr, hits, hasHits: hits.length > 0, busy: true, busyDot: dot, busyText: tick < 2 ? 'Searching immich for “' + (o.sr.q || '') + '”…' : 'Found in parts and routes so far; still looking through tables, jobs and pages' };
    }
    if (sit === 'rail' && o.rl.inspector && tick < 4) { out.rl = { ...out.rl, inspector: false, wait: true }; out.rw = { name: 'immich-server', line: 'Loading what immich-server does, who calls it, and its 98 components…', dot }; }
    if (sit === 'mapdraw') {
      const P2 = dark ? ['#7D8A87', '#111A18', '#98A2A0'] : ['#98A2A0', '#FFFFFF', '#46514F'];
      const NN = [['studio', 30, 40, 150, 52, 'Next.js · 212 pages', B], ['kong', 230, 40, 150, 52, 'API gateway', B], ['auth', 440, 10, 140, 50, 'Go', B], ['rest', 440, 72, 140, 50, 'PostgREST', B], ['realtime', 440, 134, 140, 50, 'Elixir · not read', P2, 1], ['storage', 440, 196, 140, 50, 'TypeScript', B], ['db', 650, 100, 150, 56, 'Postgres · 61 tables', T], ['functions', 230, 170, 150, 52, 'Deno · not read', P2, 1], ['meta', 650, 196, 150, 50, 'not read', P2, 1]];
      const k = Math.min(NN.length, tick + 1), arrows = tick >= 10, drawn = tick >= 12;
      out.mpw = { show: true, busy: !drawn, dot,
        nodes: NN.slice(0, k).map(([n, x, y, w, h, t2, col, nr], i) => ({ n, x, y, w, h, t: t2, s: col[0], f: col[1], ink: col[2], dash: nr ? 'dashed' : 'solid', op: !reduced && !drawn && i === k - 1 && k < NN.length ? .45 : 1 })),
        edges: arrows ? ['M180 66 H228', 'M380 66 H410 V35 H438', 'M380 66 H410 V97 H438', 'M380 66 H410 V159 H438', 'M380 66 H410 V221 H438', 'M580 35 H615 V118 H648', 'M580 97 H615 V128 H648', 'M580 221 H615 V140 H648'].map(d => ({ d })) : [],
        line: drawn ? 'supabase, read at 1f8e2a9 · dashed = named, not read · select a part to inspect it' : k < NN.length ? 'Drawing supabase: placing its apps and services, ' + k + ' of 9' : 'Drawing supabase: all 9 placed; now the 8 connections between them' };
      out.mp = { ...o.mp, isGraph: false, isData: false, sentence: 'supabase is made of nine parts. studio calls kong, which routes to auth, rest, realtime and storage; auth, rest and storage keep their data in db.' };
      out.crumbs = (o.crumbs || []).map(cr => cr.l === 'immich-app/immich' ? { ...cr, l: 'supabase/supabase' } : cr);
      out.phoneTitle = { ...o.phoneTitle, repo: 'supabase/supabase' };
    }
    if (sit === 'pr' && o.screen !== 'x') {
      const n = tick < 3 ? 0 : tick < 6 ? 1 : tick < 9 ? 2 : 3, S3 = i => i < n ? 'done' : i === n ? 'now' : 'next';
      actCard('Your correction', n < 3 ? 'Opening a pull request on cruzambrociogl/immich with your correction: map tiles are tiles.immich.cloud.' : 'Pull request #413 is open. The correction applies when you merge it.', [step('Writing the rule into rules.yaml, on a new branch', S3(0), 'archdoc/map-tiles'), step('Pushing the branch to GitHub', S3(1)), step('Opening the pull request', S3(2), n >= 3 ? '#413' : '')], n >= 3 ? [A('Open #413 on GitHub', null, true)] : []);
    }
    if (sit === 'install') {
      const done = tick >= 10;
      actCard('Connecting GitHub', done ? 'archdoc is installed on cruzambrociogl, with access to 5 repositories. Pick which ones to follow.' : 'Waiting for GitHub: finish installing archdoc in the GitHub tab that opened.', [step('The GitHub tab opened', 'done'), step('You choose the account and its repositories, on GitHub', done ? 'done' : 'now'), step('GitHub tells archdoc it is installed', done ? 'done' : 'next', done ? '14:32' : '')], done ? [A('Pick repositories', () => self.S({ sit: '', st: 'pick' }), true)] : [A('Open the GitHub tab again')]);
    }
    if (sit === 'agent') {
      const done = tick >= 12;
      actCard('Connecting Claude Code', done ? 'Claude Code asked its first question: “who writes the users table?” It is connected.' : 'Waiting for Claude Code… Add the server, then ask anything in a session; its first call shows here.', [step('Token made, for Claude Code on laptop', 'done'), step(done ? 'Claude Code called archdoc' : 'Waiting for Claude Code’s first call', done ? 'done' : 'now', done ? '14:32' : ''), step(done ? 'Claude Code asked its first question' : 'Its first question', done ? 'done' : 'next')]);
    }

    // Errors: what happened, what is still true, what to do
    const stillHere = 'This page keeps working with what it already loaded: the picture, the evidence and search within immich. Ask, Share and your other repositories wait for the connection.';
    if (sit === 'offline') { ban(warn, 'You’re offline since 14:31.', stillHere, 'It reconnects on its own when the network is back.', [A('Try now', null, true)], true); out.sr = { ...out.sr, ask: false }; }
    if (sit === 'down') { ban(warn, 'archdoc isn’t answering since 14:29.', 'The problem is on archdoc’s side, not yours. ' + stillHere, 'Nothing to do here; it tries again on its own. What is happening is on status.archdoc.dev.', [A('Try now', null, true), A('status.archdoc.dev')], true); out.sr = { ...out.sr, ask: false }; }
    const aiStill = 'Everything proven is here. The sentences on this page come from templates instead, and say so.';
    if (sit === 'aikey') ban(warn, 'The plain sentences couldn’t be written: Anthropic refused your key.', aiStill, 'Check ANTHROPIC_API_KEY in the shell archdoc started from, then update with AI explanations again. This try cost nothing.', [A('Update with AI explanations', () => self.S({ sit: '', menu: 'status', aiStep: 'confirm' }), true)]);
    if (sit === 'aicredit') ban(warn, 'The plain sentences couldn’t be written: your Anthropic account has no credit left.', aiStill, 'Add credit in the Anthropic console, then update with AI explanations again. This try cost nothing.', [A('Update with AI explanations', () => self.S({ sit: '', menu: 'status', aiStep: 'confirm' }), true)]);
    if (sit === 'aidown') ban(warn, 'The plain sentences for the 18 Oct push · 9c3e7d1 aren’t written yet: Anthropic isn’t answering.', 'Everything proven is here, with sentences from templates until then.', 'Nothing to do. archdoc tries again on its own, and this page shows the sentences on your next visit.');
    const cards = o.hm && o.hm.cards ? o.hm.cards : [];
    const tn = (lines, last) => cards.map(cd => cd.name === 'trailnotes' ? { ...cd, lines: lines.map(l => ({ who: '', hasWho: false, ...l })), last } : cd);
    if (sit === 'revoked') {
      ban(warn, 'GitHub access was removed on 20 Oct: the archdoc app is no longer installed on cruzambrociogl.', 'Every repository keeps its docs from its last push, and shared links still open. New pushes aren’t read, and corrections can’t open pull requests.', 'Install the app again and choose the same repositories. Nothing is lost.', [A('Install on GitHub', null, true)]);
      out.hm = { ...o.hm, sentence: 'archdoc can’t read your repositories since 20 Oct, when GitHub access was removed.', cards: cards.map(cd => ({ ...cd, lines: cd.lines.map(l => ({ ...l, ...warn, text: 'Not following pushes since 20 Oct' })) })) };
    }
    if (sit === 'hook') {
      const hook = 'No push in 9 days — immich usually gets one every day or two. Is archdoc still installed?';
      ban(warn, hook, 'Its docs show the 12 Oct push · b8d2a40. Anything pushed to main since then is not in them.', 'Check that the archdoc app is still installed on GitHub with immich selected, or read main now to see whether it moved.', [A('Check on GitHub', null, true), A('Read main now')]);
      out.hm = { ...o.hm, cards: cards.map(cd => cd.name === 'immich' ? { ...cd, lines: [{ who: '', hasWho: false, ...warn, text: hook }], last: 'Last push received: 12 Oct · b8d2a40' } : cd) };
    }
    if (sit === 'deleted') {
      const gone = !!self.g('tnGone', false);
      if (gone) out.hm = { ...o.hm, cards: cards.filter(cd => cd.name !== 'trailnotes') };
      else {
        ban(warn, 'cruzambrociogl/trailnotes was deleted on GitHub on 20 Oct.', 'Its docs from the 14 Oct push · a03c5e8 stay here, read-only, for 30 days: until 19 Nov, when they are deleted. Links to them open until then.', 'Nothing to do to keep them until then, or remove them now.', [A('Keep until 19 Nov', clear, true), A('Remove now', () => { self.S({ tnGone: true }); self.toastOn('Removed trailnotes', 'its docs and shared links are gone from archdoc', true, 'trailnotes is back, read-only', { tnGone: false }); })]);
        out.hm = { ...o.hm, cards: tn([{ ...warn, text: 'Deleted on GitHub on 20 Oct · read-only until 19 Nov, then deleted' }], 'Last push: 14 Oct · a03c5e8') };
      }
    }
    if (sit === 'renamed') ban(info, 'This repository was renamed on GitHub on 20 Oct: cruzambrociogl/immich is now cruzambrociogl/immich-fork.', 'archdoc followed it. The docs, the history, your corrections and shared links are unchanged, and old links open the new address.', '', [A('Got it', clear)]);

    // Feedback
    if (sit === 'copied' && !tx) out.toast = toastOf({ t: 'Copied', s: 'the link to this page, pinned to the 18 Oct push · 9c3e7d1' });
    if (sit === 'remove') {
      out.ys = { ...o.ys, rows: (o.ys && o.ys.rows || []).filter(r => r.n !== 'engine') };
      if (!tx) out.toast = { show: true, t: 'Removed engine from the archdoc system', s: 'its docs stay under Home', undo: true, onUndo: () => { self.S({ sit: '' }); setTimeout(() => self.toastOn('Undone', 'engine is back in the system'), 0); } };
    }
    const dlg = (t, s2, loseL, lose, keep, confirm, done, word) => { const tv = self.g('typed', '') || ''; const ok = !word || tv === word; out.dlg = { show: true, t, s: s2, loseL, lose: lose.map(l => ({ l })), keep: keep.map(l => ({ l })), confirm, typed: !!word, word: word || '', tv, onType: e => self.S({ typed: e.target.value }), dis: !ok, cBg: ok ? 'var(--inv)' : 'var(--ln2)', cFg: ok ? 'var(--invf)' : 'var(--mu)', cancel: clear, onConfirm: () => { if (!ok) return; self.S({ sit: '', typed: '' }); self.toastOn(done[0], done[1]); } }; };
    if (sit === 'revoke') dlg('Revoke the token for Claude Code on laptop?', 'Claude Code on that laptop stops reaching archdoc at once. A revoked token can’t be restored; a new one takes a minute.', 'What stops', ['Its questions to archdoc, from that laptop', 'The message after each session about what changed'], ['Your repositories and their docs', 'Email about pushes, which doesn’t use the token'], 'Revoke token', ['Token revoked', 'Claude Code on laptop can no longer reach archdoc']);
    if (sit === 'disconnect') dlg('Disconnect GitHub?', 'archdoc stops reading your repositories and signs you out. Connect again later to carry on where you left off.', 'What stops', ['Updates on every push, for your 4 repositories', 'Pull requests from your corrections', 'Signing in, which goes through GitHub'], ['The docs of each repository’s last push, read-only', 'Your corrections, plans and settings'], 'Disconnect GitHub', ['GitHub disconnected', 'you are signed out; your docs are kept']);
    if (sit === 'delete') dlg('Delete your archdoc account?', 'Everything archdoc keeps for you is deleted. Your code and your GitHub account are not touched.', 'What is deleted', ['The docs and history of your 4 repositories, and the archdoc system', 'Your corrections, plans and agent token', 'Every link you shared: they stop opening'], ['Your repositories on GitHub, every file in them, and the pull requests archdoc opened'], 'Delete account', ['Account deleted', 'archdoc no longer keeps anything for you'], 'cruzambrociogl');

    // While looking
    if (sit === 'newer') ban(glyph.changed, 'A newer push changed the architecture: the 20 Oct push · 2d7f5b1.', 'This page stays on the 18 Oct push · 9c3e7d1 until you choose.', '', [A('Show it', clear, true), A('Later', clear)]);
    if (sit === 'terminal') {
      out.pill = { ...o.pill, ...glyph.gen, text: 'Updating…' };
      out.sm = { ...o.sm, sentence: 'Updating from the terminal: archdoc generate started at 14:31 in ~/code/immich. The app waits for it, and shows the result when it ends.', update: false, aiIdle: false, aiConfirm: false, uncommitted: false, progress: true, note: true, noteText: 'Update is back here once it ends.' };
      ban(glyph.gen, 'An update started in the terminal is running: archdoc generate, since 14:31.', 'These docs, from 18 Oct at 14:22, stay as they are until it ends.', 'Nothing to do here; the app shows the result when it finishes.');
    }

    // Access
    if (sit === 'noaccess') { gate({ label: 'No access', q: 'Can I see this?', s: 'This repository is private, and the GitHub account you’re signed in with, maria-l, can’t see it.', s2: 'archdoc shows a private repository only to people who can see it on GitHub, or when its owner opens the link to anyone.', acts: [A('Ask cruzambrociogl for access', null, true), A('Sign in with another GitHub account')], foot: 'Asking sends cruzambrociogl an email with your GitHub name and this link, nothing else.' }); bare('cruzambrociogl/immich'); }
    if (sit === 'gonepart') gate({ label: 'Part gone', q: 'Where did it go?', s: 'asset-sync isn’t in immich any more. The 14 Oct push · e4d19f3 removed it, and sync took its place.', rows: [{ l: 'sync', s: 'sends the phone what changed since it last asked · GET /sync/stream', ff: mono, on: () => self.goTo('reference', { sub: 'components' }) }, { l: 'What changed in the 14 Oct push', s: 'the story of that push', on: () => self.goTo('changed', { st: 'sync' }) }], acts: [A('See asset-sync as it was, in the 12 Oct push · b8d2a40')], foot: 'The link you followed: archdoc.dev/cruzambrociogl/immich/components/asset-sync' });
    if (sit === 'gonepage') gate({ label: 'Page gone', q: 'Where did it go?', s: 'Data model isn’t a page any more. Its picture and its tables moved to two places.', rows: [{ l: 'What it stores', s: 'the picture, on the Map', on: () => self.goTo('map', { level: 'data' }) }, { l: 'Every table', s: 'every table and its columns, in Reference', on: () => self.goTo('reference', { sub: 'tables' }) }], foot: 'The link you followed: archdoc.dev/cruzambrociogl/immich/data-model' });
    if (sit === 'gonever') {
      ban(info, 'No longer on main: these docs are from commit 4a2f9e1, which left main when the branch was rewritten on 15 Oct.', 'They are kept as they were, and marked.', 'The nearest version still on main is the 14 Oct push · e4d19f3.', [A('Open the 14 Oct push · e4d19f3', () => self.goTo('changed', { st: 'sync' }), true), A('Open the latest, the 18 Oct push · 9c3e7d1', clear)]);
      out.pill = { ...o.pill, ...glyph.pub, text: '4a2f9e1 · no longer on main' };
      out.sm = { ...o.sm, sentence: 'These docs are from commit 4a2f9e1, read on 15 Oct. That commit is no longer on main: the branch was rewritten the same day. They are kept, marked no longer on main.', update: false, aiIdle: false, aiConfirm: false, progress: false, uncommitted: false, note: false };
    }

    // Legal
    if (sit === 'signin') {
      const PT = (n, t, s2, act, later) => ({ n, t, s: s2, act: act || '', hasAct: !!act, bs: later ? 'dashed' : 'solid', bg: later ? 'transparent' : 'var(--pn)', c: later ? 'var(--mu)' : 'var(--ink)' });
      gate({ label: 'Sign in', q: 'Sign in', s: 'Sign in with GitHub. Reading your repositories is a separate step, and only if you choose it.', parts: [PT('Now', 'Sign in', 'archdoc asks GitHub for your name and email address, and nothing else. It sees none of your repositories.', 'Sign in with GitHub'), PT('Later, separately', 'Let archdoc read repositories', 'Through the archdoc GitHub App, which you install on GitHub and point at the repositories you choose. Public repositories need neither step.', '', true)], legal: true });
      bare('');
    }
    return { ...o, ...out };
  };
})();
