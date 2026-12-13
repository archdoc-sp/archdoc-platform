// Sample content for "Features as processes": Immich's features as processes, the supporting entry
// points, three processes drawn whole, and the scenarios as examples of them. Invented for the drawing.
(function () {
  const P = window.PROC = {};

  // [id, name, line, starts [[icon, text]], ends in, steps, in the background, ways it fails, the chain's name
  //  before AI names it, where the chain ends before AI says, partial, drawn]
  const F = (id, l, s, starts, ends, n, bg, fails, raw, rawEnd, o = {}) => ({ id, l, s, starts, ends, n, bg, fails, raw, rawEnd, partial: false, drawn: false, ...o });
  P.features = [
    F('upload', 'Uploading and processing a photo', 'A photo or video arrives from a phone, the web or a terminal; the server keeps it, then works out what is in it.',
      [['person', 'The phone app’s backup'], ['person', 'The web app'], ['person', 'immich upload, in a terminal']],
      'In the timeline, searchable, its faces grouped', 17, 10, 3, 'POST /assets, and the 10 jobs it sets off', 'duplicate-detection, notify-album-update', { drawn: true }),
    F('albums', 'Albums and sharing', 'Create an album, share it with people or by a link, add photos, and delete it.',
      [['person', 'Someone on the web or the phone']],
      'An album its people see in Shared, and an email to each', 6, 1, 1, 'POST /albums, and 11 routes and 2 jobs', 'notify-album-invite', { drawn: true }),
    F('people', 'Naming and merging people', 'Faces found on upload become people; someone names, merges, hides or corrects them.',
      [['person', 'Someone on the People page'], ['after', 'Every upload, once its faces are found']],
      'Photos grouped under people with names', 7, 2, 0, 'PUT /people/:id, and 6 routes and 2 jobs', 'person-thumbnail'),
    F('search', 'Searching', 'By what is in a photo, by the text in it, by place, date or person, and on the map.',
      [['person', 'Someone in Search, or on the map']],
      'The photos that match', 5, 0, 0, 'POST /search/smart, and 7 routes', 'SearchRepository.searchSmart'),
    F('sync', 'Keeping a phone in step', 'The phone asks for what changed since it last looked, and the server streams it.',
      [['person', 'The phone app, when it opens or wakes']],
      'The phone’s timeline matches the server’s', 6, 0, 1, 'POST /sync/stream, and 3 routes', 'SyncRepository.getChanges'),
    F('links', 'Opening a shared link', 'Someone without an account opens a link and sees, downloads or adds to what it shares.',
      [['person', 'Anyone with the link']],
      'The shared photos, in their browser', 5, 0, 2, 'GET /shared-links/me, and 4 routes', 'AssetRepository.getByIds'),
    F('library', 'Importing from a folder', 'Photos in a folder on the server join the library where they are, without being moved.',
      [['outside', 'Something that puts files in the folder'], ['schedule', 'A scan every night'], ['person', 'An admin’s Scan']],
      'The folder’s photos in the timeline, processed like uploads', 5, 1, 1, 'library-scan, its watcher and 6 routes', 'metadata-extraction', { partial: true, drawn: true }),
    F('trash', 'Deleting, and the trash', 'Deleted photos wait in the trash; after 30 days, or when it is emptied, they leave the disk.',
      [['person', 'Someone deletes, restores or empties'], ['schedule', 'Every night, for what is 30 days old']],
      'The files gone from the disk and from every album', 6, 3, 0, 'DELETE /assets, and 3 routes and 2 jobs', 'asset-delete'),
    F('memories', 'Memories', 'Each night the server picks photos from this day in past years for the top of the timeline.',
      [['schedule', 'Every night, at 00:00']],
      '“On this day” at the top of the timeline', 4, 4, 0, 'memory-generation, a nightly job', 'MemoryRepository.create'),
    F('signin', 'Signing in', 'With a password, with an outside account through OAuth, or with an API key from a script.',
      [['person', 'Someone on the web or the phone'], ['person', 'A script, with an API key']],
      'A session on that device', 6, 0, 2, 'POST /auth/login, and 6 routes', 'SessionRepository.create'),
    F('users', 'Managing users', 'An admin creates, edits and deletes accounts; a deleted one goes for good seven days later.',
      [['person', 'An admin'], ['schedule', 'Every night, for accounts due to go']],
      'The account and all its photos removed', 7, 3, 1, 'POST /admin/users, and 5 routes and 1 job', 'user-delete'),
    F('settings', 'Settings and job queues', 'Admins change the server’s settings, and pause, resume or re-run each queue of background jobs.',
      [['person', 'An admin']],
      'Settings saved; a queue paused, resumed or re-run', 5, 1, 0, 'PUT /system-config, and 4 routes', 'JobRepository.pause'),
    F('backup', 'Backing up the database', 'Each night the server dumps the database to the backups folder and keeps the last 14.',
      [['schedule', 'Every night, at 02:00']],
      'A dump in the backups folder', 3, 3, 1, 'backup-database, a nightly job', 'DatabaseRepository.dump'),
    F('recover', 'Recovering the server from its terminal', 'Someone at the server resets the admin’s password, turns password login back on, or closes it for repair.',
      [['person', 'Someone at the server’s terminal']],
      'The admin can sign in again', 4, 0, 0, 'immich-admin, 6 commands', 'UserRepository.update')
  ];

  // Entry points that are no process of the people who use immich: [entry point, what it is, who uses it]
  P.supporting = [
    ['GET /server/ping', 'Health check', 'Docker’s healthcheck asks it every 30 s'],
    ['GET /server/version', 'Its version', 'Each client checks it matches the server'],
    [':8081/metrics', 'Metrics', 'For Prometheus, when telemetry is on'],
    ['GET /api/docs', 'The API’s description', 'The OpenAPI page, for developers'],
    ['npm run migrations:generate', 'Database migrations', 'A development tool'],
    ['make open-api', 'Generating the SDKs', 'A development tool']
  ];

  // ---- three processes, drawn whole ----
  // Item kinds: start, step, fork (with exits: fail, stop, side, link), par (lanes of steps), div (the answer is sent),
  // note (how the background fails), end. Data: w writes a table, r reads, f stores a file, q queues a job, m sends.
  // parts: the boxes on Apps and services it lights.
  P.rails = {
    upload: [
      { id: 'start', k: 'start', starts: [
        { id: 's-phone', sh: 'the phone app', ic: 'person', t: 'The phone app backs up a new photo', part: 'immich-mobile', parts: ['owner', 'mobile'], cite: 'mobile/lib/services/backup.service.dart:212' },
        { id: 's-web', sh: 'the web app', ic: 'person', t: 'Someone drops photos into the web app', part: 'immich-web', parts: ['owner', 'web'], cite: 'web/src/lib/utils/file-uploader.ts:88' },
        { id: 's-cli', sh: 'the command line', ic: 'person', t: 'immich upload, in a terminal', part: 'immich-cli', parts: ['owner', 'cli'], cite: 'cli/src/commands/asset.ts:41' }] },
      { id: 'u1', k: 'step', t: 'The server receives the file, with the device’s id for it and its checksum.', raw: 'POST /assets → AssetMediaController.uploadAsset', parts: ['server'], cite: 'server/src/controllers/asset-media.controller.ts:62' },
      { id: 'dup', k: 'fork', q: 'Is it already in the library?', how: 'The same checksum, for the same owner', raw: 'if (duplicateId) return { status: duplicate }', parts: ['server', 'db'], cite: 'server/src/services/asset-media.service.ts:141', go: 'No',
        exits: [{ id: 'dup-y', sh: 'a duplicate', l: 'Yes', k: 'fail', t: 'Ends: the answer is “duplicate”, with the id of the photo already there. Nothing is written.', raw: '200 { status: "duplicate", id }', parts: ['server'], cite: 'server/src/services/asset-media.service.ts:148' }] },
      { id: 'quota', k: 'fork', q: 'Is there room in the owner’s quota?', how: 'What they use, against their quota if they have one', raw: 'if (quotaUsage + size > quotaSize) throw', parts: ['server', 'db'], cite: 'server/src/services/asset-media.service.ts:96', go: 'Yes',
        exits: [{ id: 'quota-n', sh: 'over quota', l: 'No', k: 'fail', t: 'Ends: refused as over quota. The file received is deleted.', raw: '400 Quota has been exceeded', parts: ['server'], cite: 'server/src/services/asset-media.service.ts:101' }] },
      { id: 'u3', k: 'step', t: 'Saves the file in the owner’s upload folder.', raw: 'StorageCore.getFolderLocation(upload)', data: [['f', 'upload/<owner>/']], parts: ['server'], cite: 'server/src/cores/storage.core.ts:74' },
      { id: 'u4', k: 'step', t: 'Writes the photo, its file and what the device said about it.', raw: 'AssetRepository.create', data: [['w', 'assets'], ['w', 'asset_files'], ['w', 'asset_exif']], parts: ['server', 'db'], cite: 'server/src/services/asset-media.service.ts:402' },
      { id: 'album', k: 'fork', q: 'Was it sent into an album or a shared link?', how: 'An album’s id, or a shared link’s key, came with it', raw: 'if (dto.albumId || auth.sharedLink)', parts: ['server'], cite: 'server/src/services/asset-media.service.ts:183', go: 'No',
        exits: [{ id: 'album-y', l: 'Yes', k: 'side', t: 'Adds it there, and queues a note to the album’s people.', raw: 'AlbumRepository.addAssetIds', data: [['w', 'album_assets'], ['q', 'notify-album-update']], parts: ['server', 'db', 'redis'], cite: 'server/src/services/asset-media.service.ts:187' }] },
      { id: 'u6', k: 'step', t: 'Adds the file’s size to what the owner uses.', raw: 'UserRepository.updateUsage', data: [['w', 'users']], parts: ['server', 'db'], cite: 'server/src/services/asset-media.service.ts:419' },
      { id: 'u7', k: 'step', t: 'Queues metadata extraction.', raw: 'JobRepository.queue(metadata-extraction)', data: [['q', 'metadata-extraction']], parts: ['server', 'redis'], cite: 'server/src/services/asset-media.service.ts:424' },
      { id: 'u8', k: 'step', t: 'Answers with the photo’s id. It shows in the timeline, its preview still to come.', raw: '201 { id, status: "created" }', parts: ['server'], cite: 'server/src/controllers/asset-media.controller.ts:79' },
      { id: 'div', k: 'div', t: 'The answer is sent. The rest runs in the background, in immich-server’s workers, each job queuing the next.' },
      { id: 'b1', k: 'step', later: true, t: 'Reads the date, the camera and the place from the file.', raw: 'metadata-extraction → MetadataService.handleMetadataExtraction', data: [['r', 'the file'], ['r', 'geodata_places'], ['w', 'asset_exif'], ['q', 'storage-template-migration']], parts: ['server', 'db', 'redis'], cite: 'server/src/services/metadata.service.ts:211' },
      { id: 'b2', k: 'step', later: true, t: 'Moves the file to where the storage template puts it.', raw: 'storage-template-migration', data: [['r', 'system_config'], ['f', 'library/<owner>/<year>/…'], ['w', 'assets'], ['q', 'thumbnail-generation']], parts: ['server', 'db', 'redis'], cite: 'server/src/services/storage-template.service.ts:132' },
      { id: 'b3', k: 'step', later: true, t: 'Makes its preview and its thumbnail.', raw: 'thumbnail-generation → MediaService.handleGenerateThumbnails', data: [['f', 'thumbs/<owner>/…'], ['w', 'asset_files'], ['q', '4 jobs']], parts: ['server', 'db', 'redis'], cite: 'server/src/services/media.service.ts:188' },
      { id: 'par', k: 'par', t: 'Then four jobs, side by side', lanes: [
        { l: 'Faces', items: [
          { id: 'f1', t: 'machine-learning finds the faces in the preview.', raw: 'face-detection', data: [['w', 'asset_faces'], ['q', 'facial-recognition']], parts: ['server', 'ml', 'db'], cite: 'server/src/services/person.service.ts:276' },
          { id: 'f2', t: 'Each face joins a person, or waits for more like it.', raw: 'facial-recognition', data: [['r', 'face_search'], ['w', 'person']], parts: ['server', 'db'], cite: 'server/src/services/person.service.ts:402' }] },
        { l: 'Video', cond: 'Videos only', items: [
          { id: 'v1', t: 'Encodes it to play in any browser.', raw: 'video-conversion', data: [['f', 'encoded-video/<owner>/…']], parts: ['server'], cite: 'server/src/services/media.service.ts:301' }] },
        { l: 'Text', items: [
          { id: 't1', t: 'machine-learning reads any text in it.', raw: 'ocr', data: [['w', 'asset_ocr']], parts: ['server', 'ml', 'db'], cite: 'server/src/services/ocr.service.ts:22' }] },
        { l: 'Search', items: [
          { id: 's1', t: 'machine-learning makes the vector smart search compares.', raw: 'smart-search', data: [['w', 'smart_search'], ['q', 'duplicate-detection']], parts: ['server', 'ml', 'db'], cite: 'server/src/services/smart-info.service.ts:96' },
          { id: 's2', t: 'Looks for photos that are nearly the same.', raw: 'duplicate-detection', data: [['r', 'smart_search'], ['w', 'asset_job_status']], parts: ['server', 'db'], cite: 'server/src/services/duplicate.service.ts:71' }] }] },
      { id: 'n1', k: 'step', later: true, cond: 'If it went into an album', t: 'A minute after the last photo added, emails the album’s people.', raw: 'notify-album-update → NotificationService.handleAlbumUpdate', data: [['m', 'an email']], parts: ['server', 'db'], cite: 'server/src/services/notification.service.ts:233' },
      { id: 'jobfail', sh: 'a background job', k: 'note', t: 'A job that fails is retried, then left failed in Jobs, where an admin can run it again. The photo stays, without what that job adds.', raw: 'attempts: 3, then status failed', cite: 'server/src/services/job.service.ts:214' },
      { id: 'end', k: 'end', t: 'The photo is in the timeline, searchable by what is in it, its faces grouped into people.' }
    ],
    albums: [
      { id: 'start', k: 'start', starts: [
        { id: 'a-s', sh: 'the web', ic: 'person', t: 'Someone on the web or the phone', part: 'immich-web · immich-mobile', parts: ['owner', 'web', 'mobile'], cite: 'web/src/routes/(user)/albums/+page.svelte:31' }] },
      { id: 'A1', k: 'step', t: 'Creates the album, with a name and, if chosen, photos.', raw: 'POST /albums → AlbumService.create', data: [['w', 'albums'], ['w', 'album_assets']], parts: ['server', 'db'], cite: 'server/src/services/album.service.ts:121' },
      { id: 'share', k: 'fork', q: 'Is it shared, and how?', how: 'With people who have an account, or by a link', raw: 'PUT /albums/:id/users · POST /shared-links', parts: ['server'], cite: 'server/src/controllers/album.controller.ts:88', go: 'Not yet',
        exits: [
          { id: 'a-ppl', l: 'With people', k: 'side', t: 'Adds them as viewers or editors, and queues an invitation to each.', raw: 'AlbumService.addUsers', data: [['w', 'album_users'], ['q', 'notify-album-invite']], parts: ['server', 'db', 'redis'], cite: 'server/src/services/album.service.ts:212' },
          { id: 'a-link', l: 'By a link', k: 'link', to: 'links', t: 'Makes a link, with a password and an expiry if wanted. Anyone with it can open the album.', raw: 'SharedLinkService.create', data: [['w', 'shared_links']], parts: ['server', 'db'], cite: 'server/src/services/shared-link.service.ts:88' }] },
      { id: 'access', k: 'fork', q: 'Can the person adding see the photo, and edit the album?', how: 'Owner or editor of the album; owner of the photo or shared it', raw: 'requireAccess(album.addAsset, asset.share)', parts: ['server', 'db'], cite: 'server/src/repositories/access.repository.ts:154', go: 'Yes',
        exits: [{ id: 'a-deny', sh: 'no access', l: 'No', k: 'fail', t: 'Ends: refused, with “no access”. Nothing is added.', raw: '400 Not found or no album.addAsset access', parts: ['server'], cite: 'server/src/utils/access.ts:62' }] },
      { id: 'A2', k: 'step', t: 'People in it add photos, comment and like.', raw: 'PUT /albums/:id/assets · POST /activities', data: [['w', 'album_assets'], ['w', 'activity'], ['q', 'notify-album-update']], parts: ['server', 'db', 'redis'], cite: 'server/src/services/album.service.ts:263' },
      { id: 'A3', k: 'step', t: 'Its owner can delete it. Its photos stay in their owners’ timelines.', raw: 'DELETE /albums/:id', data: [['w', 'albums'], ['w', 'album_assets']], parts: ['server', 'db'], cite: 'server/src/services/album.service.ts:301' },
      { id: 'div', k: 'div', t: 'The emails go out from the queue, from immich-server’s workers.' },
      { id: 'A4', k: 'step', later: true, t: 'Emails each person invited; and the album’s people about new photos, a minute after the last.', raw: 'notify-album-invite · notify-album-update', data: [['m', 'emails']], parts: ['server', 'db'], cite: 'server/src/services/notification.service.ts:198' },
      { id: 'end', k: 'end', t: 'An album its people see in Shared, with an email to each.' }
    ],
    library: [
      { id: 'start', k: 'start', starts: [
        { id: 'l-out', sh: 'the NAS, outside what archdoc read', ic: 'outside', out: true, t: 'Something puts files in the folder: a NAS, Syncthing, a camera’s upload', part: 'Not read by archdoc', parts: ['out'] },
        { id: 'l-night', sh: 'the nightly scan', ic: 'schedule', t: 'A scan every night, at 00:00', part: 'immich-server', parts: ['server'], cite: 'server/src/services/library.service.ts:58' },
        { id: 'l-admin', sh: 'an admin’s Scan', ic: 'person', t: 'An admin presses Scan', part: 'immich-web', parts: ['owner', 'web'], cite: 'server/src/controllers/library.controller.ts:71' }] },
      { id: 'read', k: 'fork', q: 'Can the server read the folder?', how: 'It exists, inside the server’s container, and is readable', raw: 'if (!(await storage.checkFileExists(path, R_OK)))', parts: ['server'], cite: 'server/src/services/library.service.ts:398', go: 'Yes',
        exits: [{ id: 'l-err', sh: 'an unreadable folder', l: 'No', k: 'fail', t: 'Ends: the scan stops, and Libraries shows admins why.', raw: 'ImportPath not readable', parts: ['server'], cite: 'server/src/services/library.service.ts:401' }] },
      { id: 'L1', k: 'step', t: 'Lists the files in the library’s folders.', raw: 'library-sync-files → LibraryService.handleQueueSyncFiles', data: [['r', 'the folders'], ['r', 'libraries']], parts: ['server', 'db'], cite: 'server/src/services/library.service.ts:412' },
      { id: 'match', k: 'fork', q: 'Does each file match the library’s patterns?', how: 'A type immich reads, and no exclusion such as **/@eaDir/**', raw: 'picomatch(exclusionPatterns)', parts: ['server'], cite: 'server/src/services/library.service.ts:436', go: 'Yes',
        exits: [{ id: 'l-ign', l: 'No', k: 'stop', t: 'Left alone: not imported, and not an error.', raw: 'skipped', parts: ['server'], cite: 'server/src/services/library.service.ts:441' }] },
      { id: 'L2', k: 'step', t: 'Writes a photo for each new file, pointing at it where it is: never moved, never copied.', raw: 'AssetRepository.createAll({ isExternal: true })', data: [['w', 'assets'], ['w', 'asset_files']], parts: ['server', 'db'], cite: 'server/src/services/library.service.ts:268' },
      { id: 'gone', k: 'fork', q: 'Has a file it knew gone missing?', how: 'In the library, and no longer in the folder', raw: 'if (!stat) markOffline', parts: ['server', 'db'], cite: 'server/src/services/library.service.ts:326', go: 'No',
        exits: [{ id: 'l-off', l: 'Yes', k: 'side', t: 'Marks its photo offline. It comes back if the file does.', raw: 'AssetRepository.updateAll({ isOffline: true })', data: [['w', 'assets']], parts: ['server', 'db'], cite: 'server/src/services/library.service.ts:331' }] },
      { id: 'L3', k: 'step', t: 'Queues metadata extraction for each new photo.', raw: 'JobRepository.queueAll(metadata-extraction)', data: [['q', 'metadata-extraction']], parts: ['server', 'redis'], cite: 'server/src/services/library.service.ts:290' },
      { id: 'div', k: 'div', t: 'The scan is done. Each new photo now takes the background half of uploading.' },
      { id: 'L4', k: 'step', later: true, link: 'upload', t: 'Its date and place, preview, faces, video, text and search, as for an upload, except that the file is never moved.', raw: 'metadata-extraction and the jobs after it', data: [['q', 'metadata-extraction']], parts: ['server', 'ml', 'db', 'redis'], cite: 'server/src/services/metadata.service.ts:211' },
      { id: 'end', k: 'end', t: 'The folder’s photos are in the owner’s timeline, processed like uploads, left where they are.' }
    ]
  };

  // What each sets off in the background: [the job, what it does]
  P.sets = {
    upload: [['metadata-extraction', 'date, camera and place'], ['storage-template-migration', 'the file to its place'], ['thumbnail-generation', 'preview and thumbnail'], ['face-detection → facial-recognition', 'faces, then people'], ['video-conversion', 'videos only'], ['ocr', 'any text in it'], ['smart-search → duplicate-detection', 'search, then near-duplicates'], ['notify-album-update', 'an email, if it went into an album']],
    albums: [['notify-album-invite', 'an email to each person invited'], ['notify-album-update', 'an email about new photos']],
    library: [['library-sync-files', 'lists the folders'], ['metadata-extraction', 'and every job after it, as for an upload']]
  };

  // ---- the scenarios: examples, each of one feature ----
  // steps: [what happens, the rail items it covers, the parts it lights, in the background]
  const S = (id, f, l, moment, path, steps, ends, o = {}) => ({ id, f, l, moment, path, steps: (steps || []).map(([t, ids, parts, later]) => ({ t, ids, parts, later: !!later })), ends, drawn: !!steps, ...o });
  P.scenarios = [
    S('maya', 'upload', 'Maya backs up a photo from her phone', 'Saturday, 18:40, at a café in Lisbon. Backup is on, and the photo goes into “Lisbon”, an album she shares with Tom.',
      ['s-phone', 'u1', 'dup', 'quota', 'u3', 'u4', 'album', 'album-y', 'u6', 'u7', 'u8', 'div', 'b1', 'b2', 'b3', 'par', 'f1', 'f2', 't1', 's1', 's2', 'n1', 'end'], [
        ['Maya’s phone sees the new photo and sends it, with its checksum, as part of her backup.', ['s-phone', 'u1'], ['owner', 'mobile', 'server']],
        ['The server checks: Maya has no photo with that checksum, and she has used 31 of her 100 GB.', ['dup', 'quota'], ['server', 'db']],
        ['It saves the file in Maya’s upload folder and writes the photo’s records.', ['u3', 'u4'], ['server', 'db']],
        ['The phone sent it into “Lisbon”, so it is added there, and a note to Tom is queued.', ['album', 'album-y'], ['server', 'db', 'redis']],
        ['It adds 4.2 MB to what Maya uses, queues metadata extraction and answers. The photo is in her timeline, its preview still coming.', ['u6', 'u7', 'u8'], ['server', 'redis', 'mobile']],
        ['In the background, the file says when, with which phone, and where: Lisbon, Portugal.', ['b1'], ['server', 'db', 'redis'], 1],
        ['The file moves to Maya/2026/2026-11-21/, and its preview and thumbnail are made.', ['b2', 'b3'], ['server', 'db', 'redis'], 1],
        ['machine-learning finds two faces, and they join Maya and Tom, people already named.', ['par', 'f1', 'f2'], ['server', 'ml', 'db'], 1],
        ['It finds no text, makes the search vector, and no photo nearly the same.', ['t1', 's1', 's2'], ['server', 'ml', 'db'], 1],
        ['A minute later Tom gets an email: Maya added a photo to “Lisbon”.', ['n1', 'end'], ['server', 'db'], 1]],
      'In Maya’s timeline, found by “harbour”, under Maya and Tom in People.', { skips: 'video encoding: it’s a photo' }),
    S('tom', 'upload', 'Tom uploads a folder, and one photo is already there', 'Monday morning, from his laptop: 42 photos from the same trip. His phone backed one of them up on Saturday.',
      ['s-cli', 'u1', 'dup', 'dup-y'], [
        ['Tom runs immich upload ~/Pictures/Lisbon. It sends the 42 photos one by one, each with its checksum.', ['s-cli', 'u1'], ['owner', 'cli', 'server']],
        ['For IMG_2231.jpg the server finds the same checksum: Tom’s phone backed it up on Saturday.', ['dup'], ['server', 'db']],
        ['It answers “duplicate” with that photo’s id, and writes nothing. immich counts one duplicate and goes on.', ['dup-y'], ['server', 'cli']]],
      'This photo ends at the duplicate. The other 41 each take the usual path.', { endsEarly: true }),
    S('share', 'albums', 'Ana shares “Lisbon” with Tom', 'Sunday evening, on the web: an album of 60 photos from the trip, shared so that Tom can add his own.',
      ['a-s', 'A1', 'share', 'a-ppl', 'access', 'A2', 'div', 'A4', 'end'], [
        ['Ana makes “Lisbon” on the web, with 60 photos from the trip.', ['a-s', 'A1'], ['owner', 'web', 'server', 'db']],
        ['She adds Tom as an editor, and an invitation to him is queued.', ['share', 'a-ppl'], ['server', 'db', 'redis']],
        ['Tom gets the email, and “Lisbon” appears in his Shared.', ['A4'], ['server', 'db'], 1],
        ['On Monday he adds 14 of his own from his phone. Ana gets one email about them, a minute after the last.', ['access', 'A2', 'end'], ['mobile', 'server', 'db', 'redis']]],
      'An album of 74 photos that Ana and Tom both add to.', { skips: 'the link, and deleting it' }),
    S('nas', 'library', 'Last night’s photos arrive from the NAS', 'Sunday, 00:00. During the evening, Ines’s NAS copied 12 photos into /mnt/photos; the nightly scan finds them.',
      ['l-out', 'l-night', 'read', 'L1', 'match', 'L2', 'gone', 'L3', 'div', 'L4', 'end'], [
        ['During the evening, Ines’s NAS copies 12 photos into /mnt/photos. archdoc didn’t read the NAS: this step is the start the code can’t show.', ['l-out'], ['out']],
        ['At 00:00 the nightly scan reads the folder: 12 new files, all photos, none excluded.', ['l-night', 'read', 'L1', 'match'], ['server', 'db']],
        ['It writes 12 photos that point at the files where they are, and queues their metadata.', ['L2', 'gone', 'L3'], ['server', 'db', 'redis']],
        ['By 00:06 each has its date, preview, faces and search vector, as an upload would.', ['L4', 'end'], ['server', 'ml', 'db'], 1]],
      'Twelve photos in Ines’s timeline, still in /mnt/photos.', { partial: true, skips: 'marking a missing file offline: none is' }),
    S('oauth', 'signin', 'Chen signs in with the company’s Google account', 'Tuesday, at work, on the web: immich is set up to sign in through OAuth.', [], null, ''),
    S('deluser', 'users', 'Ana deletes Ben’s account', 'Ben has left Acme Labs. His account goes at once; his photos seven days later.', [], null, '')
  ];
})();
