# Research: Generic ZIM Archive Serving

**Date**: 2026-12-05

## 1. Reuse Kiwix

**Decision**: Use Kiwix Serve 3.8.2 as a supervised native child. Pin:

`ghcr.io/kiwix/kiwix-serve@sha256:e478554a9920412eeb5ce1d73f24e4b28445ebed233187cdd03c623c32be46a5`

**Rationale**: It already serves ZIM content types, entry addresses, supporting assets,
archived redirects, and byte ranges. `-n` removes its reading toolbar; `-t 4` is a
reasonable household starting point. Discover the private archive content prefix
through its catalog rather than hard-coding filenames, metadata names, or Gutenberg.

**Alternatives considered**: Python-libzim plus a custom HTTP server duplicates
existing content serving. Direct C++ adds native application build work. Stock Kiwix
alone lacks the application's archive-readiness and replacement-fenced recovery rules.

**Sources**:
- https://github.com/kiwix/kiwix-tools/releases/tag/3.8.2
- https://kiwix-tools.readthedocs.io/en/latest/kiwix-serve.html
- https://github.com/kiwix/kiwix-tools/blob/main/src/server/kiwix-serve.cpp
- https://github.com/kiwix/libkiwix/blob/main/src/server/internalServer.cpp

**Local verification**: The exact image contains Kiwix 3.8.2, libkiwix 14.2.0, and
libzim 9.5.0, not the newest library releases listed by upstream research. Help
confirms `-n`, `-t`, `-r`, and single-file serving. The image has amd64/arm64 manifests.
Its startup script injects `--port=8080`; invoke the binary directly for standalone
`--help` or `--version`.

## 2. Actual archive

**Decision**: Use the supplied archive as a read-only acceptance witness, not as
the source of application constants.

**Rationale**: Fixed-header, directory, metadata, and one home-page cluster inspection
establish the actual shape without extracting the collection.

| Observation | Value |
|-------------|-------|
| Testing input | `C:\Users\karl_\Downloads\gutenberg_en_all_2025-11.zim` |
| Size | 221,251,590,584 bytes |
| ZIM format | 6.3 |
| Header UUID bytes | `a1e751b10b3720fb89916ed0968d900c` |
| Entries / clusters | 1,562,243 / 101,880 |
| Name / language | `gutenberg_en_all` / `eng` |
| Main entry | `W/mainPage`, redirect to `C/Home` |
| Home-page size | 96,590 bytes |
| Formats | HTML, CSS, JS, fonts, images, EPUB, PDF, audio, and others |

The home page uses relative resources and a root-relative `/favicon.ico`. Entry
names include spaces and punctuation. A temporary read-only Kiwix container served
`/content/archive/Home` (200, 96,590 bytes) and
`/content/archive/css/style.css` (200, 11,420 bytes). Its catalog advertised
`/content/archive`. A direct `/favicon.ico` returned 302 rather than directly serving
an archived asset. Observed idle memory was approximately 22 MiB, not a concurrency
benchmark. The temporary container was stopped and removed.

**Alternatives considered**: Full integrity scanning or extracting the archive is
unnecessary for planning and cannot substitute for implementation acceptance.

## 3. Generic browser routes

**Decision**: Expose archived content at the public origin root. Proxy every public
entry path to the discovered private Kiwix content prefix, preserving encoded paths
and query strings. Translate only private same-origin content-prefix redirects back
to public root-relative paths. Place operational routes on a separate port.

**Rationale**: Relative and root-relative archive links both resolve within the
selected archive without rewriting HTML or adding producer-specific logic. An entry
named `healthz`, `search`, or `content` does not collide with app management routes.
Root resolves a usable HTML main entry; otherwise it presents the fallback listing
in section 8, while known entries remain accessible.

**Alternatives considered**: Publishing only `/content/{name}` handles relative
links but not arbitrary root-relative archive links. Broad HTML/JS rewriting is
fragile. Exposing Kiwix's entire route table adds a library/search interface that
the user did not request.

