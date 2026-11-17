// Shared sample content and diagram builder for the three navigation explorations (Nav A/B/C).
(function () {
  const N = window.NAV = {};
  const D = N.data = {
    repo: 'immich-app/immich', branch: 'main', read: 'read 2 h ago, at 9c3e7d1',
    thesis: 'Immich is a self-hosted photo and video platform built around one NestJS server (immich-server) that web, mobile and CLI clients all call over an API. The server keeps state in PostgreSQL and Redis and delegates image understanding to a separate Python machine-learning service. Requests do the quick work and hand the rest to chains of background jobs, such as metadata, thumbnails, faces, OCR, smart search and duplicates. Nearly every feature area also depends on one large shared-platform area.',
    trust: 'Every box and arrow cites the line it came from. Sentences with a diamond were written by AI from those facts.',
    features: [
      ['Photo library', 'Users keep, browse and organise their photos and videos on their own server.'],
      ['Uploads and sync', 'Phones and the command line send new photos to the server and keep the library in step.'],
      ['Sharing with people', 'Users share albums, photos and links with other people, including those without an account.'],
      ['Face and people recognition', 'The app finds faces, groups them into people and lets users name and correct them.'],
      ['Search and map', 'Users find photos by what is in them, by text, by place and on a map.'],
      ['Accounts and sign-in'], ['Memories'], ['Tags and stacks'], ['Administration console'], ['External libraries'], ['Background processing'], ['Notifications'], ['Backups and integrity'], ['Video playback'], ['Automation'], ['Server administration commands'], ['App setup']
    ],
    scenarios: [
      { id: 'upload', l: 'Uploading a photo', q: 'What happens when you upload a photo?', steps: [
        'The upload controller passes the file to AssetMediaService, which writes the asset, its metadata, file records and EXIF data.',
        'It queues metadata extraction, and adds the asset to a shared link or album if the upload targets one.',
        'It updates the user’s storage usage and starts any workflows set to run on new photos.',
        'In the background, metadata extraction leads to the storage-template move, then thumbnails.',
        'Thumbnails fan out into face detection, then recognition, plus video encoding, OCR and smart search, which queues duplicate detection.',
        'The album notification queues an email to the people involved.'] },
      { id: 'oauth', l: 'Signing in with OAuth', q: 'What happens when someone signs in with OAuth?', n: 4 },
      { id: 'deluser', l: 'An admin deletes a user', q: 'What happens when an admin deletes a user?', n: 2 }
    ],
    review: [
      ['observation', 'The processing pipeline is a deep chain of queued jobs, up to about eight levels from library sync to person thumbnails. It is flexible, but the end-to-end behaviour, retries and failure handling are hard to follow from any one place.'],
      ['question', 'Upload is a wide synchronous flow. One request writes many tables, handles shared links and albums, sends notifications, updates usage and triggers workflows. Failures partway through could leave partial state, and the facts do not show how this is handled.'],
      ['observation', 'Thumbnail generation is queued after the storage-template move, which itself follows metadata extraction. That ties thumbnails, and everything after them, to the storage-template step.']
    ],
    flows: [
      ['Route', 'POST /assets', 'Upload a photo', '8 steps'], ['Route', 'GET /assets/:id/thumbnail', 'Get a thumbnail', '4 steps'], ['Route', 'POST /search/smart', 'Search by what is in a photo', '5 steps'],
      ['Route', 'POST /albums', 'Create an album', '4 steps'], ['Route', 'PUT /people/:id', 'Name a person', '3 steps'], ['Route', 'POST /shared-links', 'Share a link', '5 steps'],
      ['Job', 'metadata-extraction', 'Read EXIF and dates', '6 steps'], ['Job', 'thumbnail-generation', 'Make previews', '5 steps'], ['Job', 'face-detection', 'Find faces', '4 steps'], ['Job', 'smart-search', 'Index for search', '3 steps'],
      ['Command', 'immich-admin reset-admin-password', 'On the server', '3 steps'], ['Command', 'immich upload', 'From a terminal', '6 steps']
    ],
    flowsN: 388,
    changes: { s: '2 pushes changed the architecture since you last looked, both in immich-server.', items: [
      ['16 Oct', 'Changed', 'redis now runs Valkey 9 instead of 8.', 'docker/docker-compose.yml:38'],
      ['14 Oct', 'New capability', 'A sync route, POST /sync/stream, lets phones fetch only what changed.', 'server/src/controllers/sync.controller.ts:41']] },
    plan: { s: 'The plan “Add OCR text to smart search” asked for three things. Two look built; one wasn’t found.', items: [
      ['Looks built', 'An OCR job runs after thumbnails.', 'server/src/services/ocr.service.ts:22'],
      ['Looks built', 'Smart search reads the OCR text.', 'server/src/repositories/search.repository.ts:118'],
      ['Not found', 'A setting to turn OCR off.', 'no setting reads an OCR flag']] },
    ref: [['Parts', '7'], ['Components', '122'], ['Routes', '300'], ['Jobs', '64'], ['Tables', '68'], ['Commands', '18']]
  };

  // ---------- diagrams ----------
  const nd = (id, type, x, y, w, h, name, tag, desc, o = {}) => ({ id, type, x, y, w, h, name, tag, desc: desc || '', ...o });
  const V = {
    context: { title: 'System context diagram for Immich', plain: 'The outside world', w: 940, h: 470,
      shows: 'What it shows: Immich as one system, the people who use it, and the three outside systems it reaches.',
      notice: 'Everything outside is optional: sign-in, email and push all switch off, and Immich still runs on its own.',
      nodes: [nd('owner', 'person', 20, 185, 150, 96, 'Photo owner', '[Person]', 'Keeps their photos and videos on their own server.'),
        nd('immich', 'system', 350, 170, 230, 126, 'Immich', '[Software system]', 'Self-hosted photo and video management.', { open: 'containers' }),
        nd('oauth', 'outside', 760, 20, 170, 90, 'OAuth provider', '[Outside system]', 'Signs users in.'),
        nd('email', 'outside', 760, 190, 170, 90, 'Email server', '[Outside system]', 'Delivers album and sign-up email.'),
        nd('fcm', 'outside', 760, 360, 170, 90, 'Firebase Cloud Messaging', '[Outside system]', 'Sends push notifications to phones.')],
      edges: [['owner', 'immich', 'Keeps photos in [HTTPS]'], ['immich', 'oauth', 'Signs users in with [OIDC]'], ['immich', 'email', 'Sends email through [SMTP]'], ['immich', 'fcm', 'Sends pushes via [HTTPS]']] },
    containers: { title: 'Container diagram for Immich', plain: 'Apps and services', w: 940, h: 480,
      shows: 'What it shows: the seven parts Immich is built from, and what each one calls.',
      notice: 'Every client goes through immich-server; nothing else talks to the database.',
      nodes: [nd('owner', 'person', 10, 195, 130, 90, 'Photo owner', '[Person]', ''),
        nd('web', 'container', 220, 40, 170, 86, 'immich-web', '[Container: SvelteKit]', 'The browser app.'),
        nd('mobile', 'container', 220, 197, 170, 86, 'immich-mobile', '[Container: Flutter]', 'The phone app; backs up the camera roll.'),
        nd('cli', 'container', 220, 354, 170, 86, 'immich-cli', '[Container: Node.js]', 'Uploads files and folders from a terminal.'),
        nd('server', 'container', 470, 180, 200, 120, 'immich-server', '[Container: NestJS]', 'The API every client calls, and the workers that run its background jobs.', { open: 'inside' }),
        nd('db', 'store', 760, 30, 170, 90, 'database', '[Container: PostgreSQL]', 'Keeps every asset, album, person and setting.'),
        nd('redis', 'store', 760, 195, 170, 90, 'redis', '[Container: Redis]', 'Holds the job queues.'),
        nd('ml', 'container', 760, 360, 170, 90, 'machine-learning', '[Container: Python]', 'Finds faces and makes search vectors.')],
      edges: [['owner', 'web', 'Uses [HTTPS]'], ['owner', 'mobile', 'Uses'], ['owner', 'cli', 'Runs'], ['web', 'server', 'Calls [HTTPS/JSON]'], ['mobile', 'server', 'Calls [HTTPS/JSON]'], ['cli', 'server', 'Calls [HTTPS/JSON]'],
        ['server', 'db', 'Reads from and writes to [SQL]'], ['server', 'redis', 'Queues jobs on [Redis]'], ['server', 'ml', 'Sends previews to [HTTP]']] },
    inside: { title: 'Component diagram for immich-server', plain: 'Inside immich-server', w: 940, h: 420,
      shows: 'What it shows: immich-server’s 122 components in 11 areas. Shared platform, which every other area uses, is drawn once as a band, its arrows counted on it.',
      notice: 'The arrows between areas are few because most calls go to Shared platform. That band is where a change would reach furthest.',
      nodes: [['Accounts and access', 12], ['Photo library', 18], ['Albums and sharing', 11], ['Search and recognition', 9], ['Organising', 10], ['Notifications and email', 8], ['Settings and admin', 6], ['Background jobs', 10], ['Command line', 4], ['Automation', 3]]
        .map(([n, c], i) => nd('a' + i, 'area', 10 + (i % 5) * 186, 10 + Math.floor(i / 5) * 120, 170, 96, n, '[Area: ' + c + ' components]', ''))
        .concat([nd('shared', 'band', 10, 270, 914, 90, 'Shared platform · Used everywhere', '[Area: 31 components]', 'Database access, the job queue, configuration, storage and events. 214 calls from 10 areas.')]),
      edges: [['a1', 'a7', 'Queues jobs for'], ['a3', 'a7', 'Runs on']] },
    data: { title: 'Conceptual data model for Immich', plain: 'What it stores', w: 940, h: 440, c4: false,
      shows: 'What it shows: 9 concepts over 45 of the 68 tables. The other 23 are settings, audit logs and sessions. Each concept opens onto its tables.',
      notice: 'Asset is the centre: nearly every concept hangs off it, and Face links the photo library to people.',
      nodes: [nd('asset', 'concept', 380, 170, 180, 90, 'Asset', '[Concept · 9 tables]', 'A photo or video, and its files.'),
        nd('user', 'concept', 40, 30, 150, 70, 'User', '[Concept · 5 tables]'), nd('album', 'concept', 395, 20, 150, 70, 'Album', '[Concept · 4 tables]'), nd('library', 'concept', 760, 30, 150, 70, 'Library', '[Concept · 2 tables]'),
        nd('face', 'concept', 760, 185, 150, 70, 'Face', '[Concept · 3 tables]'), nd('person', 'concept', 760, 340, 150, 70, 'Person', '[Concept · 2 tables]'),
        nd('tag', 'concept', 40, 185, 150, 70, 'Tag', '[Concept · 3 tables]'), nd('link', 'concept', 40, 340, 150, 70, 'Shared link', '[Concept · 2 tables]'), nd('memory', 'concept', 395, 350, 150, 70, 'Memory', '[Concept · 2 tables]')],
      edges: [['user', 'asset', 'owns many'], ['album', 'asset', 'holds many'], ['library', 'asset', 'scans in'], ['asset', 'face', 'has many'], ['face', 'person', 'belongs to'], ['tag', 'asset', 'labels many'], ['link', 'asset', 'shares'], ['memory', 'asset', 'gathers']], plain2: true },
    dataflow: { title: 'Data flow: uploading a photo', plain: 'How data moves', w: 940, h: 480, c4: false,
      shows: 'What it shows: what moves between the parts when a photo is uploaded. The numbers are the steps of the upload’s flow.',
      notice: 'The file itself never reaches redis or machine-learning: redis only carries a job’s id, and machine-learning gets a preview.',
      nodes: null, from: 'containers', only: ['mobile', 'server', 'db', 'redis', 'ml'],
      edges: [['mobile', 'server', 'the file', '1'], ['server', 'db', 'asset rows, EXIF', '2'], ['server', 'redis', 'a job id', '3'], ['server', 'ml', 'a preview', '6']] },
    deployment: { title: 'Deployment diagram for Immich · docker-compose', plain: 'Where it runs', w: 940, h: 470,
      shows: 'What it shows: the four containers of docker/docker-compose.yml on one Docker host, and the phones and browsers that reach it.',
      notice: 'One port, 2283, is all a phone or browser needs; the web app is served from the same container as the API.',
      nodes: [nd('host', 'node', 250, 10, 680, 450, 'Docker host', '[Node: Docker Compose]', ''),
        nd('client', 'person', 10, 190, 160, 90, 'Phone or browser', '[Device]', ''),
        nd('server', 'container', 290, 180, 200, 110, 'immich-server', '[Container: ghcr.io/immich-app/immich-server]', ''),
        nd('db', 'store', 720, 50, 180, 90, 'database', '[Container: postgres + vectors]', ''),
        nd('redis', 'store', 720, 190, 180, 90, 'redis', '[Container: valkey 9]', ''),
        nd('ml', 'container', 720, 330, 180, 90, 'machine-learning', '[Container: immich-machine-learning]', '')],
      edges: [['client', 'server', '[HTTPS :2283]'], ['server', 'db', '[SQL :5432]'], ['server', 'redis', '[:6379]'], ['server', 'ml', '[HTTP :3003]']] }
  };
  N.structure = [['context', 'The outside world'], ['containers', 'Apps and services'], ['inside', 'Inside immich-server']];
  N.lenses = [['data', 'What it stores', 'Concepts and tables'], ['dataflow', 'How data moves', 'What moves on an upload'], ['deployment', 'Where it runs', 'Hosts and ports']];
  N.isStructure = v => ['context', 'containers', 'inside'].includes(v);

  const SCEN = [['mobile', 'server', 'Uploads the file', '1'], ['server', 'db', 'Writes the asset', '1–3'], ['server', 'redis', 'Queues metadata, then thumbnails', '2, 4'], ['server', 'ml', 'Asks for faces and vectors', '5']];

  const sty = (t, CL) => {
    if (CL) {
      const W = '#FFFFFF';
      const m = { person: ['#08427B', W, '22px'], system: ['#1168BD', W, '2px'], container: ['#438DD5', W, '2px'], store: ['#438DD5', W, '2px 2px 14px 14px'], outside: ['#999999', W, '2px'], area: ['#85BBF0', '#0B2A4A', '2px'], band: ['#85BBF0', '#0B2A4A', '2px'] }[t];
      if (m) return { bg: m[0], fg: m[1], mu: m[1] === W ? 'rgba(255,255,255,.85)' : '#0B2A4A', bd: '1.5px solid ' + m[0], r: m[2] };
      if (t === 'node') return { bg: 'transparent', fg: '#333', mu: '#555', bd: '1.5px dashed #888', r: '2px' };
    }
    return {
      person: { bg: 'var(--inv)', fg: 'var(--invf)', mu: 'var(--invf)', bd: '1.5px solid var(--inv)', r: '22px' },
      system: { bg: 'var(--sf)', fg: 'var(--ink)', mu: 'var(--mu)', bd: '2.5px solid var(--ink)', r: '2px' },
      container: { bg: 'var(--sf)', fg: 'var(--ink)', mu: 'var(--mu)', bd: '1.5px solid var(--ink)', r: '2px' },
      store: { bg: 'var(--sf)', fg: 'var(--ink)', mu: 'var(--mu)', bd: '1.5px solid var(--ink)', r: '2px 2px 14px 14px' },
      outside: { bg: 'var(--pn)', fg: 'var(--ink)', mu: 'var(--mu)', bd: '1.5px dashed var(--mu)', r: '2px' },
      area: { bg: 'var(--sf)', fg: 'var(--ink)', mu: 'var(--mu)', bd: '1px solid var(--ln)', r: '2px' },
      band: { bg: 'var(--clu)', fg: 'var(--ink)', mu: 'var(--mu)', bd: '1px solid var(--ln)', r: '2px' },
      concept: { bg: 'var(--tblf)', fg: 'var(--tbli)', mu: 'var(--tbli)', bd: '1.5px solid var(--tbli)', r: '2px' },
      node: { bg: 'transparent', fg: 'var(--mu)', mu: 'var(--mu)', bd: '1.5px dashed var(--ln)', r: '2px' }
    }[t];
  };
  const KEYL = { person: 'Person', system: 'Software system', container: 'Container', store: 'Data store', outside: 'Outside system', area: 'Area', band: 'Used everywhere', concept: 'Concept', node: 'Deployment node' };

  const ends = (a, b) => {
    const ac = [a.x + a.w / 2, a.y + a.h / 2], bc = [b.x + b.w / 2, b.y + b.h / 2];
    if (b.x >= a.x + a.w) return [a.x + a.w, ac[1], b.x - 4, bc[1]];
    if (b.x + b.w <= a.x) return [a.x, ac[1], b.x + b.w + 4, bc[1]];
    if (b.y >= a.y + a.h) return [ac[0], a.y + a.h, bc[0], b.y - 4];
    return [ac[0], a.y, bc[0], b.y + b.h + 4];
  };

  N.diagram = (view, o = {}) => {
    let v = V[view] || V.containers;
    const scen = o.scen && view === 'containers';
    const CL = o.look === 'classic' && v.c4 !== false;
    let nodes = v.nodes || V[v.from].nodes.filter(n => v.only.includes(n.id));
    const byId = {}; nodes.forEach(n => byId[n.id] = n);
    const raw = scen ? SCEN : v.edges;
    const edges = raw.map(([f, t, label, num]) => {
      const a = byId[f], b = byId[t]; if (!a || !b) return null;
      const [x1, y1, x2, y2] = ends(a, b);
      const lx = x1 + (x2 - x1) * .5, ly = y1 + (y2 - y1) * .5;
      const nx = x1 + (x2 - x1) * .22, ny = y1 + (y2 - y1) * .22;
      return { d: `M${x1} ${y1} L${x2} ${y2}`, label, lx: lx + 'px', ly: ly + 'px', hasNum: !!num, num: num || '', nx: nx + 'px', ny: ny + 'px', mk: v.plain2 ? '' : 'url(#ah)', col: CL ? '#707070' : 'var(--mu)', dash: '' };
    }).filter(Boolean);
    const types = [];
    const out = nodes.map(n => {
      if (!types.includes(n.type)) types.push(n.type);
      const s = sty(n.type, CL), sel = o.sel === n.id;
      return { ...n, ...s, left: n.x + 'px', top: n.y + 'px', wpx: n.w + 'px', hpx: n.h + 'px', hasDesc: !!n.desc && n.h >= 86, outl: sel ? '2px solid var(--ac)' : '0 solid transparent', z: n.type === 'node' ? 0 : 1, align: n.type === 'node' ? 'flex-start' : 'center', pick: o.pick ? () => o.pick(n.id) : null };
    });
    const key = types.map(t => ({ l: KEYL[t], ...sty(t, CL) }));
    const title = scen ? 'Dynamic diagram: Uploading a photo' : v.title;
    return { title, plain: scen ? 'A scenario on Apps and services' : v.plain, shows: scen ? 'What it shows: the upload’s six steps as numbered arrows on Apps and services.' : v.shows, notice: scen ? 'Steps 4 and 5 happen after the request has answered; the phone sees them only as thumbnails and faces appearing later.' : v.notice,
      nodes: out, edges, key, W: v.w + 'px', H: v.h + 'px', cv: CL ? '#FFFFFF' : 'var(--cv)', isC4: v.c4 !== false, scen: !!scen, classic: CL };
  };

  N.box = id => {
    for (const k of ['containers', 'context', 'deployment', 'data']) { const n = (V[k].nodes || []).find(x => x.id === id); if (n) return n; }
    const n = V.inside.nodes.find(x => x.id === id); return n || null;
  };
  N.boxRel = id => ({
    server: { f: ['Photo library', 'Uploads and sync', 'Face and people recognition', 'Search and map'], s: ['Uploading a photo', 'Signing in with OAuth', 'An admin deletes a user'], r: 2 },
    db: { f: ['Photo library', 'Sharing with people'], s: ['Uploading a photo', 'An admin deletes a user'], r: 1 },
    redis: { f: ['Background processing'], s: ['Uploading a photo'], r: 1 },
    ml: { f: ['Face and people recognition', 'Search and map'], s: ['Uploading a photo'], r: 0 },
    mobile: { f: ['Uploads and sync'], s: ['Uploading a photo'], r: 0 }
  }[id] || { f: ['Photo library'], s: [], r: 0 });

  // ---------- search / ask palette ----------
  N.index = () => {
    const I = [];
    N.structure.forEach(([v, l]) => I.push(['Diagrams', l, 'Zoom step · ' + V[v].title, { page: 'diagram', view: v, scen: false }]));
    N.lenses.forEach(([v, l, s]) => I.push(['Diagrams', l, 'Its own diagram · ' + s, { page: 'diagram', view: v, scen: false }]));
    I.push(['Diagrams', 'Show “Uploading a photo” on the map', 'A scenario as numbered arrows', { page: 'diagram', view: 'containers', scen: true }]);
    I.push(['Diagrams', 'Switch to Classic C4', 'Same diagrams in C4’s blue and grey', { look: 'classic', page: 'diagram' }]);
    D.scenarios.forEach(s => I.push(['Scenarios', s.l, s.q, { page: 'scenarios', scenario: s.id }]));
    D.features.forEach(f => I.push(['Features', f[0], f[1] || '', { page: 'features', feature: f[0] }]));
    I.push(['Flows', 'Every flow', D.flowsN + ' flows: routes, jobs and commands, step by step', { page: 'flows' }]);
    D.flows.forEach(f => I.push(['Flows', f[1], f[0] + ' · ' + f[2], { page: 'flows' }]));
    ['assets', 'albums', 'asset_faces', 'person', 'users', 'tags', 'shared_links', 'libraries'].forEach(t => I.push(['Tables', t, 'Table · Reference', { page: 'reference' }]));
    return I;
  };
  N.search = (q, act) => {
    q = (q || '').trim().toLowerCase();
    const all = N.index();
    let hits = q ? all.filter(i => (i[1] + ' ' + i[2]).toLowerCase().includes(q)) : all.filter(i => i[0] === 'Diagrams' || i[0] === 'Scenarios' || (i[0] === 'Flows' && i[1] === 'Every flow'));
    const groups = [];
    hits.slice(0, 14).forEach(i => { let g = groups.find(x => x.g === i[0]); if (!g) groups.push(g = { g: i[0], items: [] }); g.items.push({ l: i[1], s: i[2], pick: () => act(i[3]) }); });
    return { groups, ask: !!q, askT: 'Ask: “' + (q || '') + '”', none: !!q && !hits.length };
  };

  // ---------- shared view values ----------
  N.vals = (self, extra = {}) => {
    const s = self.state, set = o => self.setState(o);
    const act = o => set({ pal: false, q: '', sel: null, ex: false, ...o });
    const view = s.view || 'containers', look = s.look || 'archdoc';
    const dia = N.diagram(view, { look, scen: s.scen, sel: s.sel, pick: id => set({ sel: s.sel === id ? null : id }) });
    const box = s.sel ? N.box(s.sel) : null, rel = s.sel ? N.boxRel(s.sel) : null;
    const pill = (on) => ({ bg: on ? 'var(--inv)' : 'transparent', fg: on ? 'var(--invf)' : 'var(--ink)', bd: on ? 'var(--inv)' : 'var(--ln)' });
    const zoom = N.structure.map(([v, l], i) => ({ l, n: String(i + 1), ...pill(view === v), on: view === v, pick: () => set({ view: v, scen: false, sel: null }), last: i === 2 }));
    const lenses = N.lenses.map(([v, l, d]) => ({ l, d, ...pill(view === v), on: view === v, pick: () => set({ view: v, scen: false, sel: null }) }));
    const isStr = N.isStructure(view);
    const looks = [['archdoc', 'archdoc'], ['classic', 'Classic C4']].map(([v, l]) => ({ l, ...pill(look === v), pick: () => set({ look: v }) }));
    const sr = N.search(s.q, act);
    const scenario = D.scenarios.find(x => x.id === (s.scenario || 'upload'));
    return {
      D, dia, zoom, lenses, isStr, looks, showLook: dia.isC4,
      kind: isStr ? 'Structure' : 'Lens',
      scenOn: !!s.scen, scenAvail: view === 'containers',
      toggleScen: () => set({ scen: !s.scen, sel: null }),
      hasBox: !!box, box: box ? { name: box.name, tag: box.tag, desc: box.desc || 'no description', open: !!box.open, openL: box.open === 'inside' ? 'Open its 11 areas' : 'Open its parts', doOpen: () => set({ view: box.open, sel: null }) } : {},
      rel: rel ? { f: rel.f.map(l => ({ l, pick: () => act({ page: 'features', feature: l }) })), s: rel.s.map(l => ({ l, pick: () => act({ page: 'scenarios', scenario: D.scenarios.find(x => x.l === l).id }) })), hasS: rel.s.length > 0, r: rel.r ? rel.r + ' review point' + (rel.r > 1 ? 's' : '') + ' about it' : '', hasR: rel.r > 0 } : {},
      closeBox: () => set({ sel: null }),
      pal: !!s.pal, q: s.q || '', sr, openPal: () => set({ pal: true }), closePal: () => set({ pal: false, q: '' }), onQ: e => set({ q: e.target.value }), stop: e => e.stopPropagation(),
      ex: !!s.ex, toggleEx: () => set({ ex: !s.ex }), exItems: [['SVG', '.svg'], ['PNG', '.png'], ['Mermaid', '.mmd'], ['Structurizr DSL', '.dsl'], ['C4-PlantUML', '.puml']].map(([l, e], i) => ({ l, e, fg: i > 2 && !dia.isC4 ? 'var(--fa)' : 'var(--ink)' })),
      features5: D.features.slice(0, 5).map(f => ({ l: f[0], s: f[1], pick: () => act({ page: 'features', feature: f[0] }) })),
      featuresAll: D.features.map(f => ({ l: f[0], s: f[1] || '', hasS: !!f[1], on: s.feature === f[0], bg: s.feature === f[0] ? 'var(--sel)' : 'transparent', pick: () => set({ feature: f[0] }) })),
      scenarios: D.scenarios.map(x => ({ l: x.l, q: x.q, n: (x.steps ? x.steps.length : x.n) + ' steps', ...pill(x.id === scenario.id), pick: () => act({ page: 'scenarios', scenario: x.id }) })),
      scenario: { l: scenario.l, q: scenario.q, has: !!scenario.steps, steps: (scenario.steps || []).map((t, i) => ({ n: String(i + 1), t })), onMap: () => act({ page: 'diagram', view: 'containers', scen: true }) },
      review3: D.review.map(([k, t]) => ({ k: k === 'question' ? 'Question' : 'Observation', t })),
      flows: D.flows.map(f => ({ k: f[0], c: f[1], l: f[2], n: f[3] })),
      changes: D.changes.items.map(c => ({ d: c[0], k: c[1], t: c[2], cite: c[3] })),
      plan: D.plan.items.map(c => ({ k: c[0], t: c[1], cite: c[2], fg: c[0] === 'Not found' ? 'var(--oc)' : 'var(--ok)' })),
      ref: D.ref.map(r => ({ l: r[0], n: r[1] })),
      goDia: v => () => act({ page: 'diagram', view: v, scen: false }),
      go: p => () => act({ page: p }),
      act,
      ...extra
    };
  };
})();
