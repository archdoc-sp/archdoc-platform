"""Systems as slices: entry points chosen by hand (the model's part), members traced from the facts."""
import json, re, sys, collections
m = json.load(open(sys.argv[1]))
CONCEPT = {}
for g, ts in {
 "Assets": "asset asset_file asset_exif asset_metadata asset_audio asset_video asset_keyframe asset_edit asset_job_status stack move_history",
 "Albums": "album album_asset album_user", "People": "person person_group asset_face face_search cluster_group cluster_group_request",
 "Search": "smart_search ocr_search asset_ocr geodata_places naturalearth_countries", "Sharing": "shared_link shared_link_asset partner activity",
 "Memories": "memory memory_asset", "Tags": "tag tag_asset tag_closure", "Users": "user user_metadata session session_sync_checkpoint api_key notification",
 "Libraries": "library", "Workflows": "workflow workflow_step workflow_log plugin plugin_method", "Video": "video_stream_session video_stream_segment video_stream_variant",
 "System": "system_metadata version_history integrity_report"}.items():
    for t in ts.split(): CONCEPT[t] = g
SYSTEMS = {
 "Upload and processing": dict(http=[r"^POST /api/assets$", r"/api/assets/bulk-upload-check", r" /api/duplicates"], job=[r"^(AssetExtractMetadata|SidecarCheck|SidecarQueueAll|SidecarWrite|StorageTemplateMigrationSingle|AssetGenerateThumbnails|AssetEncodeVideo|AssetDetectDuplicates)"], page=[r"^/utilities/duplicates"], command=[r"^upload$"]),
 "Browsing and editing": dict(http=[r" /api/(timeline|map|view|download|stacks|asset-files)", r"^(GET|PUT|POST) /api/assets/(?!bulk-upload-check|jobs)", r"^(PUT|PATCH) /api/assets$", r"^GET /api/assets$", r"^(DELETE|PATCH) /api/assets/"], job=[r"^(AssetEditThumbnailGeneration|HlsSessionCleanup)$"], page=[r"^/(photos|favorites|archive|recently-added|folders|map|locked|utilities)", r"^/$"]),
 "Search": dict(http=[r" /api/search"], job=[r"^(SmartSearch|Ocr)"], page=[r"^/(search|explore|places)"]),
 "People and faces": dict(http=[r" /api/(people|faces|cluster-groups)"], job=[r"^(AssetDetectFaces|FacialRecognition|PersonGenerateThumbnail|PersonCleanup)"], page=[r"^/people"]),
 "Albums and sharing": dict(http=[r" /api/(albums|shared-links|partners|activities)"], job=[r"^NotifyAlbum"], page=[r"^/(albums|sharing|shared-links|s/|share/|partners)"]),
 "Tags and memories": dict(http=[r" /api/(tags|memories)"], job=[r"^(MemoryGenerate|MemoryCleanup|TagCleanup)$"], page=[r"^/(tags|memory)"]),
 "Trash and deletion": dict(http=[r" /api/trash", r"^DELETE /api/assets$"], job=[r"^(AssetDelete|AssetDeleteCheck|AssetEmptyTrash|FileDelete)$"], page=[r"^/trash"]),
 "External libraries": dict(http=[r" /api/libraries"], job=[r"^Library"], page=[r"^/admin/library-management"]),
 "Workflows and plugins": dict(http=[r" /api/(workflows|plugins)"], job=[r"^WorkflowAssetTrigger$"], page=[r"^/workflows"]),
 "Sign-in and access": dict(http=[r" /api/(auth|oauth|api-keys|sessions)"], job=[r"^SessionCleanup$"], page=[r"^/auth"], command=[r"^(login|logout|enable-oauth-login|disable-oauth-login|enable-password-login|disable-password-login)$"]),
 "Your account": dict(http=[r" /api/users"], job=[r"^UserSyncUsage$"], page=[r"^/user-settings", r"^/buy"]),
 "Notifications and email": dict(http=[r" /api/notifications", r" /api/admin/notifications"], job=[r"^(SendMail|NotifyUserSignup|NotificationsCleanup)$"], page=[]),
 "Administration": dict(http=[r" /api/admin", r" /api/(queues|jobs|system-config|system-metadata|server)", r"POST /api/assets/jobs"], job=[r"^(UserDelete|UserDeleteCheck)$", r"QueueAll$"], page=[r"^/admin"], command=[r"^(grant-admin|revoke-admin|list-users|reset-admin-password|server-info)$"]),
 "Server upkeep": dict(http=[r" /api/admin/maintenance", r" /api/admin/database-backups"], job=[r"^(Integrity|DatabaseBackup|FileMigration|AssetFileMigration|PersonFileMigration|AuditTableCleanup|VersionCheck|StorageTemplateMigration$)"], page=[r"^/maintenance", r"^/admin/maintenance"], command=[r"^(enable-maintenance-mode|disable-maintenance-mode|change-media-location|schema-check|version)$"]),
 "Mobile sync": dict(http=[r" /api/sync"], job=[], page=[]),
}
flows = {f["entry"]: f for f in m["flows"]}
entries = m["entries"]
out = {}
for name, sel in SYSTEMS.items():
    picked = []
    for e in entries:
        k = e["kind"]; key = (e.get("method","") + " " + e.get("path","")) if k == "http" else e.get("path") or e.get("id")
        if k == "job": key = e["id"].split(" ", 1)[1] if " " in e["id"] else e["id"]
        if k == "command": key = e.get("path") or e["id"].split(" ")[-1]
        for rx in sel.get(k, []):
            if re.search(rx, key): picked.append((k, key, e["id"]))
    comps, tables, queued, steps = collections.Counter(), collections.Counter(), set(), 0
    for k, key, eid in picked:
        f = flows.get(eid)
        if not f: continue
        steps += len(f["steps"])
        for p in f["participants"]:
            if p["kind"] == "class" and p.get("component"): comps[p["component"].split("/")[-1]] += 1
            if p["kind"] == "table": tables[p["name"]] += 1
            if p["kind"] == "job": queued.add(p["name"])
    out[name] = dict(entries=collections.Counter(k for k, _, _ in picked), comps=comps, tables=tables, queued=queued, steps=steps)
    print(f"\n== {name}: entries {dict(out[name]['entries'])}, {steps} flow steps")
    print("  components:", ", ".join(sorted(comps)))
    print("  concepts:", dict(collections.Counter(CONCEPT.get(t, t) for t in tables)))
    print("  queues:", ", ".join(sorted(queued)))
