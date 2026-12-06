# Data Model: Generic ZIM Archive Serving

No database, imported collection, accounts, or persistent reading state is introduced.
Titles, links, and assets remain in the archive. Readers are anonymous.

## Operator Configuration

Fields: source path, public/management listen addresses, Kiwix/native-helper binary
paths, serving threads, probe interval/deadline, and recovery backoff.
Helm additionally owns NFS location, image selection, and optional ingress settings.

Require one read-only mounted ZIM file. Reject malformed settings and contradictory
paths. Configuration changes require restart; do not fall back to another archive.
See [configuration contract](contracts/configuration-and-storage.md).

## Archive-File Fingerprint

Fields: configured locator, length, UUID bytes, checksum trailer where present, modification
metadata, and device/inode where meaningful. This identifies the archive file, not a
reader, title, producer, language, or main-entry name. UUID/length/stored checksum
identify the archive; stat fields also detect inconsistent opens and path replacement
during helper work. Device/inode alone do not reject restoration after an NFS remount.

Capture it on the first successful open per controller process. Reader-child restarts
and temporary storage failures retain it. Check it before and after reader startup
and every helper request. Controller-side source I/O is isolated in the helper.
Header/trailer checks do not establish whole-file integrity; the archive is immutable.
Every full restart, manual or automatic, discards this fingerprint, rereads the
environment, and opens the currently configured archive as a fresh bootstrap.

## Archive Session

Fields: fingerprint, main-entry status/path, private content prefix, instance generation,
Kiwix generation, helper status, lifecycle state, failure category, and last source probe.
Instance generation is an ephemeral token that binds fallback cursors to this session.

States: `preparing`, `ready`, `recovering`, `replacement-required`, `failed`, `stopping`.
Only `ready` permits content, fallback-list, and internal search requests. Missing/unusable main navigation
does not prevent readiness; it selects fallback. Archive metadata must still be readable.

```mermaid
stateDiagram-v2
    [*] --> preparing
    preparing --> ready: fingerprint and reader verified
    preparing --> recovering: temporary storage failure
    preparing --> failed: invalid config or archive
    ready --> recovering: access or child failure
    ready --> replacement_required: different archive detected
    recovering --> ready: same archive and reader restored
    recovering --> replacement_required: different archive detected
    replacement_required --> stopping: full restart or shutdown
    failed --> stopping: full restart or shutdown
    ready --> stopping: shutdown
    recovering --> stopping: shutdown
    stopping --> [*]
```

Mermaid uses `replacement_required`; the external state is `replacement-required`.
It is latched only for this controller instance. A new instance starts at `preparing`,
without any persisted fingerprint. A corrupt entry returns an explicit request error
but does not take down unrelated entries when continued reading is safe.

## Archived Entry

Fields remain ZIM-owned: exact path, available title, MIME type, content or redirect
target, and asset/section links. A book or article may span several entries.
Do not create producer-specific IDs or a persistent/richer catalog schema.

HTTP entry uniqueness uses the exact archive address. Encoded addresses must not be
double-decoded, cleaned as filesystem paths, or mapped to host files.

## Browsing Entry Point

Fields: mode (`archive-main` or `fallback`), resolved main path, and categorized main
failure where applicable. A usable main entry resolves within 16 hops to HTML/XHTML
with a successful bounded initial read. Later detected main read failure selects
fallback for subsequent root visits; archive-wide I/O failure instead withdraws readiness.
Fallback provides page/file links without replacing a working archive-authored UI.
The initial Gutenberg witness has a main-entry redirect to `Home`; this is test data,
not a default hard-coded route for other archives.

## Fallback Entry Page

Fields: instance generation, raw start/next indices, rows, and `hasMore`.
Each row contains exact native path, available title, resolved MIME type, and
optional categorized retrieval/redirect error. Go derives View/Download labels
from the shared HTTP MIME policy; native code does not duplicate that policy.

At most 50 rows and 200 scanned raw positions per invocation. New-namespace content
range excludes internal entries; legacy listing includes native user namespaces.
No payload reads or per-row size calculation, except bounded redirect resolution
to inspect the final MIME type. Unreadable rows are displayed as explicit errors,
not silently omitted or classified as successful downloads.

Cursor fields: protocol version, instance generation, and next raw index, encoded
for a root-query URL. Validate all fields and raw range using wide arithmetic;
never narrow an arbitrary index into a signed pagination offset.
No server-side cursor history or cookies. Browser Back supplies reverse navigation.
A stale cursor returns 409 with a link to start again; a malformed cursor returns 400.
An empty filtered page with more positions offers Next, not an archive-empty claim.

## Native Helper Operation

Operations: `probe` and `list`. Fields: source path, expected fingerprint when known,
and bounded raw-index window for `list`. Responses contain observed fingerprint,
main status for probes, page data for listing, and categorized failures.
Only one invocation may be running, with at most four waiting listing requests and
one coalesced pending periodic probe. Source probes have priority; listing requests
have a finite default 30-second deadline. Queue-full/blocked requests receive
503/Retry-After; a timed-out/stuck helper remains tracked until it exits.
The helper and Kiwix must agree with the current instance's fingerprint.
See [configuration/storage contract](contracts/configuration-and-storage.md).

## Internal Search Request and Result

Search uses the current Kiwix child, not the native helper. Capability state is
`unknown`, `available`, or `unavailable`, scoped to the current Kiwix generation.
A successful RSS response establishes availability even with zero matches;
the pinned search-unavailable response establishes no usable index. Other failures
are explicit request errors, not empty results or evidence that the index is absent.
Reset capability state when the child is restarted; retain no cross-restart search state.

Request fields: UTF-8 query, raw result offset, fixed page length, and current
archive/reader generation. Result fields: title, verified public entry URL,
optional plain-text snippet, returned row count, and optional estimated-total text.
Only accept results from the current ready archive/reader generation. Archive
identity comes from controller state, never reader-supplied book IDs or file paths.
Do not retain a searchable content copy or persistent query/result cache.
Bounds and native request parameters are in the
[configuration contract](contracts/configuration-and-storage.md).

## Operational Status

Sanitized state, failure category, and last probe time. Never expose source paths,
environment contents, or private Kiwix endpoints to readers.
There is no copy job, byte-progress counter, or progress-bar model.