**Implementation validation**: Verify spaces, Unicode, percent encodings, query
strings, relative/root-relative links, section links, redirects, MIME/range responses,
and CSP effects using original fixtures and the witness. The routing wrapper does
not exist yet and was not exercised by the direct Kiwix probe.

## 4. NFS rather than S3

**Decision**: Serve an operator/runtime-mounted read-only normal file path, normally
NFS. Drop S3 support entirely. No progress bar, because no copying workflow remains.

**Rationale**: NFS provides the seekable file interface libzim expects, with no
object upload, local staging, FUSE privileges, or custom range adapter. The operator
or Kubernetes owns mounting and access permissions. The application owns serving
and explicit archive-access errors.

**Alternatives considered**: Existing S3 objects and NFS-to-S3 bootstrap copying were
researched, then explicitly removed by the user. S3 would need extra upload integrity,
object identity, range-reading, cache, and filesystem-adapter work. Those dependencies
and mechanisms are not part of this design.

**Source**: https://github.com/openzim/libzim/blob/main/src/file_reader.cpp

NFS availability and kernel mount behavior remain operational dependencies. Hard
mounts may block syscalls rather than return prompt errors; soft mounts have data/
I/O reliability tradeoffs. Do not change cluster mount policy automatically or claim
that an HTTP timeout can cancel every blocked filesystem operation.

## 5. Instance-local fingerprints and fresh restarts

**Decision**: Capture a source fingerprint on the first successful open per controller
process using file length,
UUID bytes, checksum trailer where present, modification metadata, and device/inode where useful.
Retain it through reader-child restarts. Verify it before and after opening the reader;
mismatches latch `replacement-required` until a full application restart.
Every full restart, manual or automatic, rereads deployment environment variables
and opens the configured file afresh. No fingerprint is persisted.

**Rationale**: Kiwix opens one archive at startup, but blindly restarting a failed
child can adopt a replacement within a still-running controller. An instance-local
fingerprint prevents that without cross-restart state the user did not want.
Header/trailer reads are bounded file checks, not a full integrity scan or user identity.
The archive must remain immutable; no fingerprint probe protects against an
operator deliberately modifying arbitrary bytes in-place while preserving metadata.

Use the native helper in section 8 to probe stat/header/trailer and archive metadata
every 15 seconds. All controller-side source filesystem calls are inside that helper so blocked
stat/open/read calls cannot stall the Go controller.
At most one helper and one Kiwix child may exist. A deadline marks readiness false;
if kernel I/O prevents the helper from exiting, retain it rather than spawning an
unbounded stream of blocked helpers. Recovery backoff is 1 to 30 seconds. Source
checks and child HTTP probes are independent; cached reader content alone cannot
establish storage accessibility.

Liveness checks controller responsiveness, never archive health. Readiness checks
the archive, so ordinary storage failure does not cause avoidable container restarts.
Any actual controller restart intentionally starts a new archive session. This is
the approved bootstrap behavior, not persistent replacement fencing.

**Alternatives considered**: A persisted fingerprint conflicts with fresh bootstrap
and requires writable state. Removing within-instance checks could mix a new helper
archive with the reader's old open file. Both are rejected.

**Sources**:
- https://github.com/kiwix/kiwix-tools/blob/main/src/server/kiwix-serve.cpp
- https://github.com/openzim/libzim/blob/main/include/zim/archive.h
- https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/

## 6. Packaging and verification

**Decision**: One Go standard-library module and one container with Kiwix. Use a
multi-stage build, preserve upstream licenses/source-distribution obligations, run
non-root, drop capabilities, and mount archive read-only. No application FUSE or
SYS_ADMIN capability. Expose only the reader port through Service/Ingress.

**Rationale**: This avoids a bespoke ZIM stack while supporting the lifecycle and
routing guarantees Kiwix alone does not supply. The native helper adds only bounded
metadata/entry access through the existing library, not another content server.