# overlaps
print("\n== shared components (in 3+ systems)")
c = collections.Counter(x for s in out.values() for x in s["comps"])
print({k: v for k, v in c.most_common() if v >= 3})
def ekey(e):
    k = e["kind"]
    if k == "http": return e.get("method", "") + " " + e.get("path", "")
    if k == "job": return e["id"].split(" ", 1)[1]
    return e.get("path") or e["id"]
cov, tot, left = collections.Counter(), collections.Counter(), collections.defaultdict(list)
for e in entries:
    k = e["kind"]; tot[k] += 1
    if any(re.search(rx, ekey(e)) for sel in SYSTEMS.values() for rx in sel.get(k, [])): cov[k] += 1
    else: left[k].append(ekey(e))
print("\n== coverage", {k: f"{cov[k]}/{tot[k]}" for k in tot})
print("left:", dict(left))
COVERAGE = {"covered": cov, "total": tot, "left": left}
json.dump({"_coverage": COVERAGE, **{k: {"comps": sorted(v["comps"]), "concepts": sorted({CONCEPT.get(t, t) for t in v["tables"]}), "tables": sorted(v["tables"]), "entries": dict(v["entries"]), "queued": sorted(v["queued"])} for k, v in out.items()}}, open(sys.argv[2], "w"), indent=1)
