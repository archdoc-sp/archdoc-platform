// archdoc app — round 7, "the views that explain" (platform-surface.md revision 7, §16).
// Loaded after app-data.js. ARCHDOC.views(out, c, self) takes the app's finished render values and
// patches in: the new pages (r7), the Map at C4's standard (c4), the rail's features, scenarios and
// review points for a selected box (rr), and the review bar's round-7 row (rv7).
(function () {
  const A = window.ARCHDOC = window.ARCHDOC || {};

  A.views = function (out, c, self) {
    const { screen, sub, level, part, st, sel, rail, loading, cmp, dark, isL, isH, isC, isP, phone, set, noop, B, T, G, X, U, menu } = c;
    const aiRaw = c.ai || 'on', look = c.look || 'archdoc', repo = c.repo || 'immich', face = c.face || 'screens', ev = !!c.ev;
    const script = repo === 'script';
    const eff = isC ? 'off' : aiRaw;                       // the website signed out never runs the AI step
    const ON = eff === 'on' || eff === 'partial', FAILED = eff === 'failed', PART = eff === 'partial' && !script;
    const mono = "'JetBrains Mono',monospace", serif = "'Spectral',serif";
    const go = (s, o = {}) => () => self.goTo(s, o);
    const goDoes = s => go('does', { sub: s });
    const goMapL = (l, o = {}) => go('map', { level: l, view: 'all', ...o });
    const pick = id => () => self.S({ sel: id, rail: 'inspector', menu: '' });

    // ---------- diagram primitives (one renderer for pages and the Map) ----------
    let CL = false;
    const LC = () => CL ? '#707070' : (dark ? '#98A2A0' : '#46514F');
    const HATCH_A = 'repeating-linear-gradient(135deg,var(--nrh) 0 3px,transparent 3px 7px)';
    const HATCH_C = 'repeating-linear-gradient(135deg,rgba(255,255,255,.5) 0 3px,transparent 3px 7px)';
    const sty = k => {
      if (CL) {
        const W = '#FFFFFF', D = '#0B2A4A';
        const m = { person: ['#08427B', W], system: ['#1168BD', W], container: ['#438DD5', W], store: ['#438DD5', W], vol: ['#438DD5', W], component: ['#85BBF0', D], area: ['#85BBF0', D], everywhere: ['#C9DEF5', D], outside: ['#999999', W], device: ['transparent', 'var(--ink)'] }[k] || ['#438DD5', W];
        return { bg: m[0], bd: k === 'everywhere' ? '1.5px dashed #5A8FC7' : k === 'device' ? '1.5px solid #888' : '1px solid rgba(0,0,0,.2)', fg: m[1], sub: m[1], dc: m[1], r: k === 'person' ? '14px' : k === 'store' || k === 'vol' ? '16px / 9px' : '4px', hatch: HATCH_C };
      }
      const P = { person: G, system: B, container: B, store: T, vol: T, component: B, area: B, outside: X, entity: T, device: ['#98A2A0', 'var(--pn)', 'var(--mu)'], everywhere: ['var(--fa)', 'var(--pn)', 'var(--mu)'], state: ['var(--ink)', 'var(--sf)', 'var(--mu)'] }[k] || B;
      return { bg: k === 'area' || k === 'component' ? 'var(--sf)' : P[1], bd: (k === 'system' ? '2.5px' : '1.5px') + (k === 'everywhere' || k === 'device' ? ' dashed ' : ' solid ') + P[0], fg: 'var(--ink)', sub: P[2], dc: 'var(--ink)', r: k === 'person' ? '14px' : k === 'state' ? '18px' : k === 'store' || k === 'vol' ? '16px / 9px' : '4px', hatch: HATCH_A };
    };
    const nd = (id, k, x, y, w, h, n, t, d, o = {}) => {
      const s = sty(k), none = d === null;
      return { id, x, y, w, h, n, t, d: none ? 'no description' : (d || ''), hasD: none || !!d, ...s, dc: none ? (CL ? s.dc : 'var(--mu)') : s.dc, dst: none ? 'italic' : 'normal', pad: (k === 'store' || k === 'vol') ? '15px 11px 8px' : (o.pad || '9px 11px'), fz: o.fz || 13, ai: !!o.ai, unres: !!o.uq, uq: o.uq || '', nr: !!o.nr, cyl: k === 'store' || k === 'vol', head: k === 'person', op: o.op ?? 1, sel: sel === id && rail ? '2px solid var(--ac)' : 'none', on: o.on || pick(id), dbl: o.dbl || noop, hasLink: !!o.link, link: o.link || '', lon: o.lon || noop, lc: CL ? '#FFFFFF' : 'var(--ac)', dot: !!o.dot };
    };
    const ed = (d, o = {}) => ({ d, c: o.c || LC(), w: o.w || 1.3, da: o.async ? '5 4' : (o.da || 'none'), me: o.me !== undefined ? o.me : (o.async ? 'url(#r7o)' : 'url(#r7a)'), ms: o.ms || 'none', op: o.op ?? 1 });
    const lb = (x, y, w, t, tc, o = {}) => ({ x, y, w, t, tc: tc || '', hasTc: !!tc, tcc: o.cite ? 'var(--ac)' : 'var(--mu)', al: o.al || 'left', c: o.ai ? 'var(--ip)' : 'var(--ink)', ai: !!o.ai, hasN: !!o.n, n: o.n || '', op: o.op ?? 1, mono: !!o.mono, ff: o.mono ? mono : "'Public Sans',sans-serif" });
    const bn = (x, y, w, h, l, t, o = {}) => ({ x, y, w, h, l, t: t || '', bg: o.bg || (CL ? 'transparent' : 'var(--bnd)'), bd: o.bd || (CL ? '1.5px dashed #888' : '1.2px dashed #98A2A0'), ai: !!o.ai, lt: o.bottom ? 'auto' : '7px', lbm: o.bottom ? '6px' : 'auto' });
    const kBox = (k, l) => { const s = sty(k); return { box: true, line: false, chip: false, bg: s.bg, bd: s.bd, r: s.r, l }; };
    const kLine = (l, async) => ({ box: false, line: true, chip: false, l, c: LC(), da: async ? '4 3' : 'none', p: 'M1 6 H22', h: async ? 'M22 2 L29 6 L22 10' : 'M22 2 L29 6 L22 10 Z', hf: async ? 'none' : LC() });
    const kCF = l => ({ box: false, line: true, chip: false, l, c: LC(), da: 'none', p: 'M1 6 H29', h: 'M29 1 L19 6 L29 11 M19 6 H29', hf: 'none' });
    const kOne = l => ({ box: false, line: true, chip: false, l, c: LC(), da: 'none', p: 'M1 6 H29', h: 'M23 1 V11 M26 1 V11', hf: 'none' });
    const kChip = (ct, l, bg, bd, col, dia) => ({ box: false, line: false, chip: true, ct, l, bg, bd, c: col, dia: !!dia });
    const kAI = l => kChip('Written by AI', l || 'described by AI from the facts', 'var(--sf)', '1px solid var(--ipl)', 'var(--ip)', true);
    const kUn = q => kChip(q || '?', 'Couldn’t be resolved', 'var(--hat)', '1.5px dotted var(--och)', 'var(--oc)');
    const kNR = () => kChip('Not read', 'Not read', HATCH_A, '1px solid var(--fa)', 'var(--mu)');
    const dg = (title, plain, w, h, parts) => ({ title, plain, w, h, nodes: [], edges: [], labels: [], bands: [], key: [], mc: LC(), classic: CL, ...parts });

    // ---------- Immich: the containers, used by four diagrams ----------
    const aiD = (d, o = {}) => ON ? { d, ai: true, ...o } : { d: null, ...o };
    const mob = PART ? { d: 'Not read this time: the read stopped at its time limit before the Dart files.', nr: true, ai: false } : null;
    const contNodes = (opt = {}) => {
      const dim = opt.dim || {};
      const z = (id, o) => ({ ...o, op: dim[id] ? .35 : 1 });
      const c1 = aiD('The web app: the timeline, albums, search, sharing and the admin console.');
      const c2 = mob || aiD('The phone app. It shows the same library and backs the phone up in the background.');
      const c3 = aiD('Uploads files and folders from a terminal.');
      const c4 = aiD('The API every client calls, and the workers that run its background jobs.', { uq: '? 11' });
      const c5 = aiD('Keeps every asset, album, person and setting, with vectors for search.');
      const c6 = aiD('Holds the queues of background jobs until a worker takes them.');
      const c7 = aiD('Finds faces and reads what is in a photo, for recognition and smart search.');
      const ext = { ai: ON };
      return [
        nd('owner', 'person', 230, 40, 190, 92, 'Photo owner', '[Person]', ON ? 'Keeps, browses and shares their photos and videos.' : null, z('owner', { ai: ON })),
        nd('immich-web', 'container', 230, 210, 190, 112, 'immich-web', '[Container: SvelteKit]', c1.d, z('immich-web', c1)),
        nd('immich-mobile', 'container', 230, 395, 190, 112, 'immich-mobile', '[Container: Flutter]', c2.d, z('immich-mobile', c2)),
        nd('immich-cli', 'container', 230, 580, 190, 112, 'immich-cli', '[Container: Node.js]', c3.d, z('immich-cli', c3)),
        nd('immich-server', 'container', 470, 385, 190, 130, 'immich-server', '[Container: NestJS]', c4.d, z('immich-server', { ...c4, dbl: go('map', { level: 'inside', part: 'immich-server', view: 'all' }) })),
        nd('database', 'store', 800, 210, 190, 112, 'database', '[Container: PostgreSQL]', c5.d, z('database', c5)),
        nd('redis', 'store', 800, 395, 190, 112, 'redis', '[Container: Valkey]', c6.d, z('redis', c6)),
        nd('machine-learning', 'container', 800, 580, 190, 112, 'machine-learning', '[Container: Python, FastAPI]', c7.d, z('machine-learning', c7)),
        nd('oauth', 'outside', 700, 30, 170, 100, 'OAuth provider', '[Software system]', ON ? 'Signs people in, when an admin sets it up.' : null, z('oauth', ext)),
        nd('smtp', 'outside', 890, 30, 170, 100, 'Email server', '[Software system]', ON ? 'Sends the emails immich writes.' : null, z('smtp', ext)),
        nd('fcm', 'outside', 1080, 30, 170, 100, 'Firebase Cloud Messaging', '[Software system]', ON ? 'Delivers push notifications to phones.' : null, z('fcm', ext)),
      ];
    };
    const contBand = () => bn(180, 170, 830, 560, 'Immich', '[Software system]', { bottom: true });

    const containersDia = () => {
      const k = dg('Container diagram for Immich', 'Apps and services', 1270, 750, {});
      k.nodes = contNodes(); k.bands = [contBand()];
      k.edges = [ed('M320 132 V208'), ed('M250 132 V150 H205 V450 H228'), ed('M205 450 V635 H228'), ed('M420 265 H440 V420 H468'), ed('M420 450 H468'), ed('M420 635 H440 V490 H468'), ed('M660 400 H700 V265 H798'), ed('M660 450 H798'), ed('M600 515 V635 H798'), ed('M640 385 V160 H785 V132'), ed('M640 385 V160 H975 V132'), ed('M640 385 V160 H1165 V132')];
      k.labels = [lb(328, 150, 150, 'Browses and uploads in', '[Browser]'), lb(20, 418, 178, 'Backs up and browses on', '[Phone]', { al: 'right' }), lb(20, 605, 178, 'Uploads folders with', '[Terminal]', { al: 'right' }), lb(452, 296, 140, 'Calls the API', '[HTTPS, JSON]'), lb(424, 456, 44, 'Syncs and uploads', '[HTTPS]'), lb(452, 560, 140, 'Uploads through the API', '[HTTPS]'), lb(706, 300, 90, 'Reads from and writes to', '[SQL]'), lb(668, 457, 128, 'Queues jobs on', '[Redis]'), lb(612, 596, 180, 'Asks for faces and embeddings', '[HTTP]'), lb(791, 136, 90, 'Signs people in through', '[OIDC]'), lb(981, 136, 90, 'Sends email through', '[SMTP]'), lb(1171, 136, 96, 'Sends push notifications', '[HTTPS]')];
      k.key = [kBox('person', 'Person'), kBox('container', 'Container'), kBox('store', 'Container: data store'), kBox('outside', 'Outside system'), { ...kBox('device', 'Boundary of the software system'), bd: CL ? '1.5px dashed #888' : '1.2px dashed #98A2A0', bg: 'transparent' }, kLine('A call, labelled with what it does and its technology'), ...(ON ? [kAI()] : []), kUn('? 11'), ...(PART ? [kNR()] : [])];
      return k;
    };
    const dynamicDia = () => {
      const k = containersDia();
      k.title = 'Dynamic diagram for Immich: uploading a photo'; k.plain = 'A scenario on Apps and services';
      k.nodes = contNodes({ dim: { 'immich-web': 1, 'immich-cli': 1, oauth: 1, fcm: 1 } });
      const S = { c: 'var(--ink)', w: 1.6 };
      k.edges = [ed('M250 132 V150 H205 V450 H228', S), ed('M420 450 H468', S), ed('M660 400 H700 V265 H798', S), ed('M660 440 H798', S), ed('M798 470 H662', { async: true, w: 1.6, c: 'var(--ink)' }), ed('M600 515 V635 H798', { async: true, w: 1.6, c: 'var(--ink)' }), ed('M640 385 V160 H975 V132', { async: true, w: 1.6, c: 'var(--ink)' }), ed('M320 132 V208', { op: .3 }), ed('M420 635 H440 V490 H468', { op: .3 })];
      k.labels = [lb(20, 418, 178, 'Uploads a photo', '[Phone]', { al: 'right', n: '1' }), lb(424, 456, 44, 'POST /assets', '', { mono: true }), lb(706, 290, 90, 'Writes the asset; updates storage usage', '[SQL]', { n: '1, 3' }), lb(668, 413, 128, 'Queues metadata extraction', '[Redis]', { n: '2' }), lb(668, 476, 128, 'Metadata, storage move, thumbnails', '', { n: '4' }), lb(612, 596, 180, 'Faces, smart search, OCR', '[HTTP]', { n: '5' }), lb(981, 136, 90, 'Emails the people involved', '[SMTP]', { n: '6' })];
      k.key = [kBox('person', 'Person'), kBox('container', 'Container'), kBox('store', 'Container: data store'), kBox('outside', 'Outside system'), kLine('A step while you wait, numbered'), kLine('A step in the background, numbered', true), kAI(), kUn('? 11')];
      return k;
    };
    const dataflowDia = () => {
      const k = containersDia();
      k.title = 'How data moves in Immich: uploading a photo'; k.plain = 'Data flow, by the upload’s flow steps';
      k.nodes = contNodes({ dim: { 'immich-web': 1, 'immich-cli': 1, oauth: 1, smtp: 1, fcm: 1, owner: 1 } });
      const S = { c: 'var(--ink)', w: 1.6 };
      k.edges = [ed('M420 450 H468', S), ed('M660 400 H700 V265 H798', S), ed('M660 440 H798', S), ed('M798 470 H662', S), ed('M600 515 V635 H798', S), ed('M798 660 H580 V517', S)];
      k.labels = [lb(424, 456, 44, 'the photo file', '', { n: '1' }), lb(706, 290, 90, 'asset row, file paths, EXIF', '', { n: '3' }), lb(668, 413, 128, 'a job: extract metadata', '', { n: '4' }), lb(668, 476, 128, 'the job, to a worker', '', { n: '5' }), lb(612, 596, 180, 'a preview image', '', { n: '7' }), lb(612, 666, 180, 'face boxes and vectors', '', { n: '8' }), lb(474, 330, 180, '2 and 6 happen inside immich-server', '')];
      k.key = [kBox('container', 'Container'), kBox('store', 'Container: data store'), kLine('What moves, numbered by the flow’s steps'), kAI(), kUn('? 11')];
      return k;
    };
    const contextDia = () => {
      const k = dg('System context diagram for Immich', 'The outside world', 1000, 470, {});
      const ext = { ai: ON };
      k.nodes = [
        nd('owner', 'person', 40, 60, 200, 100, 'Photo owner', '[Person]', ON ? 'Keeps, browses and shares their photos and videos.' : null, ext),
        nd('admin', 'person', 40, 300, 200, 100, 'Admin', '[Person]', ON ? 'Runs the server and manages its users and jobs.' : null, ext),
        nd('immich', 'system', 380, 40, 240, 380, 'Immich', '[Software system]', '“Self-hosted photo and video management solution.”', { uq: '? 11', dbl: goMapL('containers') }),
        nd('oauth', 'outside', 760, 20, 210, 100, 'OAuth provider', '[Software system]', ON ? 'Signs people in, when an admin sets it up.' : null, ext),
        nd('smtp', 'outside', 760, 180, 210, 100, 'Email server', '[Software system]', ON ? 'Sends the emails immich writes.' : null, ext),
        nd('fcm', 'outside', 760, 340, 210, 100, 'Firebase Cloud Messaging', '[Software system]', ON ? 'Delivers push notifications to phones.' : null, ext),
      ];
      k.edges = [ed('M240 110 H378'), ed('M240 350 H378'), ed('M620 70 H758'), ed('M620 230 H758'), ed('M620 390 H758')];
      k.labels = [lb(248, 72, 126, 'Uploads, browses and shares photos', '[HTTPS]'), lb(248, 312, 126, 'Manages users and jobs', '[HTTPS]'), lb(628, 32, 126, 'Signs people in through', '[OIDC]'), lb(628, 192, 126, 'Sends email through', '[SMTP]'), lb(628, 352, 126, 'Sends push notifications', '[HTTPS]')];
      k.key = [kBox('person', 'Person'), kBox('system', 'The software system'), kBox('outside', 'Outside system'), kLine('What it does, and its technology'), ...(ON ? [kAI()] : []), kUn('? 11')];
      k.sysQuote = true;
      return k;
    };
    const AREAS = [
      ['Accounts and access', 12, 'Sign-in, sessions, API keys, OAuth, and who may see what.'],
      ['Photo library', 18, 'Uploads, assets, their files and metadata, the timeline and the trash.'],
      ['Albums and sharing', 11, 'Albums, shared links, partners and album comments.'],
      ['Organising', 9, 'Tags, stacks, memories and places on the map.'],
      ['Search and recognition', 10, 'Smart search, faces, people and duplicates.'],
      ['Background jobs', 8, 'The queues, and the chains of jobs they run.'],
      ['Notifications and email', 6, 'Emails, push notifications and the in-app list.'],
      ['Settings and admin', 10, 'Server settings, users and the admin console.'],
      ['Command line', 4, 'The commands of immich-admin.'],
      ['Automation', 3, 'Workflows that run on new photos.'],
    ];
    const insideDia = () => {
      const k = dg('Component diagram for immich-server', 'Inside immich-server, by area', 1160, 660, {});
      const pos = [[20, 40], [310, 40], [600, 40], [890, 40], [20, 220], [310, 220], [600, 220], [890, 220], [310, 400], [600, 400]];
      k.nodes = AREAS.map(([n, cnt, d], i) => nd('area-' + n, 'area', pos[i][0], pos[i][1], 250, 110, n, '[Area: ' + cnt + ' components]', d, { ai: true }));
      k.nodes.push(nd('machine-learning', 'container', 20, 400, 250, 110, 'machine-learning', '[Container: Python, FastAPI]', 'Outside this part. Finds faces and reads what is in a photo.', { ai: true }));
      k.nodes.push(nd('database', 'store', 890, 400, 250, 110, 'database', '[Container: PostgreSQL]', 'Outside this part. Keeps everything immich stores.', { ai: true }));
      k.nodes.push(nd('area-Shared platform', 'everywhere', 20, 560, 1120, 86, 'Shared platform · Used everywhere', '[Area: 31 components]', 'Database access, the job queue, configuration, storage and events. Every other area calls it: 214 calls from 10 areas, counted here rather than drawn.', { ai: true }));
      const A = { c: 'var(--ipl)' };
      k.edges = [ed('M435 150 V218', A), ed('M340 220 V190 H145 V218', A), ed('M145 330 V398'), ed('M725 150 V218', A), ed('M1015 558 V512')];
      k.labels = [lb(442, 160, 150, 'Queues jobs for each new photo', '', { ai: true }), lb(152, 168, 180, 'Runs face and search jobs', '', { ai: true }), lb(152, 346, 150, 'Asks for faces and embeddings', '[HTTP]'), lb(732, 160, 150, 'Emails album members', '', { ai: true }), lb(1022, 520, 130, 'Reads from and writes to', '[SQL]')];
      k.key = [kBox('area', 'Area: a group of components, named by AI'), kBox('everywhere', 'Used everywhere: its arrows are counted, not drawn'), kBox('container', 'Container outside this part'), kLine('A call between areas: counted from proven imports, written by AI'), kAI('the area and its description')];
      k.note = 'Each area opens onto its components.';
      return k;
    };
    const deployDia = () => {
      const k = dg('Deployment diagram for Immich', 'Where it runs · from docker/docker-compose.yml', 1100, 540, {});
      k.bands = [bn(200, 20, 880, 500, 'Your server', '[Deployment node: Docker host]'), bn(220, 56, 840, 448, 'immich', '[Docker Compose project]', { bottom: true })];
      k.nodes = [
        nd('phone', 'device', 20, 100, 160, 110, 'Phone', '[Deployment node: iOS or Android]', 'runs immich-mobile'),
        nd('browser', 'device', 20, 280, 160, 110, 'Browser', '[Deployment node]', 'runs immich-web, served by immich-server'),
        nd('immich-server', 'container', 250, 100, 240, 110, 'immich-server', '[Container instance]\nimmich-server:release', 'Serves the API and the web app on :2283, and runs the job workers.', { ai: ON }),
        nd('machine-learning', 'container', 530, 100, 240, 110, 'immich-machine-learning', '[Container instance]\nimmich-machine-learning:release', ON ? 'Answers the server’s requests for faces and embeddings.' : null, { ai: ON }),
        nd('database', 'store', 250, 280, 240, 110, 'database', '[Container instance]\npostgres:14-vectorchord0.4.3', ON ? 'PostgreSQL with vector search.' : null, { ai: ON }),
        nd('redis', 'store', 530, 280, 240, 110, 'redis', '[Container instance]\nvalkey/valkey:9', ON ? 'A Redis-compatible store, holding the job queues.' : null, { ai: ON }),
        nd('vol-model', 'vol', 820, 112, 200, 76, 'model-cache', '[Named volume]', ''),
        nd('vol-upload', 'vol', 820, 280, 200, 76, '${UPLOAD_LOCATION}', '[Bind mount → /data]', '', { uq: '? set in .env' }),
        nd('vol-db', 'vol', 820, 380, 200, 76, '${DB_DATA_LOCATION}', '[Bind mount]', '', { uq: '? set in .env' }),
      ];
      if (!ON) Object.assign(k.nodes[2], { d: 'no description', dc: CL ? '#FFFFFF' : 'var(--mu)', dst: 'italic', ai: false });
      k.edges = [ed('M180 155 H248'), ed('M180 335 H215 V185 H248'), ed('M490 155 H528'), ed('M770 155 H818'), ed('M370 210 V278'), ed('M450 210 V240 H600 V278'), ed('M490 200 H505 V226 H800 V318 H818'), ed('M370 390 V472 H920 V458')];
      k.labels = [lb(24, 214, 156, 'Calls the API on :2283', '[HTTPS]'), lb(24, 394, 156, 'Loads the web app on :2283', '[HTTPS]'), lb(494, 118, 34, '', '[HTTP :3003]', {}), lb(776, 118, 44, 'mounts', ''), lb(300, 236, 70, '', '[SQL :5432]'), lb(606, 246, 110, '', '[Redis :6379]'), lb(808, 230, 60, 'mounts', ''), lb(500, 476, 140, 'mounts its data folder', '')];
      k.key = [{ ...kBox('device', 'Deployment node'), bg: 'transparent' }, kBox('container', 'Container instance'), kBox('store', 'Container instance: data store'), kBox('vol', 'Volume'), kLine('A connection, with its port'), ...(ON ? [kAI()] : []), kUn('?')];
      return k;
    };
    const ENT = [
      ['Shared link', 2, 'A link that opens an album or photos without an account.', 20, 30],
      ['Album', 6, 'A named set of assets, shared with other users.', 330, 30],
      ['Tag', 3, 'A label people put on assets, nested by path.', 640, 30],
      ['User', 8, 'Someone with an account, and their settings.', 20, 210],
      ['Asset', 15, 'One photo or video, with its files and metadata.', 330, 210],
      ['Memory', 2, 'A set of assets brought back on a day.', 640, 210],
      ['Person', 5, 'Someone recognised across photos, named or not.', 20, 390],
      ['Face', 3, 'Where a face is in one asset, and its vector.', 330, 390],
      ['Library', 1, 'A folder on the server whose files are imported.', 640, 390],
    ];
    const erdDia = () => {
      CL = false;
      const k = dg('Conceptual entity diagram for Immich', 'What it stores · concepts', 860, 500, {});
      k.nodes = ENT.map(([n, t, d, x, y]) => nd('c-' + n, 'entity', x, y, 190, 100, n, '[Concept: ' + t + (t === 1 ? ' table]' : ' tables]'), d, { ai: true, on: goMapL('tables', { sel: n === 'Asset' ? 'assets' : '' }), link: n === 'Asset' ? 'What an asset goes through →' : 'Its tables →', lon: n === 'Asset' ? goMapL('lifecycle') : goMapL('tables') }));
      const M = 'url(#r7m)', O = 'url(#r7one)';
      k.edges = [ed('M210 254 H328', { ms: O, me: M }), ed('M150 210 V180 H270 V74 H328', { ms: O, me: M }), ed('M210 56 H328', { ms: M, me: O }), ed('M425 130 V208', { ms: M, me: M }), ed('M700 130 V170 H500 V208', { ms: M, me: M }), ed('M640 254 H522', { ms: M, me: M }), ed('M640 430 H585 V280 H522', { ms: O, me: M }), ed('M425 310 V388', { ms: O, me: M }), ed('M210 430 H328', { ms: O, me: M }), ed('M115 310 V388', { ms: O, me: M })];
      k.labels = [lb(222, 236, 100, 'owns', '', { ai: true }), lb(222, 162, 60, 'creates', '', { ai: true }), lb(222, 38, 100, 'opens', '', { ai: true }), lb(432, 162, 80, 'holds', '', { ai: true }), lb(560, 152, 80, 'labels', '', { ai: true }), lb(532, 236, 100, 'brings back', '', { ai: true }), lb(592, 320, 80, 'imports', '', { ai: true }), lb(432, 342, 80, 'shows', '', { ai: true }), lb(222, 412, 100, 'appears as', '', { ai: true }), lb(122, 342, 80, 'has', '', { ai: true })];
      k.key = [kBox('entity', 'Concept: a group of tables, named by AI'), kOne('Exactly one'), kCF('Many'), kAI('the concept and its relation, from the tables’ foreign keys')];
      return k;
    };
    const lifeDia = () => {
      CL = false;
      const k = dg('State diagram for an asset', 'What an asset goes through · from AssetStatus', 1000, 360, {});
      k.nodes = [
        nd('s0', 'state', 22, 157, 22, 22, '', '', '', { dot: true, pad: '0' }),
        nd('s-active', 'state', 110, 120, 200, 96, 'Active', "[status = 'active']", 'In the timeline, an album or the archive.'),
        nd('s-trashed', 'state', 420, 120, 200, 96, 'Trashed', "[status = 'trashed']", 'In the trash. It can be restored.'),
        nd('s-deleted', 'state', 730, 120, 200, 96, 'Deleted', "[status = 'deleted']", 'Gone from every view; its files wait for a job.'),
        nd('s1', 'state', 962, 157, 22, 22, '', '', '', { dot: true, pad: '0' }),
      ];
      k.nodes[0].bg = 'var(--ink)'; k.nodes[4].bg = 'var(--ink)'; k.nodes[4].bd = '4px double var(--sf)';
      k.edges = [ed('M44 168 H108'), ed('M310 150 H418'), ed('M420 190 H312'), ed('M620 168 H728'), ed('M210 216 V290 H830 V218'), ed('M930 168 H960')];
      k.labels = [lb(4, 182, 104, 'Uploaded', 'asset-media.service.ts:186', {}), lb(318, 112, 96, 'Deleted, trash on', 'trash.service.ts:52'), lb(318, 196, 96, 'Restored', 'trash.service.ts:31'), lb(626, 112, 100, 'Trash emptied, or 30 days pass', 'trash.service.ts:77'), lb(400, 296, 220, 'Deleted forever, or trash off', 'asset.service.ts:412'), lb(860, 214, 130, 'Files removed by the asset-delete job', 'asset.service.ts:448')];
      k.labels.forEach(l => { l.tcc = 'var(--ac)'; });
      k.key = [kBox('state', 'A value of AssetStatus'), kLine('A change, cited where the value is assigned')];
      return k;
    };

    // ---------- the small script ----------
    const scContext = () => {
      const k = dg('System context diagram for small-script', 'The outside world', 900, 300, {});
      k.nodes = [
        nd('you', 'person', 20, 120, 170, 96, 'You', '[Person]', ON ? 'Runs the script with a file and a currency.' : null, { ai: ON }),
        nd('convert', 'system', 320, 90, 240, 150, 'convert.py', '[Software system: Python script]', ON ? 'Converts the prices in a CSV file into another currency.' : null, { ai: ON }),
        nd('rates', 'outside', 680, 30, 200, 100, 'Exchange-rate API', '[Software system]\napi.exchangerate.host', ON ? 'Gives today’s rates for a base currency.' : null, { ai: ON }),
        nd('files', 'outside', 680, 180, 200, 100, 'Files on your disk', '[Outside: file system]', 'prices.csv in, prices_EUR.csv out'),
      ];
      k.edges = [ed('M190 168 H318'), ed('M560 120 H620 V80 H678'), ed('M560 210 H620 V230 H678')];
      k.labels = [lb(198, 130, 116, 'Runs it from', '[Terminal]'), lb(566, 54, 110, 'Asks for rates', '[HTTPS, JSON]'), lb(566, 246, 110, 'Reads and writes', '[CSV]')];
      k.key = [kBox('person', 'Person'), kBox('system', 'The software system'), kBox('outside', 'Outside system'), kLine('What it does, and its technology'), ...(ON ? [kAI()] : [])];
      return k;
    };
    const scFlow = () => {
      CL = false;
      const k = dg('How data moves in small-script', 'Data flow, by line', 900, 260, {});
      k.nodes = [
        nd('in', 'vol', 20, 40, 190, 72, 'prices.csv', '[File: argv[1]]', ''),
        nd('rates', 'outside', 20, 160, 190, 80, 'Exchange-rate API', '[HTTPS]', ''),
        nd('convert', 'container', 350, 80, 200, 110, 'convert.py', '[Python script]', 'One process, top to bottom.'),
        nd('out', 'vol', 690, 90, 190, 72, 'prices_EUR.csv', '[File, written beside the input]', ''),
      ];
      k.edges = [ed('M210 76 H280 V115 H348'), ed('M210 200 H280 V160 H348'), ed('M550 135 H688')];
      k.labels = [lb(218, 46, 130, 'rows: name, price, currency', 'convert.py:8'), lb(218, 206, 130, 'rates for the base currency', 'convert.py:12'), lb(560, 104, 128, 'converted rows', 'convert.py:19')];
      k.labels.forEach(l => { l.tcc = 'var(--ac)'; });
      k.key = [kBox('container', 'The script'), kBox('vol', 'File'), kBox('outside', 'Outside system'), kLine('What moves, cited to its line')];
      return k;
    };

    // ---------- sequence diagrams ----------
    const seq = (title, plain, parts, msgs, bgFrom, w) => {
      CL = false;
      const PW = 150, gap = (w - 40) / parts.length;
      const px = i => 20 + i * gap + (gap - PW) / 2, cx = i => px(i) + PW / 2;
      const rowH = 54, top = 92, H = top + msgs.length * rowH + 40;
      const k = dg(title, plain, w, H, {});
      k.nodes = parts.map(([id, n, t, kind], i) => nd('p-' + id, kind || 'container', px(i), 10, PW, 60, n, t, '', { pad: '7px 9px', fz: 12.5 }));
      k.edges = parts.map((p, i) => ed('M' + cx(i) + ' 70 V' + (H - 14), { da: '2 4', me: 'none', w: 1 }));
      k.labels = [];
      if (bgFrom >= 0) k.bands = [bn(10, top + bgFrom * rowH - 14, w - 20, (msgs.length - bgFrom) * rowH + 18, 'In the background', '', { ai: false })];
      msgs.forEach(([from, to, t, tc, o = {}], i) => {
        const y = top + i * rowH + 22, a = cx(from), b = cx(to);
        if (a === b) { k.edges.push(ed('M' + a + ' ' + y + ' h40 v16 h-38', { async: !!o.async })); k.labels.push(lb(a + 46, y - 6, 230, t, tc, { n: o.n })); }
        else { k.edges.push(ed('M' + a + ' ' + y + ' H' + (b + (b > a ? -2 : 2)), { async: !!o.async, da: o.reply ? '4 3' : undefined, me: o.reply ? 'url(#r7o)' : undefined })); k.labels.push(lb(Math.min(a, b) + 8, y - 30, Math.abs(b - a) - 14, t, tc, { n: o.n })); }
      });
      k.key = [kBox('container', 'Participant: a container or an area'), kLine('A call, while you wait'), kLine('Asynchronous: queued, runs later', true), { ...kBox('device', 'In the background'), bg: CL ? 'transparent' : 'var(--bnd)', bd: '1.2px dashed #98A2A0' }];
      return k;
    };
    const uploadSeq = () => seq('Sequence diagram: uploading a photo', 'Scenario · 6 steps', [
      ['mobile', 'immich-mobile', '[Container]'], ['pl', 'Photo library', '[Area · immich-server]', 'area'], ['db', 'database', '[Container]', 'store'], ['redis', 'redis', '[Container]', 'store'], ['jobs', 'Background jobs', '[Area · immich-server]', 'area'], ['ml', 'machine-learning', '[Container]'], ['mail', 'Notifications and email', '[Area · immich-server]', 'area'],
    ], [
      [0, 1, 'POST /assets: the photo', '[HTTPS]', { n: '1' }],
      [1, 2, 'Writes the asset, metadata, files, EXIF', '[SQL]', { n: '1' }],
      [1, 3, 'Queues metadata extraction', '[Redis]', { n: '2' }],
      [1, 2, 'Usage; album or shared link; workflows', '[SQL]', { n: '3' }],
      [1, 0, '201 Created', '', { reply: true }],
      [3, 4, 'Metadata → storage move → thumbnails', '', { async: true, n: '4' }],
      [4, 5, 'Faces, recognition, smart search, OCR', '[HTTP]', { async: true, n: '5' }],
      [4, 6, 'Album notification queues an email', '', { async: true, n: '6' }],
    ], 5, 1180);
    const scriptSeq = () => seq('Sequence diagram: running the script', 'Scenario · 5 steps', [
      ['you', 'You', '[Person]', 'person'], ['py', 'convert.py', '[Python script]'], ['in', 'prices.csv', '[File]', 'vol'], ['api', 'Exchange-rate API', '[Outside]', 'outside'], ['out', 'prices_EUR.csv', '[File]', 'vol'],
    ], [
      [0, 1, 'python convert.py prices.csv EUR', '', { n: '1' }],
      [1, 2, 'Reads every row', 'convert.py:8', { n: '2' }],
      [1, 3, 'GET /latest?base=USD', '[HTTPS] convert.py:12', { n: '3' }],
      [3, 1, 'rates, as JSON', '', { reply: true }],
      [1, 4, 'Writes each row, converted', 'convert.py:17', { n: '4' }],
      [1, 0, 'Prints “Converted 12 rows”', 'convert.py:21', { n: '5' }],
    ], -1, 980);

    // ---------- page blocks ----------
    const sg = (t, sup) => ({ t, sup: sup || '', hasSup: !!sup });
    const Q = t => ({ isQ: true, t });
    const H = (segs, o = {}) => ({ isH: true, segs: typeof segs === 'string' ? [sg(segs)] : segs, fz: o.fz || 'clamp(20px,5.4cqw,25px)' });
    const evRows = [['immich-server is a NestJS server, called by immich-web, immich-mobile and immich-cli', 'server/src/main.ts:12'], ['It keeps state in database and redis', 'config.repository.ts:203, :237'], ['It calls machine-learning over HTTP', 'config.dto.ts:624'], ['Requests queue 23 kinds of job, in chains', 'job.service.ts:214'], ['Shared platform: 214 imports from 10 areas', 'counted by rule · Written by AI']].map(([w, r], i) => ({ i: String(i + 1), w, r }));
    const MAI = (t, evn) => ({ isMAI: true, t: t || 'Written by AI from these facts', hasEv: !!evn, ev: evn || '', caret: ev ? '▾' : '▸', evOpen: !!evn && ev, rows: evRows, onEv: () => self.S({ ev: !ev }), onMark: c.mkAI });
    const MNO = t => ({ isMNO: true, t });
    const NOTE = (t, s, acts = [], o = {}) => ({ isNote: true, t, s, acts: acts.map(([l, on, pri]) => ({ l, on: on || noop, bg: pri ? 'var(--inv)' : 'transparent', fg: pri ? 'var(--invf)' : 'var(--ac)', pad: pri ? '6px 14px' : '6px 0' })), hasActs: acts.length > 0, bd: o.bd || '1px solid var(--ln)', bg: o.bg || 'var(--pn)' });
    const SHOWS = (t, ai) => ({ isShows: true, t, ai: !!ai, pr: !ai, onMark: ai ? c.mkAI : c.mkProven });
    const DIA = d => ({ isDia: true, d });
    const NOTICE = t => ({ isNotice: true, t, onMark: c.mkAI });
    const HEAD = (t, s) => ({ isHead: true, t, s: s || '', hasS: !!s });
    const CARDS = items => ({ isCards: true, items: items.map(([n, l, s, on, nr]) => ({ n, l, s, on: on || noop, nr: !!nr })) });
    const PTS = items => ({ isPoints: true, items: items.map(([k, t, refs, about]) => ({ k: k === 'q' ? 'Question' : 'Observation', t, refs, about: about || '', hasAbout: !!about })) });
    const ROWS = (items, o = {}) => ({ isRows: true, items: items.map(([l, s, r, on, m]) => ({ l, s: s || '', hasS: !!s, r: r || '→', on: on || noop, ff: m ? mono : "'Public Sans',sans-serif", fz: m ? 13 : 14 })) });
    const STEPS = groups => ({ isSteps: true, groups: groups.map(([g, steps]) => ({ g, hasG: !!g, steps: steps.map(([n, t, sf, on]) => ({ n, t, sf, on: on || noop })) })) });
    const PAR = (t, o = {}) => ({ isP: true, t, c: o.c || 'var(--mu)', fz: o.fz || 13 });
    const TABS = items => ({ isTabs: true, items: items.map(([id, l, s]) => ({ l, s, on: () => self.S({ face: id }), w: id === face ? 600 : 400, c: id === face ? 'var(--ink)' : 'var(--mu)', bar: id === face ? 'inset 0 -2px 0 var(--ac)' : 'none' })) });
    const ENTRIES = items => ({ isEntries: true, items: items.map(([l, path, s, m, on]) => ({ l, path, hasPath: !!path, s, hasS: !!s, m, hasM: !!m, on: on || noop })) });
    const TRUST = t => ({ isTrust: true, t, on: go('about'), onMark: c.mkUnres });
    const ACT = (l, on, s) => ({ isAct: true, l, on, s: s || '', hasS: !!s });
    const LINK = (l, on) => ({ isLink: true, l, on });
    const SECN = cur => ({ isSec: true, items: [['features', ON ? '17' : '14', ON ? 'Features' : 'Areas', ON ? 'What it can do, by purpose' : 'What it does, by its routes', goDoes('')], ['scenarios', ON ? '3' : '—', 'Scenarios', ON ? 'What happens, step by step' : 'Told by the AI step, which is off', goDoes('scenarios'), !ON], ['used', '4', 'How it’s used', 'Screens, API and two command lines', goDoes('used')], ['flows', '388', 'Every flow', 'The exact steps of each entry point', goDoes('flows')]].map(([id, n, l, q, on, dim]) => ({ n, l, q, on, w: id === cur ? 600 : 500, bg: id === cur ? 'var(--sel)' : 'var(--sf)', bar: id === cur ? 'inset 0 2px 0 var(--ink)' : 'none', op: dim ? .55 : 1 })) });
    const FK = [['pages', 1], ['routes', .72], ['jobs', .5], ['tables', .32], ['commands', .18]];
    const FL = [['Photo library', 12, 46, 6, 6, 0], ['Administration console', 9, 38, 1, 2, 0], ['Sharing with people', 7, 30, 2, 5, 0], ['Uploads and sync', 3, 28, 9, 4, 4], ['Accounts and sign-in', 6, 26, 2, 4, 0], ['Face and people recognition', 3, 24, 4, 4, 0], ['Background processing', 1, 10, 14, 1, 0], ['Tags and stacks', 2, 18, 1, 3, 0], ['Search and map', 3, 12, 3, 2, 0], ['Automation', 2, 14, 3, 2, 0], ['External libraries', 2, 12, 5, 2, 0], ['Server administration commands', 0, 0, 0, 2, 14], ['Notifications', 1, 10, 4, 2, 0], ['App setup', 1, 12, 1, 1, 0], ['Memories', 1, 8, 2, 2, 0], ['Backups and integrity', 1, 8, 4, 1, 0], ['Video playback', 1, 4, 3, 1, 0]];
    const FEATG = () => ({ isFeat: true, key: FK.map(([l, op]) => ({ l, op })), items: FL.map(([n, ...nums]) => {
      const sz = nums.reduce((a, b) => a + b, 0), big = sz >= 34, k = Object.keys(FEAT).find(x => FEAT[x][0] === n);
      return { n, l: k ? FEAT[k][1] : '', hasL: !!k && big, g: sz, b: 110 + sz * 3, h: big ? 128 : 84, fz: big ? 15 : 13, nr: PART && n === 'Uploads and sync',
        seg: nums.map((v, i) => ({ n: v, op: FK[i][1] })).filter(s => s.n > 0),
        m: nums.map((v, i) => v ? v + ' ' + (v === 1 ? FK[i][0].slice(0, -1) : FK[i][0]) : '').filter(Boolean).join(' · '),
        on: n === 'Face and people recognition' ? goDoes('feature') : noop };
    }) });
    const STOR = () => ({ isStories: true, items: [['What happens when you upload a photo?', 3, 3, ['immich-mobile', 'immich-server', 'database', 'redis', 'machine-learning'], 'the upload’s flow and 11 job flows', goDoes('scenario')], ['What happens when you sign in with OAuth?', 4, 0, ['immich-web', 'immich-server', 'OAuth provider', 'database'], '2 flows', noop], ['What happens when an admin deletes a user?', 1, 1, ['immich-web', 'immich-server', 'database', 'redis'], '1 flow and 3 job flows', noop]].map(([q, w, bg, ch, m, on]) => {
      const ns = Array.from({ length: w + bg }, (_, i) => ({ n: String(i + 1) }));
      const up = on !== noop, st = f => e => { if (e && e.stopPropagation) e.stopPropagation(); f(); };
      const acts = [['Steps', on, 'numbered, in words'], ['Sequence diagram', up ? goDoes('upload') : noop, 'who calls whom, in order'], ['On the map', up ? goMapL('dynamic') : noop, 'numbered arrows on the apps']].map(([l, f, s]) => ({ l, s, on: st(f) }));
      return { q, w: ns.slice(0, w), b: ns.slice(w), hasB: bg > 0, ch: ch.map(l => ({ l })), m: (w + bg) + ' steps · ' + m, on, acts };
    }) });
    const WAYS = () => ({ isWays: true, items: [['screens', 'Screens', '55', 'pages', 'For people using the app, in the browser and on the phone.', '/photos\n/people/:id\n/albums/:id'], ['api', 'API', '304', 'routes', 'For other programs, and the apps themselves.', 'POST /assets\nGET  /timeline/buckets\nPOST /search/smart'], ['admin', 'Admin command line', '14', 'commands', 'For admins, run on the server.', '$ immich-admin list-users\n$ immich-admin reset-admin-password'], ['cli', 'Upload command line', '4', 'commands', 'For uploading folders from a computer.', '$ immich login <url> <key>\n$ immich upload ~/Pictures -r']].map(([id, l, n, u, s, ex]) => ({ l, n, u, s, ex, on: () => { self.goTo('does', { sub: 'used' }); self.S({ face: id }); } })) });
    const FLOWB = () => ({ isFlowBar: true, n: '388', t: 'flows, one per entry point, each step cited to its line', go: 'Every flow', seg: [['routes', 304, 1], ['jobs', 66, .55], ['commands', 18, .28]].map(([l, n, op]) => ({ l, n, op })), on: goDoes('flows') });

    const failNote = () => FAILED ? [NOTE('The AI step failed on the 18 Oct push · 9c3e7d1', 'Anthropic’s API timed out three times, so nothing on this page is written by AI. Every proven fact is here; the parts the AI writes are absent. This try cost nothing.', isL || isH ? [['Try again', noop, true], ['What failed', go('about')]] : [], { bd: '1px solid var(--ink)' })] : [];
    const partNote = () => PART ? [NOTE('Partly read: immich-mobile wasn’t read this time', 'The read stopped at its 20-minute limit before the 1,231 Dart files. Everything else was read, and the AI step wrote from what was. Boxes it didn’t reach are hatched.', isL || isH ? [['Read it again', noop, true]] : [], { bg: 'var(--pn)' })] : [];
    const states = () => [...failNote(), ...partNote()];
    const noAI = t => MNO(t || (FAILED ? 'Written from templates, because the AI step failed' : isC ? 'Written from templates · the website runs no AI for visitors' : 'No AI used'));
    const absent = (what, rest) => [Q(what), H(FAILED ? 'This page is written by the AI step, which failed on this update.' : 'This page is written by the AI step, which is off for ' + (script ? 'small-script' : 'immich') + '.', { fz: 'clamp(19px,5cqw,22px)' }), PAR(rest, { c: 'var(--ink)', fz: 14 }), ...(isL ? [ACT('Update with AI explanations…', c.askAI, 'Shows what it sends and roughly what it costs before anything leaves this machine')] : [])];

    const FEAT = {
      photo: ['Photo library', 'People keep, browse and sort their photos and videos on one timeline.', 'the timeline and archive pages, about 40 routes and the asset tables; it borrows nothing and most features borrow from it.'],
      upload: ['Uploads and sync', 'Phones and folders send their photos in, and every client stays in step.', 'the upload and sync routes, the mobile backup, the CLI’s upload command, and the jobs each upload sets off.' + (PART ? ' immich-mobile wasn’t read, so its part is missing.' : '')],
      share: ['Sharing with people', 'Users share albums, photos and links with other people, including those without an account.', 'the album and shared-link pages, about 30 routes and their tables; it borrows assets and users.'],
      faces: ['Face and people recognition', 'The app finds faces, groups them into people and lets users name and correct them.', 'the people pages, two dozen routes, four kinds of job and the machine-learning service; its own tables, and the asset and user tables it borrows.'],
      search: ['Search and map', 'People find photos by what is in them, where they were taken, and when.', 'the search and map pages, a dozen routes, smart-search and duplicate jobs, and the machine-learning service.'],
    };
    const ALLF = ['Photo library', 'Sharing with people', 'Accounts and sign-in', 'Face and people recognition', 'Search and map', 'Memories', 'Tags and stacks', 'Administration console', 'External libraries', 'Background processing', 'Notifications', 'Backups and integrity', 'Video playback', 'Automation', 'Server administration commands', 'App setup', 'Uploads and sync'];
    const fcard = k => { const f = FEAT[k]; return [f[0], f[1], 'Spans ' + f[2], k === 'faces' ? goDoes('feature') : goDoes('allfeatures'), PART && k === 'upload']; };
    const REVIEW = [
      ['o', 'The processing pipeline is a deep chain of queued jobs, up to about eight levels from library sync to person thumbnails. It is flexible, but the end-to-end behaviour, retries and failure handling are hard to follow from any one place.', 'job.service.ts:214 · 23 job flows', 'Background processing'],
      ['q', 'Upload is a wide synchronous flow. One request writes many tables, handles shared links and albums, sends notifications, updates usage and triggers workflows. Failures partway through could leave partial state, and the facts do not show how this is handled.', 'asset-media.service.ts:142–231', 'Uploads and sync'],
      ['o', 'Thumbnail generation is queued after the storage-template move, which itself follows metadata extraction. That ties thumbnails, and everything after them, to the storage-template step.', 'job.service.ts:251, :263', 'Face and people recognition · Search and map'],
      ['o', 'Shared platform is called by every other area of immich-server, 214 times. A change there reaches every feature, and the facts show no boundary inside it.', 'counted from 214 imports', 'Used everywhere'],
      ['o', 'immich-server runs the API and the job workers from one image, started in two modes. Scaling one means scaling both, unless the deployment splits them.', 'docker-compose.yml:12 · main.ts:31', 'Where it runs'],
      ['q', 'machine-learning is reached at an address compiled into the server. If it is down, the jobs that call it retry, but the facts do not show what a person sees meanwhile.', 'config.dto.ts:624 · job.repository.ts:88', 'Face and people recognition'],
      ['o', 'Sharing reads the photo library’s tables directly, in 14 places, rather than through its service. The two features are harder to change apart.', 'album.service.ts:118, shared-link.service.ts:74, …', 'Sharing with people'],
      ['o', 'Search keeps its own copy of what is in each photo, as vectors in database. Reindexing is a job, so search can lag behind uploads.', 'smart-info.service.ts:58', 'Search and map'],
    ];
    const trustOn = PART ? 'Every part and connection here is proven from the code that was read; the plain sentences are written by AI on top of them. 11 things couldn’t be resolved, and immich-mobile wasn’t read.' : 'Every part and connection here is proven from your code; the plain sentences are written by AI on top of them. 11 things couldn’t be resolved.';
    const trustOff = FAILED ? 'Everything here is proven from your code; the AI step failed, so nothing is written by AI. 11 things couldn’t be resolved.' : 'Everything here is proven from your code; 11 things couldn’t be resolved.';

    // ---------- the pages ----------
    let blocks = null, label = '';
    const phoneParts = () => ROWS([
      ['immich-web', 'Container: SvelteKit · answers now · calls immich-server', '', go('map', { level: 'containers', sel: 'immich-web', rail: 'inspector' }), true],
      ['immich-mobile', PART ? 'Container: Flutter · Not read this time' : 'Container: Flutter · answers now · calls immich-server', '', noop, true],
      ['immich-cli', 'Container: Node.js · answers now · calls immich-server', '', noop, true],
      ['immich-server', 'Container: NestJS · both: answers now, and runs the background jobs', '', noop, true],
      ['database', 'Container: PostgreSQL · answers now', '', noop, true],
      ['redis', 'Container: Valkey · later, in the background', '', noop, true],
      ['machine-learning', 'Container: Python · later, in the background', '', noop, true],
    ]);
    const ovDia = () => {
      CL = false;
      const k = dg(ON ? 'Container diagram for Immich, grouped by when it answers' : 'Container diagram for Immich', 'Apps and services', 860, 400, {});
      const grp = ON ? [bn(10, 30, 840, 196, 'Answers now', 'grouped by AI', { ai: true }), bn(10, 236, 840, 150, 'Later, in the background', 'grouped by AI', { ai: true })] : [];
      k.bands = grp;
      const sm = (id, k2, x, y, w, h, n, t, o = {}) => nd(id, k2, x, y, w, h, n, t, '', { pad: '6px 9px', fz: 12.5, on: go('map', { level: 'containers', sel: id, rail: 'inspector' }), ...o });
      k.nodes = [sm('immich-web', 'container', 30, 58, 170, 48, 'immich-web', 'SvelteKit'), sm('immich-mobile', 'container', 30, 116, 170, 48, 'immich-mobile', 'Flutter', PART ? { nr: true } : {}), sm('immich-cli', 'container', 30, 174, 170, 48, 'immich-cli', 'Node.js'), sm('immich-server', 'container', 300, 64, 200, 300, 'immich-server', 'NestJS · the API, and the workers', { uq: '? 11' }), sm('database', 'store', 610, 92, 200, 56, 'database', 'PostgreSQL'), sm('redis', 'store', 610, 262, 200, 46, 'redis', 'Valkey · job queues'), sm('machine-learning', 'container', 610, 320, 200, 46, 'machine-learning', 'Python')];
      k.edges = [ed('M200 82 H298'), ed('M200 140 H298'), ed('M200 198 H298'), ed('M500 120 H608'), ed('M500 285 H608'), ed('M500 343 H608')];
      k.labels = [lb(212, 64, 84, 'Calls', '[HTTPS]'), lb(212, 122, 84, 'Calls', '[HTTPS]'), lb(212, 180, 84, 'Calls', '[HTTPS]'), lb(512, 92, 96, 'Reads, writes', '[SQL]'), lb(512, 257, 96, 'Queues jobs', '[Redis]'), lb(512, 315, 96, 'Asks for faces', '[HTTP]')];
      k.heads = [{ x: 30, t: 'What people use' }, { x: 300, t: 'What they call' }, { x: 610, t: 'Where data is kept and work is done' }];
      k.key = [kBox('container', 'Container'), kBox('store', 'Data store'), kLine('A call found in the code'), ...(ON ? [{ ...kBox('device', 'A group, from the thesis'), bd: '1.2px dashed #98A2A0', bg: 'var(--bnd)' }] : []), kUn('? 11'), ...(PART ? [kNR()] : [])];
      k.compact = true;
      return k;
    };

    if (!loading && !cmp && repo === 'immich' && screen === 'overview' && sub === 'review') {
      label = 'Overview › Review';
      blocks = ON ? [...states(), Q('What would an architect point out?'), H('Most of what an architect would point out is about the chains of jobs behind an upload: eight points, two of them questions the facts can’t settle.'), MAI('Written by AI from these facts · a reading, not a measurement'), PTS(REVIEW), PAR('Each point opens where it applies: on its feature’s page, and in the rail when its box is selected on the Map. Surprises, what one push brought, are in What changed.')] : absent('What would an architect point out?', 'Everything a review would rest on is still here, proven: the parts and their calls on the Map, the 23 job flows in What it does › Every flow, and every table in Reference.');
    } else if (!loading && !cmp && repo === 'immich' && screen === 'overview' && (st === 'default' || st === 'onerepo')) {
      label = 'Overview';
      const thesis = [sg('Immich is a self-hosted photo and video platform built around one NestJS server (immich-server) that web, mobile and CLI clients all call over an API.', '1'), sg(' The server keeps state in PostgreSQL and Redis and delegates image understanding to a separate Python machine-learning service.', '2,3'), sg(' Requests do the quick work and hand the rest to chains of background jobs, such as metadata, thumbnails, faces, OCR, smart search and duplicates.', '4'), sg(' Nearly every feature area also depends on one large shared-platform area.', '5')];
      const pic = phone ? [phoneParts()] : [DIA(ovDia())];
      if (ON) blocks = [...states(), Q('What is this?'), H(thesis, { fz: 'clamp(18px,4.6cqw,21px)' }), MAI('Written by AI from these facts', '9 sources'),
        SHOWS('What it shows: the seven parts in columns by who calls whom. Every arrow is a call found in the code; the two groups are the thesis’s.', false), ...pic,
        NOTICE('Everything a person does goes through immich-server. The slow work leaves the request: it waits in redis until a worker takes it, and the faces and search wait on machine-learning.'),
        HEAD('What it does', 'by purpose'), H('A photo library first, with sharing, people and search around it, and the jobs that keep them current.', { fz: '18px' }), MAI(), CARDS(['photo', 'upload', 'share', 'faces', 'search'].map(fcard)), LINK('See all 17 features', goDoes('allfeatures')), PAR(PART ? 'Every page, route, command and job that was read is in a feature but 6. immich-mobile wasn’t read, so its screens are in none yet.' : 'Every page, route, command and job is in a feature but 6.', { c: 'var(--ink)', fz: 14 }), LINK('Not in a feature', goDoes('notin')),
        HEAD('What would an architect point out?'), PTS(REVIEW.slice(0, 3)), LINK('See the whole review', go('overview', { sub: 'review' })),
        TRUST(trustOn)];
      else blocks = [...states(), Q('What is this?'), H([sg('“Self-hosted photo and video management solution.”', '1'), sg(' immich is made of seven parts. Three clients, immich-web, immich-mobile and immich-cli, call immich-server, which stores data in database, queues work in redis and calls machine-learning.', '2–6')], { fz: 'clamp(19px,5cqw,23px)' }), noAI(FAILED ? undefined : isC ? undefined : 'No AI used · the purpose is quoted from the app’s own description; the rest is written from templates'),
        SHOWS('What it shows: the seven parts in columns by who calls whom. Every arrow is a call found in the code.', false), ...pic,
        HEAD('What it does', 'said with its routes’ verbs'), ROWS([['Adds, lists, updates and deletes assets', 'POST, GET, PUT, DELETE /assets · 31 routes', '', goDoes('')], ['Creates, shares and lists albums', '/albums · 14 routes', '', goDoes('')], ['Lists, updates and merges people', '/people · 9 routes', '', goDoes('')], ['Searches assets by metadata, by what is in them, and by place', '/search · 8 routes', '', goDoes('')], ['Creates and opens shared links', '/shared-links · 7 routes', '', goDoes('')]]), LINK('See all 14', goDoes('')),
        TRUST(trustOff)];
    } else if (!loading && repo === 'immich' && screen === 'does' && sub !== 'upload') {
      if (sub === 'feature') {
        label = 'What it does › Face and people recognition';
        if (ON) {
          CL = false;
          const k = dg('Its slice: Face and people recognition', 'What it owns, borrows, and uses everywhere', 980, 520, {});
          k.bands = [bn(10, 10, 960, 200, 'Its own', ''), bn(10, 224, 960, 160, 'Borrowed from other features', ''), bn(10, 398, 960, 112, 'Used everywhere', '', { bg: 'var(--pn)' })];
          const s = (id, kd, x, y, w, h, n, t, d, o) => nd(id, kd, x, y, w, h, n, t, d, { ai: false, ...o });
          k.nodes = [s('f-pages', 'component', 30, 44, 210, 140, 'The people pages', '[Screens: 3 pages · immich-web]', '/people, /people/:id, and the face editor on a photo.'), s('f-routes', 'component', 270, 44, 210, 140, 'People and face routes', '[API: 24 routes]', 'List, name, hide, merge and reassign people and faces.'), s('f-jobs', 'component', 510, 44, 210, 140, 'Face jobs', '[Background: 4 kinds of job]', 'Face detection, facial recognition, person thumbnail, and the nightly people tidy-up.'), s('f-tables', 'store', 750, 44, 200, 140, 'Its tables', '[4 tables]', 'person, asset_faces, face_search, person_audit'),
            s('b-assets', 'store', 30, 256, 280, 110, 'assets and their thumbnails', '[Photo library]', 'Face detection starts from a photo’s preview.'), s('b-users', 'store', 340, 256, 220, 110, 'users', '[Accounts and sign-in]', 'Each person belongs to one user.'), s('b-ml', 'container', 590, 256, 360, 110, 'machine-learning', '[Container · shared with Search and map]', 'Returns face boxes and the vector for each face.'),
            s('e-shared', 'everywhere', 30, 428, 920, 66, 'Shared platform', '[Used everywhere]', 'The job queue, database access and configuration: 19 of its calls come from this feature.')];
          k.edges = [ed('M240 114 H268'), ed('M480 114 H508'), ed('M720 114 H748'), ed('M170 256 V210 H615 V186', { async: true }), ed('M720 140 H735 V240 H770 V254')];
          k.labels = [lb(244, 86, 24, '', ''), lb(320, 196, 260, 'A new thumbnail sets off face detection', '', {}), lb(778, 216, 160, 'Asks for faces', '[HTTP]')];
          k.key = [kBox('component', 'Pages, routes or jobs, read from the code'), kBox('store', 'Tables'), kBox('container', 'Container'), kBox('everywhere', 'Used everywhere'), kLine('A call'), kLine('Sets off, queued', true)];
          blocks = [...states(), Q('How does Face and people recognition work?'), H('The app finds faces, groups them into people and lets users name and correct them.'), MAI('Written by AI from these facts · what the feature contains is proven'),
            SHOWS('What it shows: its slice. 3 pages, 24 routes, 4 kinds of job and 4 tables of its own; the assets and users it borrows; and Shared platform, which it uses like everything else. The counts are worked out over the AI’s grouping, so they take its mark.', true), DIA(k),
            NOTICE('Nothing in this feature starts on its own. Face detection waits for a photo’s thumbnail, so a photo without one never gets faces, and recognition runs as a second job, so people appear a little after their faces.'),
            HEAD('One step away'), ROWS([['Its scenarios', 'What happens when you upload a photo? · What happens when you merge two people?', '', goDoes('scenarios')], ['What it stores', 'Person and Face, its own; Asset and User, borrowed', '', goMapL('data')], ['Its screens and API', '3 pages and 24 routes, in How it’s used', '', goDoes('used')], ['Its review points', '2 · “Thumbnail generation is queued after the storage-template move…”', '', go('overview', { sub: 'review' })], ['Its flows', '27, one per entry point', '', goDoes('flows')]]),
            PAR('Uploads and sync sets it off. It sets off Search and map’s filtering by person.', { c: 'var(--ink)' })];
        } else blocks = [...states(), Q('How do people work?'), H('Lists, names, hides and merges people, and reassigns their faces: GET, PUT and POST /people, and 6 more routes.'), noAI('No AI used · said with the verbs of its routes, each cited'),
          PAR('Without the AI step there is no slice picture: which pages, jobs and tables serve this purpose is the AI’s grouping. What is proven is each entry point’s flow.', { c: 'var(--ink)', fz: 14 }),
          HEAD('Its flows', 'one per entry point'), ROWS([['GET /people', 'flow · 4 steps · person.controller.ts:41', '', goDoes('upload'), true], ['PUT /people/:id', 'flow · 5 steps · person.controller.ts:77', '', noop, true], ['POST /people/:id/merge', 'flow · 7 steps · person.controller.ts:112', '', noop, true], ['PUT /people/:id/reassign', 'flow · 6 steps · person.controller.ts:131', '', noop, true], ['job: facial-recognition', 'flow · 9 steps · person.service.ts:402', '', noop, true]]), LINK('See all 9', goDoes('flows'))];
      } else if (sub === 'scenarios') {
        label = 'What it does › Scenarios';
        blocks = ON ? [...states(), Q('What happens when someone does the things that matter?'), H('Three stories explain how immich works: one upload, one sign-in and one deletion, each followed from the request into the jobs it sets off.'), MAI(), STOR(), PAR('Each feature lists its own: Face and people recognition has two.')] : absent('What happens when someone does the things that matter?', 'Scenarios are chosen and told by the AI step. Every flow they would join is still here, proven, under What it does › Every flow.');
      } else if (sub === 'scenario') {
        label = 'What it does › Scenarios › Uploading a photo';
        const fl = goDoes('upload');
        blocks = ON ? [...states(), Q('What happens when you upload a photo?'),
          SHOWS('What it shows: six steps across immich-mobile, three areas of immich-server, database, redis and machine-learning; three while you wait, three in the background. The scenario is the AI’s, so this takes its mark.', true), DIA(uploadSeq()),
          STEPS([['', [['1', 'The upload controller passes the file to AssetMediaService, which writes the asset, its metadata, file records and EXIF data.', 'steps 1–4 of the upload’s flow', fl], ['2', 'It queues metadata extraction, and adds the asset to a shared link or album if the upload targets one.', 'steps 5–6 of the upload’s flow', fl], ['3', 'It updates the user’s storage usage and starts any workflows set to run on new photos.', 'steps 7–8 of the upload’s flow', fl]]], ['In the background', [['4', 'In the background, metadata extraction leads to the storage-template move, then thumbnails.', 'three job flows', goDoes('flows')], ['5', 'Thumbnails fan out into face detection, then recognition, plus video encoding, OCR and smart search, which queues duplicate detection.', 'six job flows', goDoes('flows')], ['6', 'The album notification queues an email to the people involved.', 'two job flows', goDoes('flows')]]]]),
          ACT('Show on the map', goMapL('dynamic'), 'Apps and services, with these steps as numbered arrows'),
          NOTICE('The request returns after step 3, but most of the work is still ahead: a photo shows on the timeline at once and gains its thumbnail, faces and search later. If step 1 fails partway, the facts don’t show what is undone.')] : absent('What happens when you upload a photo?', 'The upload’s flow is still here, proven, step by step: What it does › Every flow › POST /assets.');
      } else if (sub === 'used') {
        label = 'What it does › How it’s used';
        const tabs = TABS([['screens', 'Screens', '55 pages'], ['api', 'API', '304 routes'], ['admin', 'Command line', 'immich-admin · on the server'], ['cli', 'Command line', 'immich · for uploading']]);
        let list, note;
        if (face === 'api') { note = ON ? MAI('Grouped by feature, written by AI · every route and field is proven from the OpenAPI document') : noAI('No AI used · grouped by the OpenAPI document’s tags'); list = ENTRIES([['Upload a photo', 'POST /assets', 'Sends the file with deviceAssetId and fileCreatedAt; gets back its id, and whether it was new or a duplicate.', 'Uploads and sync · asset-media.controller.ts:62'], ['Browse the timeline', 'GET /timeline/buckets → GET /timeline/bucket', 'Asks for the months that have photos, then one month’s assets.', 'Photo library · timeline.controller.ts:21'], ['Share an album', 'POST /albums → PUT /albums/:id/users', 'Creates the album, then adds people with a role.', 'Sharing with people · album.controller.ts:88'], ['Find people', 'GET /people → GET /people/:id/thumbnail', 'Lists the people recognised, then each one’s face.', 'Face and people recognition · person.controller.ts:41'], ['Search', 'POST /search/smart', 'Sends a sentence; gets back assets ranked by what is in them.', 'Search and map · search.controller.ts:57']]); }
        else if (face === 'admin') { note = PAR('Proven: read from the commands and what they change.'); list = ENTRIES([['reset-admin-password', 'immich-admin reset-admin-password', 'Sets a new password for the admin and prints it.', 'changes users.password · reset-admin-password.command.ts:18'], ['list-users', 'immich-admin list-users', 'Prints every user, with their email and whether they are an admin.', 'reads users · list-users.command.ts:11'], ['enable-password-login', 'immich-admin enable-password-login', 'Turns password sign-in back on. Its pair turns it off.', 'changes system_metadata · password-login.command.ts:14'], ['enable-oauth-login', 'immich-admin enable-oauth-login', 'Turns OAuth sign-in on. Its pair turns it off.', 'changes system_metadata · oauth-login.command.ts:14'], ['change-media-location', 'immich-admin change-media-location', 'Moves the upload folder and rewrites every asset’s path.', 'changes assets.originalPath · media-location.command.ts:22']]); }
        else if (face === 'cli') { note = PAR('Proven: read from the commands and the routes they call.'); list = ENTRIES([['upload', 'immich upload <paths> --recursive --album', 'Uploads files and folders, skipping what the server already has; --dry-run says what it would send.', 'calls POST /assets · upload.ts:96'], ['login', 'immich login <url> <key>', 'Saves the server’s address and an API key.', 'writes ~/.config/immich/auth.yml · login.ts:14'], ['logout', 'immich logout', 'Forgets them.', 'login.ts:52'], ['server-info', 'immich server-info', 'Prints the server’s version and how many photos and videos it holds.', 'calls GET /server/about · server-info.ts:9']]); }
        else { note = ON ? MAI('Written by AI from each page’s name and the routes it calls · archdoc doesn’t read a page’s markup yet') : noAI('No AI used · each page’s name and the routes it calls; what it shows needs its markup read'); const D = (t) => ON ? t : ''; list = ENTRIES([['Timeline', '/photos', D('Browse every photo by date; select some to share, archive or delete them. Opens a photo.'), 'calls GET /timeline/buckets, GET /timeline/bucket, GET /assets/:id'], ['People', '/people', D('See everyone recognised; name, hide or merge people. Opens one person’s photos.'), 'calls GET /people, PUT /people/:id, POST /people/:id/merge'], ['An album', '/albums/:id', D('See an album’s photos and comments, and who it is shared with.'), 'calls GET /albums/:id, GET /activities, PUT /albums/:id/users'], ['Map', '/map', D('See photos where they were taken.'), 'calls GET /map/markers'], ['Jobs', '/admin/jobs-status', D('Admins pause, resume and start each queue of background jobs.'), 'calls GET /jobs, PUT /jobs/:id']]); }
        blocks = [...states(), Q('How is it used, and what does each kind of user see?'), H('Immich is used four ways: on screens, through its API, and from two command lines — one on the server for admins, one for uploading.'), PAR('Proven: the faces follow the entry points the code has.'), tabs, note, list, ...(face === 'screens' || face === 'api' ? [LINK(face === 'screens' ? 'See all 55 pages' : 'See all 304 routes, by feature', noop)] : [])];
      } else if (sub === 'flows') {
        label = 'What it does › Every flow';
        blocks = [...states(), Q('What are the exact steps of each entry point?'), H('Every route, command and job, each told as the steps its code takes: 304 routes, 18 commands and 66 jobs.'), PAR('Proven: each step cites its line. The same set as Reference › Every entry point.'), ROWS([['POST /assets', 'Upload a photo · 8 steps', '', goDoes('upload'), true], ['job: metadata-extraction', '6 steps', '', noop, true], ['job: thumbnail-generation', '5 steps', '', noop, true], ['job: face-detection', '7 steps', '', noop, true], ['job: smart-search', '4 steps', '', noop, true]]), LINK('See all 388', noop)];
      } else if (sub === 'allfeatures') {
        label = 'What it does › Every feature';
        blocks = ON ? [Q('What is it made of, by purpose?'), H('All 17 features, in the order the AI step found them.'), MAI(), ROWS(ALLF.map(n => [n, n === 'Face and people recognition' ? FEAT.faces[1] : n === 'Sharing with people' ? FEAT.share[1] : '', '', n === 'Face and people recognition' ? goDoes('feature') : noop]))] : absent('What is it made of, by purpose?', 'Without it, What it does says what each area does with the verbs of its routes.');
      } else if (sub === 'notin') {
        label = 'What it does › Not in a feature';
        blocks = [Q('What did no feature take?'), H('Six entry points are in no feature: health checks, version checks and two jobs that only clean up.'), MAI('Counted by rule over the AI’s features, so it takes their mark'), ROWS([['GET /server/ping', 'route · server.controller.ts:31', '', noop, true], ['GET /server/version', 'route · server.controller.ts:44', '', noop, true], ['GET /server/version-history', 'route · server.controller.ts:52', '', noop, true], ['GET /.well-known/immich', 'route · app.controller.ts:18', '', noop, true], ['job: clean-old-audit-logs', 'job · audit.service.ts:22', '', noop, true], ['job: clean-old-session-tokens', 'job · session.service.ts:30', '', noop, true]])];
      } else {
        label = 'What it does';
        blocks = ON ? [...states(), Q('What can it do?'), H('A photo library first, with sharing, people and search around it, and the jobs that keep them current.'), MAI(),
          HEAD('17 features', 'each a slice of pages, routes, jobs, tables and commands · sized by how much it owns'), FEATG(), PAR('Every page, route, command and job is in a feature but 6.', { fz: 13 }), LINK('Not in a feature', goDoes('notin'))]
          : [...states(), Q('What can it do?'), H('What immich does, said with the verbs of its routes: 14 areas, each cited to its routes.'), noAI('No AI used · said with the verbs of its routes, each cited'), ROWS([['Adds, lists, updates and deletes assets', 'POST, GET, PUT, DELETE /assets · 31 routes', '', noop], ['Creates, shares and lists albums', '/albums · 14 routes', '', noop], ['Lists, updates and merges people', '/people · 9 routes', '', goDoes('feature')], ['Searches assets by metadata, content and place', '/search · 8 routes', '', noop], ['Creates and opens shared links', '/shared-links · 7 routes', '', noop]]), LINK('See all 14', noop)];
      }
    } else if (!loading && script && ['overview', 'does', 'about'].includes(screen)) {
      if (screen === 'overview') {
        label = 'small-script · Overview';
        CL = look === 'classic';
        const k = scContext(); CL = false;
        blocks = ON ? [...failNote(), Q('What is this?'), H([sg('small-script is one 21-line Python script that converts a CSV file of prices into another currency.', '1'), sg(' It asks an exchange-rate API for today’s rates once per run, and writes a new file beside the old one.', '2,3')], { fz: 'clamp(19px,5cqw,23px)' }), MAI('Written by AI from these facts · it has no manifest to quote', '3 sources'),
          SHOWS('What it shows: the script, who runs it, and the one outside service it calls. There is no Apps and services level: it runs as one process.', false), DIA(k),
          NOTICE('Nothing is kept between runs: every run calls the API, and a run without a network stops before it writes anything.'),
          HEAD('How it’s used'), ROWS([['Running it', 'python convert.py prices.csv EUR → prices_EUR.csv', '', goDoes('used')], ['What happens when you run it?', 'A scenario · 5 steps', '', goDoes('scenario')]]),
          TRUST('Everything here is proven from your code; the plain sentences are written by AI on top of it. Nothing couldn’t be resolved.')]
          : [...failNote(), Q('What is this?'), H('convert.py is one Python script of 21 lines. It reads a file, calls api.exchangerate.host and writes a file.'), noAI(FAILED ? undefined : 'No AI used · there is no manifest, so there is no purpose to quote'), SHOWS('What it shows: the script, who runs it, and the one outside service it calls. There is no Apps and services level: it runs as one process.', false), DIA(k), HEAD('How it’s used'), ROWS([['Running it', 'python convert.py <file> [currency]', '', goDoes('used')]]), TRUST(FAILED ? 'Everything here is proven from your code; the AI step failed, so nothing is written by AI.' : 'Everything here is proven from your code.')];
      } else if (screen === 'does' && sub === 'scenario') {
        label = 'small-script · Scenario';
        blocks = ON ? [...failNote(), Q('What happens when you run it?'), SHOWS('What it shows: five steps between you, the script, its two files and the API. Nothing runs in the background.', true), DIA(scriptSeq()), STEPS([['', [['1', 'You run it with a file and a currency; the currency defaults to USD.', 'line 4–5 of the entry point', noop], ['2', 'It reads every row of the file.', 'lines 7–9', noop], ['3', 'It asks the API for today’s rates against the file’s currency.', 'lines 11–13', noop], ['4', 'It converts each price and writes the row to a new file.', 'lines 15–19', noop], ['5', 'It prints how many rows it converted.', 'line 21', noop]]]]), NOTICE('The rates are fetched once and used for every row, so one run is consistent with itself; two runs on different days are not.')] : absent('What happens when you run it?', 'Running it, in How it’s used, still says what you give it, what you get back and what it touches, cited to its lines.');
      } else if (screen === 'does') {
        label = 'small-script · How it’s used › Running it';
        blocks = [...failNote(), Q('How is it used?'), H('small-script is used one way: you run it, with a file and a currency.'), PAR('Proven: it has an entry point and nothing else, so How it’s used has one face.'), TABS([['screens', 'Running it', 'convert.py']]),
          ENTRIES([['What you give it', 'python convert.py prices.csv EUR', 'A CSV file with name, price and currency columns, and the currency to convert to. Without the second argument, it converts to USD.', 'sys.argv[1], sys.argv[2] · convert.py:4–5'], ['What you get back', 'prices_EUR.csv', 'A new file beside the input, with each price converted, and a line: “Converted 12 rows”.', 'convert.py:17, :21'], ['What it touches', 'GET https://api.exchangerate.host/latest', 'The network, once per run; the input file, read; the output file, written over if it exists.', 'convert.py:12, :8, :16']]),
          ...(ON ? [MAI('The wording is written by AI; every input, output and line is proven')] : [noAI()]), LINK('Show how data moves', goMapL('dataflow'))];
      } else {
        label = 'small-script · About these docs';
        blocks = [Q('What do these docs rest on?'), H('All 21 lines of convert.py were read. It has no manifest, so its purpose is the AI’s reading of the code.'), ...(ON ? [MAI()] : [noAI()]),
          HEAD('Not drawn', 'the views the evidence does not support'), ROWS([['Apps and services', 'It runs as one process, so there are no containers to draw.', '·'], ['Inside a part', 'One file, and no components inside it.', '·'], ['Where it runs', 'No Compose file, Dockerfile or deployment file.', '·'], ['What it stores', 'No database and no tables. It reads and writes CSV files, which How data moves shows.', '·'], ['Features', 'One purpose is the whole script. A list of features would repeat the Overview.', '·'], ['The Review', ON ? 'The AI step found nothing an architect would point out at this size.' : 'Written by the AI step, which is off.', '·'], ['Screens, API, Command line, Library, Background', 'It has only an entry point, so How it’s used has one face: Running it.', '·']]),
          HEAD('How these docs were made'), ROWS([['This version', 'commit 493ef72 · archdoc 0.5.0', '·'], ['AI', ON ? 'Written with AI from the facts · about $0.01 · estimate' : FAILED ? 'The AI step failed; written from templates' : 'No AI used', '·']])];
      }
    }

    const r7 = { on: !!blocks, blocks: blocks || [], label };

    // ---------- the Map ----------
    let c4 = { on: false, sw: false, note: false, empty: false };
    const mapOK = screen === 'map' && !loading && !cmp && !(out.mpw && out.mpw.show);
    if (mapOK) {
      const lvC4 = ['context', 'containers', 'inside', 'deployment', 'dynamic'];
      CL = look === 'classic' && lvC4.includes(level);
      let d = null, shows = '', notice = '', empty = '', banner = '';
      if (script) {
        if (level === 'dataflow') { d = scFlow(); shows = 'What it shows: the data that moves through convert.py, from one file in to one file out, with the rates in between.'; notice = 'The script holds every row in memory before it writes, so a very large file would need to fit in memory.'; }
        else { CL = look === 'classic'; d = scContext(); shows = 'small-script is one Python script, run from a terminal; it calls one outside service. There is no Apps and services level: it runs as one process.'; notice = 'Nothing is kept between runs: every run calls the API.'; }
      } else if (level === 'context') { d = contextDia(); shows = 'What it shows: Immich, the two kinds of person who use it, and the three outside systems it calls.'; notice = 'Everything outside depends on how it is set up: OAuth, email and push notifications are each off until an admin configures them.'; }
      else if (level === 'containers') { d = containersDia(); shows = 'What it shows: Immich’s seven parts, who calls whom, and the three outside systems immich-server reaches. Every arrow is a call found in the code.'; notice = 'Three clients and one server: everything goes through immich-server, and the work it can’t finish in a request waits in redis.'; }
      else if (level === 'dynamic') {
        if (ON) { d = dynamicDia(); shows = 'What it shows: the scenario “Uploading a photo” on Apps and services. The numbers are its six steps; dashed arrows run later.'; notice = 'Steps 1 to 3 happen while the phone waits; 4 to 6 are queued. Only machine-learning and email are reached after the phone has its answer.'; banner = 'Scenario · Uploading a photo'; }
        else empty = 'The dynamic diagram draws a scenario, and scenarios are written by the AI step, which is ' + (FAILED ? 'failed on this update' : 'off') + '. A flow can still be shown on the map: How data moves.';
      } else if (level === 'inside' && part === 'immich-server' && ON) { d = insideDia(); shows = 'What it shows: immich-server’s 122 components in 11 areas. Shared platform, which every other area uses, is drawn once as a band, its arrows counted on it.'; notice = 'The arrows between areas are few because most calls go to Shared platform. That band is where a change would reach furthest.'; }
      else if (level === 'deployment') { d = deployDia(); shows = 'What it shows: the four containers of docker/docker-compose.yml on one Docker host, and the phones and browsers that reach it. Five other compose files describe development and tests.'; notice = 'One port, 2283, is all a phone or browser needs; the web app is served from the same container as the API.'; }
      else if (level === 'data' && ON) { d = erdDia(); shows = 'What it stores: 9 concepts over 45 of the 68 tables. The other 23 are settings, audit logs and sessions. Each concept opens onto its tables.'; notice = 'Asset is the centre: nearly every concept hangs off it, and Face links the photo library to people.'; }
      else if (level === 'lifecycle') { d = lifeDia(); shows = 'What it shows: the three values of AssetStatus, and every place in the code that assigns one.'; notice = ON ? 'Deleting is two steps when the trash is on, and files outlive their row: the asset-delete job removes them after the status says deleted.' : ''; }
      else if (level === 'dataflow') { d = dataflowDia(); shows = 'What it shows: what moves between the parts when a photo is uploaded. The numbers are the steps of the upload’s flow in What it does.'; notice = 'The file itself never reaches redis or machine-learning: redis only carries a job’s id, and machine-learning gets a preview.'; }
      if (d || empty) {
        c4 = { on: true, d: d || { nodes: [], edges: [], labels: [], bands: [], key: [], w: 10, h: 10 }, hasD: !!d, empty: !!empty, emptyT: empty, notice, hasNotice: !!notice && (ON || level === 'lifecycle' && ON), sw: !!d && (CL || look === 'archdoc') && (lvC4.includes(level) || script && level !== 'dataflow'), banner, hasBanner: !!banner, bannerBack: goDoes('scenario'), heads: d && d.heads || [], hasHeads: !!(d && d.heads), note: FAILED || PART, noteT: FAILED ? 'The AI step failed on this update: descriptions say “no description”, and the views it writes are absent.' : 'Partly read: immich-mobile wasn’t read this time, so its box is hatched.' };
        c4.looks = [['archdoc', 'archdoc'], ['classic', 'Classic C4']].map(([v, l]) => ({ l, on: () => self.S({ look: v }), bg: look === v ? 'var(--inv)' : 'var(--cv)', fg: look === v ? 'var(--invf)' : 'var(--ink)' }));
        c4.cv = CL ? (dark ? '#0F1A22' : '#FFFFFF') : 'var(--cv)';
        if (d) {
          const c4lvl = lvC4.includes(level) || (script && level !== 'dataflow');
          const lookT = look === 'classic' ? 'Classic C4 look' : 'archdoc look';
          const base = (script ? 'convert' : 'immich') + '-' + (level === 'inside' ? (part || 'part') : level);
          const mer = level === 'data' ? 'erDiagram' : level === 'lifecycle' ? 'stateDiagram' : c4lvl ? 'C4 syntax' : 'flowchart';
          const fmts = [
            ['SVG', '.svg', 'A picture that stays sharp. In the ' + lookT + ', with its key.', true],
            ['PNG', '.png', 'A picture for slides and documents. In the ' + lookT + ', with its key.', true],
            ['Mermaid', '.mmd', 'Text for a README or a wiki, as a Mermaid ' + mer + '. GitHub draws it in its own style.', true],
            ['Structurizr DSL', '.dsl', c4lvl ? 'This level as a Structurizr view. Structurizr draws it in its own style.' : 'Only for C4 levels. This diagram isn’t one.', c4lvl],
            ['C4-PlantUML', '.puml', c4lvl ? 'This level for PlantUML. It draws it in its own style.' : 'Only for C4 levels. This diagram isn’t one.', c4lvl]
          ];
          const exOpen = menu === 'export', doneT = self.g('exDone', '') || '';
          out.ex = { show: true, open: exOpen, bd: exOpen ? 'var(--inv)' : 'var(--ln)', scope: d.title || out.mp.sentence || '', done: !!doneT && !exOpen, doneT,
            toggle: () => self.S({ menu: exOpen ? '' : 'export', exDone: '' }),
            items: fmts.map(([l, ext, s, ok]) => ({ l, ext, s, fg: ok ? 'var(--ink)' : 'var(--fa)', cur: ok ? 'pointer' : 'default', pick: ok ? () => { self.S({ menu: '', exDone: base + ext }); clearTimeout(self._exT); self._exT = setTimeout(() => self.S({ exDone: '' }), 2600); } : noop })) };
        }
        if (!d) c4.sw = false;
        if (shows) out.mp = { ...out.mp, sentence: shows };
      }
      const zk = ['context', 'containers', 'inside'], lk = ['data', 'dataflow', 'deployment'];
      const onL = level === 'dynamic' ? 'containers' : level === 'lifecycle' || level === 'tables' ? 'data' : level;
      const paint = (it, on) => ({ ...it, bg: on ? 'var(--inv)' : it.bd !== undefined ? 'var(--cv)' : 'transparent', fg: on ? 'var(--invf)' : 'var(--inv)', tc: on ? 'var(--ln)' : 'var(--mu)', ...(it.bd !== undefined ? { bd: on ? 'var(--inv)' : 'var(--ln)' } : {}) });
      let zoom = (out.mp.zoom || []).map((it, i) => paint(it, zk[i] === onL));
      let lenses = (out.mp.lenses || []).map((it, i) => paint(it, lk[i] === onL));
      if (script) { zoom = zoom.slice(0, 1).map(z => ({ ...z, pick: goMapL('context') })); lenses = lenses.filter((l, i) => lk[i] === 'dataflow'); }
      out.mp = { ...out.mp, zoom, lenses, isGraph: out.mp.isGraph && !c4.on, isData: (out.mp.isData && !c4.on) || level === 'tables', flow: out.mp.flow && !(script), legend: c4.on ? (c4.hasD ? 'the key is on the diagram' : '') : out.mp.legend };
      if (level === 'tables') out.mp.isGraph = false;
    }
    CL = false;

    // ---------- the rail: what a selected box is part of ----------
    const RR = {
      'immich-server': { f: ['15 of the 17 features use it', [['Photo library', FEAT.photo[1], goDoes('allfeatures')], ['Uploads and sync', FEAT.upload[1], goDoes('allfeatures')], ['Face and people recognition', FEAT.faces[1], goDoes('feature')]]], s: [['What happens when you upload a photo?', '6 steps', goDoes('scenario')], ['What happens when you sign in with OAuth?', '4 steps', noop], ['What happens when an admin deletes a user?', '2 steps', noop]], p: [REVIEW[0], REVIEW[1]] },
      'machine-learning': { f: ['2 features use it', [['Face and people recognition', FEAT.faces[1], goDoes('feature')], ['Search and map', FEAT.search[1], goDoes('allfeatures')]]], s: [['What happens when you upload a photo?', 'step 5', goDoes('scenario')]], p: [REVIEW[5]] },
      database: { f: ['Every feature uses it', [['Photo library', FEAT.photo[1], goDoes('allfeatures')], ['Sharing with people', FEAT.share[1], goDoes('allfeatures')]]], s: [['What happens when you upload a photo?', 'steps 1 and 3', goDoes('scenario')], ['What happens when an admin deletes a user?', '2 steps', noop]], p: [REVIEW[1]] },
      redis: { f: ['1 feature owns it, 9 more queue jobs on it', [['Background processing', 'Jobs run after the request: metadata, thumbnails, faces, search.', goDoes('allfeatures')]]], s: [['What happens when you upload a photo?', 'steps 2 and 4', goDoes('scenario')]], p: [REVIEW[0], REVIEW[2]] },
    };
    const r0 = RR[sel];
    const rr = { on: !!r0 && ON && screen === 'map' && repo === 'immich' && rail === 'inspector', groups: [] };
    if (rr.on) rr.groups = [
      { h: r0.f[0], items: r0.f[1].map(([t, s, on]) => ({ t, s, hasS: true, on, hasK: false, k: '' })) },
      { h: 'Scenarios that pass through it', items: r0.s.map(([t, s, on]) => ({ t, s, hasS: true, on, hasK: false, k: '' })) },
      { h: r0.p.length + (r0.p.length === 1 ? ' review point' : ' review points') + ' about ' + sel, items: r0.p.map(p => ({ t: p[1], s: p[2], hasS: true, on: go('overview', { sub: 'review' }), hasK: true, k: p[0] === 'q' ? 'Question' : 'Observation' })) },
    ];

    // ---------- the review bar ----------
    const chip = (on, label, pick) => ({ label, pick, bg: on ? '#15201E' : '#FBFCFC', fg: on ? '#FBFCFC' : '#15201E', bd: on ? '#15201E' : '#C8CFCD' });
    const J = (l, s, o, r) => chip(screen === s && (o.sub || '') === (sub || '') && (o.level ? level === o.level : true) && repo === (r || 'immich'), l, () => self.goTo(s, { st: 'default', ...o, repo: r || 'immich' }));
    const rv7 = [
      { l: 'AI step', chips: [['on', 'On'], ['off', 'Off'], ['failed', 'Failed'], ['partial', 'Partial read']].map(([v, l]) => chip(v === aiRaw, l, () => self.S({ ai: v }))) },
      { l: 'Look', chips: [['archdoc', 'archdoc'], ['classic', 'Classic C4']].map(([v, l]) => chip(v === look, l, () => self.S({ look: v }))) },
      { l: 'Immich', chips: [J('Overview', 'overview', {}), J('Overview › Review', 'overview', { sub: 'review' }), J('Features', 'does', {}), J('Feature · Faces', 'does', { sub: 'feature' }), J('Scenarios', 'does', { sub: 'scenarios' }), J('Scenario · Upload', 'does', { sub: 'scenario' }), J('How it’s used', 'does', { sub: 'used' }), J('Map · outside world', 'map', { level: 'context' }), J('Map · apps and services', 'map', { level: 'containers' }), J('Map · inside immich-server', 'map', { level: 'inside', part: 'immich-server' }), J('Map · what it stores', 'map', { level: 'data' }), J('Map · an asset’s lifecycle', 'map', { level: 'lifecycle' }), J('Map · where it runs', 'map', { level: 'deployment' }), J('Map · dynamic', 'map', { level: 'dynamic' }), J('Map · how data moves', 'map', { level: 'dataflow' }), chip(screen === 'map' && sel === 'immich-server' && rail === 'inspector', 'Map · a box selected', () => self.goTo('map', { level: 'containers', sel: 'immich-server', rail: 'inspector', repo: 'immich' }))] },
      { l: 'The 21-line script', chips: [J('Overview', 'overview', {}, 'script'), J('Running it', 'does', { sub: 'used' }, 'script'), J('How data moves', 'map', { level: 'dataflow' }, 'script'), J('Scenario', 'does', { sub: 'scenario' }, 'script'), J('About these docs', 'about', {}, 'script')] },
    ];
    out.rv = { ...out.rv, r7: rv7 };

    out.r7 = r7; out.c4 = c4; out.rr = rr;
    if (r7.on) {
      out.is = { ...out.is, page: false, overview: false };
      if (out.is2) out.is2 = { ...out.is2, does: false, about: false };
      if (out.act) out.act = { ...out.act, show: false };
    }
    return out;
  };
})();