**Alternatives considered**: A separate frontend, database, privileged storage sidecar,
or multiple services are not needed for four household readers.

**Execution gates, not unresolved design choices**: fixture/real-archive wrapper
compatibility, generic alternate content, redirect-loop behavior, same-archive recovery,
instance-local replacement detection, fresh restarts, downloads, fallback pages,
native static linking, actual NFS stall semantics, four-reader use, and Kubernetes.
No application implementation, real NFS test, or cluster deployment was performed
during planning. Each remains mandatory before claiming the corresponding capability.

## 7. Helm-owned NFS setup

**Decision**: Supply a Helm 3-compatible chart with `nfs.server`, `nfs.exportPath`,
and `archive.relativePath`. Mount the export read-only at `/archives` and derive
`ZIMWEB_ARCHIVE_PATH` from the relative filename.

**Rationale**: The user points deployment at the existing archive using chart values.
Kubernetes owns the mount; the app needs no NFS protocol client, mount privileges,
upload pipeline, or browser setup form. Keep local Docker file-bind validation separate.

**Alternatives considered**: Entering arbitrary NFS mounts in the website requires
extra privileges and lifecycle work. Hand-editing deployment YAML is less repeatable
than a small validated chart. NFS server provisioning remains operator-owned.

**Sources**:
- https://helm.sh/docs/chart_best_practices/values/

- https://kubernetes.io/docs/concepts/storage/volumes/#nfs

Planned architecture, not a diagram of already implemented software:

```mermaid
flowchart LR
    V[Helm values: server / export / file] --> K[Kubernetes read-only NFS mount]
    V --> I[Optional Ingress: existing controller]
    N[Existing NFS archive] --> K
    K --> A[Mounted ZIM file]
    B[Anonymous family browser] --> I
    I --> G[Go HTTP wrapper]
    B --> G
    G --> R[Kiwix Serve]
    R --> A
    G --> P[One helper: probes and entry pages]
    P --> A
```

## 8. Bounded fallback navigation

**Decision**: Add a small C++17 CLI using libzim 9.5.0, sharing the one existing
helper process slot with source probes. Open the configured file read-only through
a file descriptor and `Archive(fd)`; collect descriptor/path fingerprints before
and after work inside the helper. Reject split-file input. Enumerate only a bounded
window of path-order entries, returning paths, titles, MIME types, and explicit
row errors, not payloads or a full catalog.

For new-namespace archives, `iterByPath()` identifies the content range; its first
entry's `getIndex()` and `getEntryCount()` define the raw-index bounds. For legacy
archives, scan up to `getAllEntryCount()` and include the format's user namespaces
`A`, `I`, `J`, and `-`, not metadata/search/special namespaces. Preserve native
`getPath()` values unchanged, including legacy namespace directories.
Fetch windows with `getEntryByPath(entry_index_type)` using validated wide arithmetic;
do not narrow arbitrary cursors into `EntryRange::offset(int, int)`.
Each invocation displays at most 50 entries, scans at most 200 raw positions, and
returns the next raw index. A filtered short/empty page can still have a Next link.
No title/full-text index is needed; non-HTML/non-front entries remain discoverable.
Serialize work in one helper slot, with at most four waiting listing requests and
a finite default 30-second listing deadline. Prioritize a coalesced pending source
probe; excess or blocked requests fail explicitly rather than create more processes.
This accommodates four concurrent fallback readers under normal storage conditions.

Use `getMainEntry()`, not `hasMainEntry()` alone: the former also finds `W/mainPage`.
Resolve redirects with at most 16 hops. A main entry is usable when it resolves to
`text/html` or `application/xhtml+xml` and a bounded initial payload read succeeds.
Missing, corrupt, looping, or non-HTML main entries select fallback with categorized
diagnostics. A subsequently detected main-entry read failure also selects fallback
on the next root visit. Archive-wide storage/metadata failures instead withdraw readiness.
List metadata does not claim that each file's payload was integrity-checked.

