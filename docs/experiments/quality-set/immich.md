Draft — correct it, then change this line to "Checked". The least certain of the three: known only from
Immich's code, as checked out in `subjects/immich` (version 3).

# Immich

## Features

### Backing up and uploading photos and videos
- **Starts with**: the phone app's backup, the web app (drag and drop), or `immich upload` in a terminal
- **Ends with**: the file saved in the owner's library and counted against their quota. Then, in the
  background: its date, place and camera read; the file moved where the storage template says;
  thumbnails made and videos converted; it shows in the timeline. After that it becomes searchable by
  what is in it and by its text, its faces are found, it is checked for duplicates, and the owner's
  workflows run on it
- **Fails when**: the same file is already in the library — recognised by its checksum, nothing new is kept;
  the owner is over quota

### Keeping the phone in step
- **Starts with**: the phone app opening, or coming back to the front
- **Ends with**: the phone's copy matching the server's: new, changed and deleted photos, albums, people,
  memories, stacks and partners' photos, streamed since the phone last acknowledged

### Finding photos — the timeline, search, the map
- **Starts with**: a person scrolling the timeline, typing in Search, or on Explore, Places or the map
- **Ends with**: the photos that match — by what is in them (asked of the machine-learning service), their
  text, file name or description, place, date, camera, or person — opened full size, a video played, or
  downloaded one by one or as a zip

### Recognising people
- **Starts with**: faces found in each new photo; every night, new faces grouped; a person on the People
  page
- **Ends with**: photos grouped under people — named, merged, hidden, given a birthday. In a cluster group,
  people are recognised across the photos of everyone in the group

### Albums — create, share with people, like and comment
- **Starts with**: a person on the web or the phone
- **Ends with**: an album its people find under Sharing, as editors or viewers, with likes and comments.
  Each person invited is told in the app and by email; when photos are added, they get one email once the
  additions have stopped for five minutes. Emails go only to those who left them on, and only if the
  server can send email

### Shared links
- **Starts with**: an owner sharing an album or chosen photos as a link — with an expiry, a password, a
  custom address, and downloads or uploads allowed or not
- **Ends with**: anyone with the link sees them in a browser, with no account, and may add photos if allowed,
  until the link expires or is removed
- **Fails when**: the link has expired; the password is wrong

### Partner sharing
- **Starts with**: a person adding a partner in Sharing
- **Ends with**: the partner sees all their photos except archived and deleted ones, and where they were
  taken, and may show them in their own timeline

### Organising photos — favourites, archive, tags, stacks, edits, duplicates, the locked folder
- **Starts with**: a person selecting photos; Utilities, for duplicates and for fixing dates and places
- **Ends with**: photos marked favourite; archived out of the timeline; tagged (and the tag written to the
  sidecar file beside the photo); stacked; edited — cropped, rotated, mirrored — with new thumbnails made;
  among duplicates, one kept and the rest trashed; or moved to the locked folder, behind a PIN

### Deleting, and the trash
- **Starts with**: a person deleting photos, restoring them, or emptying the trash; every night, for what has
  been in the trash for 30 days
- **Ends with**: the photos in the trash until restored; then gone for good — out of every album and stack,
  their thumbnails and converted videos deleted, and the original file deleted from disk; the owner's
  usage lowered. With the trash turned off, deleted at once

### Importing from a folder (external libraries)
- **Starts with**: an admin creating a library from folders on the server, with patterns to leave out; then
  a scan — every night at midnight, an admin's *Scan*, or watching the folders as files change (off by
  default)
- **Ends with**: the folders' photos in the owner's timeline, processed like uploads but left where they are.
  Files that vanish go offline, into the trash; they come back if the file returns

### Memories
- **Starts with**: a schedule, every night
- **Ends with**: "On this day" memories for each person — photos from the same day in earlier years, shown
  that day at the top of the timeline

### Workflows
- **Starts with**: a person building a workflow — a trigger, then filters and actions from plugins, or a
  ready-made template; then a photo uploaded, its metadata read, or tagged
- **Ends with**: the workflow's steps run on that photo — for example filtered by place or file name, then
  tagged, archived, made a favourite, locked, added to albums, or sent to a webhook — with a log of each
  run

### Signing in
- **Starts with**: the first person setting up the server, who becomes its admin; afterwards a password, an
  outside account (OAuth, which can create the account on first sign-in), or an API key; a PIN for the
  locked folder
- **Ends with**: a session on that device, listed in the person's settings, where it can be locked, ended,
  or all ended at once
- **Fails when**: the password is wrong; password or OAuth sign-in is turned off; the OAuth account is
  unknown and creating accounts on sign-in is off

### Managing users
- **Starts with**: an admin in Administration › Users
- **Ends with**: an account created — with a quota and a storage label — and, if asked, a welcome email; a
  password reset; a deleted account that can be restored for 7 days, then is gone with all its files,
  checked every night

### Running the server — settings, job queues, maintenance
- **Starts with**: an admin in Administration; schedules — the database backed up every night at 2, the files
  checked at 3
- **Ends with**: settings saved and used at once by every worker; a queue paused, resumed, or run again on
  all photos or only those missing it; the last 14 database backups kept, downloadable, and one restorable
  in maintenance mode; a report of missing, untracked and altered files; the admin told when a backup
  fails or a new version of Immich is out

## Scenarios

1. **Maya backs up a photo from her phone** — Backing up and uploading. It is saved and shows in her
   timeline. A little later her face is found in it, and it turns up when she searches for "beach".
2. **Tom uploads a photo that is already there** — Backing up and uploading. The server recognises the same
   file by its checksum and keeps nothing new. With `immich upload`, the files are hashed first, and the
   ones already there are never sent.
3. **Ana shares an album with Tom** — Albums. Tom is told in the app and by email, finds the album under
   Sharing, and comments on a photo. When Ana adds ten more photos, Tom gets one email a few minutes
   later.
4. **Photos arrive overnight on a NAS** — Importing from a folder. The midnight scan finds them; they are
   processed like uploads and stay where they are. One that was deleted on the NAS goes offline, into the
   trash.
5. **Wedding guests get a link** — Shared links. Ana shares the wedding album as a link with a password that
   expires in a week. The guests view and download the photos without an account; after a week the link
   stops working.

## Not a feature

- the server's ping, version, features and public configuration, its custom CSS, and
  `/.well-known/immich`
- metrics
- the machine-learning service's `/predict` — a step inside uploading, searching and recognising people,
  not a feature of its own
- `immich login`, `immich logout` and `immich server-info` — the CLI's setup for `immich upload`
- the recovery commands run in the server's shell: reset the admin password, grant or revoke admin, list
  users, turn password or OAuth sign-in on or off, maintenance mode, move the media location, check the
  database schema
- the developer scripts that generate migrations and the API client
