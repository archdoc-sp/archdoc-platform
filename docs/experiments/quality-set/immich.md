Draft — correct it, then change this line to "Checked". The least certain of the three: known only from
Immich's code and the design's sample.

# Immich

## Features

### Uploading and processing a photo
- **Starts with**: the phone app's backup, the web app, or `immich upload` in a terminal
- **Ends with**: the photo in the timeline, searchable, its faces grouped
- **Fails when**: it is already in the library; the owner is over quota

### Albums and sharing
- **Starts with**: a person on the web or the phone
- **Ends with**: an album its people see in Shared; an email to each

### Naming and merging people
- **Starts with**: a person on the People page; uploads finding faces
- **Ends with**: photos grouped under people with names

### Searching
- **Starts with**: a person in Search, or on the map
- **Ends with**: the photos that match — by what is in them, text, place, date or person

### Keeping a phone in step
- **Starts with**: the phone app opening or waking
- **Ends with**: the phone's timeline matching the server's

### Opening a shared link
- **Starts with**: anyone with the link
- **Ends with**: the shared photos in their browser

### Importing from a folder (external library)
- **Starts with**: a nightly scan, or an admin's Scan
- **Ends with**: the folder's photos in the timeline, left where they are

### Deleting, and the trash
- **Starts with**: a person deleting; every night for what is 30 days old
- **Ends with**: the files gone from the disk and from every album

### Memories
- **Starts with**: a schedule, every night
- **Ends with**: "On this day" at the top of the timeline

### Signing in
- **Starts with**: a password, an outside account (OAuth), or an API key
- **Ends with**: a session on that device

### Managing users
- **Starts with**: an admin
- **Ends with**: an account created; a deleted one gone for good seven days later

### Settings and job queues
- **Starts with**: an admin
- **Ends with**: settings saved; a queue paused, resumed or re-run

### Backing up the database
- **Starts with**: a schedule, every night
- **Ends with**: a dump in the backups folder

## Scenarios

1. **Maya backs up a photo from her phone** — Uploading. It is saved, processed in the background, and
   shows in her timeline with her face found.
2. **Tom uploads a photo that is already there** — Uploading. The server sees the same file and keeps
   nothing new.
3. **Ana shares an album with Tom** — Albums and sharing. Tom gets an email and finds it in Shared.
4. **Photos arrive overnight from a NAS** — Importing from a folder. The nightly scan finds them and
   they are processed like uploads.

## Not a feature

- the server's ping and version
- metrics
- the API's description
- the developer scripts that generate migrations and the API client