**Rationale**: Kiwix `/catalog/v2/*` lists archives, not their content entries.
`/suggest` is title/article-oriented and `/search` needs an index; neither meets the
complete pages/files requirement. libzim already implements indexed lookup and
namespace compatibility. This helper does not decode ZIM itself.

**Alternatives considered**: A Go pointer-list parser would duplicate ZIM internals;
Python bindings add another runtime; a persistent metadata database or helper service
is unnecessary. A reserved listing/download path could collide with an archived entry.
Render fallback at `/` only in fallback mode; its `cursor` query is otherwise not reserved.

**Sources verified at selected library versions**:
- https://raw.githubusercontent.com/openzim/libzim/9.5.0/include/zim/archive.h
- https://raw.githubusercontent.com/openzim/libzim/9.5.0/src/archive.cpp
- https://raw.githubusercontent.com/openzim/libzim/9.5.0/include/zim/entry.h
- https://raw.githubusercontent.com/openzim/libzim/9.5.0/include/zim/item.h
- https://raw.githubusercontent.com/openzim/libzim/9.5.0/src/entry.cpp
- https://raw.githubusercontent.com/kiwix/libkiwix/14.2.0/src/server/internalServer.cpp

The pinned `Entry::getRedirect()` has a 50-hop watchdog and then calls `getItem(false)`,
which fails if the target is still a redirect. Ordinary Kiwix content serving is thus
bounded natively; do not add a duplicate Go ZIM redirect parser. Verify its HTTP failure
mapping in fixtures. The helper's explicit 16-hop walk supplies main/list error categories.

## 9. Anonymous viewing and downloads

**Decision**: No accounts, application session cookies, login routes, or identity-provider integration.
Go owns one MIME classification policy reused for fallback labels and proxied response
headers. EPUB and unknown binary formats receive `Content-Disposition: attachment`
on their normal archive URLs, with safely encoded filenames. HTML, browser-readable
text/PDF/media, CSS, JS, fonts, and WebAssembly retain native serving behavior.
No special download endpoint, body conversion, or HTML rewriting.

**Rationale**: The selected Kiwix server provides MIME types and ranges but no
forced download disposition in the examined response handlers. Attachment headers
make file links useful even when the browser lacks an ebook reader. Keeping resource
types intact avoids breaking archived styles, scripts, and fonts.

**Alternatives considered**: An embedded ebook reader or conversion pipeline expands
scope. An attachment-only reserved route misses existing archive-authored links and
can shadow archive content. Classifying by producer or filename extension is not generic.

**Source**:
- https://raw.githubusercontent.com/kiwix/libkiwix/14.2.0/src/server/response.cpp

The precise MIME/header policy is in [HTTP contract](contracts/http.md). Validation
must compare saved EPUB/unknown-format bytes to fixture bytes and cover HEAD, ranges,
conditional requests, Unicode filenames, and linked CSS/JS/fonts/media/PDF.

## 10. Native packaging and household routing

**Decision**: Build the helper independently as a static musl binary for each target
architecture in an Alpine 3.22-family build stage. Build pinned libzim 9.5.0 with
`default_library=static`, `static-linkage=true`, `with_xapian=false`,
`USE_BUFFER_HEADER=false`, and examples/tests/docs disabled in the production library
build, with Meson fallback downloads disabled. Supply matching static liblzma/zstd
dependencies and C++ runtime; do not add ICU
or Xapian solely for listing. Pin builder/dependency inputs in implementation.

**Local evidence**: A network-disabled, read-only inspection of the pinned Kiwix
image reports Alpine 3.22.5, `/usr/local/bin/kiwix-serve`, and no shared libzim under
the inspected library directories. `ldd` reports Kiwix is not a dynamic program.
Do not assume the runtime contains libzim headers or a linkable shared library.
Independent static linking avoids replacing the tested Kiwix binary or mixing its ABI.
No helper has been built or executed yet.

**Rationale**: This retains the tested reader while adding the smallest needed native
API adapter. The versioned Meson files expose these build options; compression
dependencies remain necessary even without Xapian.

**Alternatives considered**: Linking a glibc helper into this musl runtime or assuming
an absent shared libzim is unsafe. Rebuilding all of Kiwix or adding a second service
is unnecessary. Static-link/dependency/license checks and amd64/arm64 smoke tests
remain implementation gates, not unresolved design choices.

**Sources**:
- https://raw.githubusercontent.com/openzim/libzim/9.5.0/meson.build
- https://raw.githubusercontent.com/openzim/libzim/9.5.0/meson_options.txt

**Decision**: Optional Helm `networking.k8s.io/v1` Ingress uses an existing controller,
routes one operator-provided hostname at `/` to the reader Service, and does not
rewrite paths or inject authentication. TLS references an existing secret if requested.
Ingress is disabled by default. The operator supplies name resolution, controller,
network restrictions, and any TLS secret; the chart installs none of those dependencies.

**Rationale**: Household readers need an address outside the cluster; optional chart
routing makes that repeatable without adding infrastructure or user identity concerns.

**Alternatives considered**: An internal Service alone leaves household routing
undocumented. Installing an ingress controller or identity provider expands scope.

**Sources**:
- https://kubernetes.io/docs/concepts/services-networking/ingress/
- https://helm.sh/docs/chart_best_practices/values/

## 11. Reuse embedded search through the bundled Kiwix process

**Decision**: The Go application uses private loopback HTTP to query the same
supervised `kiwix-serve` child that serves content. Kiwix is not a Go SDK. Keep
embedded Xapian indexes inside the read-only archive; no PostgreSQL, index extraction,
archive crawl, or startup indexing is required. The native helper remains built
without Xapian because it supplies probes/listing, not search execution.

**Local evidence, 2026-12-05**: Bounded read-only metadata inspection of
`gutenberg_en_all_2025-11.zim` found `X/fulltext/xapian`, `X/title/xapian`, and
`X/listing/titleOrdered/v1`. The pinned image's `kiwix-search` returned full-text
results for `Hamlet` and title suggestions for `Ham`. A temporary network-disabled
container also returned RSS/XML from private
`/search?content=archive&pattern=Hamlet&format=xml&start=0&pageLength=10`.
It was removed after the check. This verifies native search, not an implemented
Go adapter, public search UI, concurrency, or production deployment.

The private catalog reports `_ftindex:no` for this file despite successful full-text
queries. Availability must therefore follow actual reader responses, not producer
tags. Pinned libkiwix uses a `fulltext-search-unavailable` 404 response when no valid
Xapian database can execute a search. Distinguish that response from other errors
and from a successful search with zero matches. Report missing/unusable search
explicitly without disabling otherwise healthy archive browsing.

**Rationale**: The reader already contains the necessary search engine. Its
`format=xml` endpoint supplies paginated titles, entry links, and snippets for a
small standard-library Go adapter. Validate links against the selected content
prefix and escape all displayed data; do not proxy private search/catalog UI.
The reported total is an estimate and can contain grouping commas, so it is not
a bare integer or a reliable exact pagination boundary.

**Alternatives considered**: A PostgreSQL full-text index requires a separate
text/metadata ingestion pipeline and persistent storage; the Xapian database cannot
be directly imported as a PostgreSQL search index. Native library integration in Go
adds an unnecessary ABI/cgo dependency. Neither is needed for this integration.
Public reader-shell origins and navigation changes remain separately scoped.

**Sources**:
- https://wiki.openzim.org/wiki/Search_indexes
- https://raw.githubusercontent.com/kiwix/libkiwix/14.2.0/src/server/internalServer.cpp
