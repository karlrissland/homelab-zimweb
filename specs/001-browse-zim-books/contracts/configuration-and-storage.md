# Configuration and Storage Contract

## Operator inputs

| Variable | Meaning |
|----------|---------|
| `ZIMWEB_ARCHIVE_PATH` | Required read-only mounted file path |
| `ZIMWEB_LISTEN` | Reader listen address; default `:8080` |
| `ZIMWEB_MANAGEMENT_LISTEN` | Default `127.0.0.1:8081`; pod-address bind permitted for probes |
| `ZIMWEB_KIWIX_BINARY` | Default `/usr/local/bin/kiwix-serve`, invoked directly rather than via the image startup script |
| `ZIMWEB_ARCHIVE_HELPER_BINARY` | Default packaged `/usr/local/bin/zimweb-archive` |
| `ZIMWEB_THREADS` | Kiwix serving threads; default 4, valid range 1-256 |
| `ZIMWEB_PROBE_INTERVAL` | Source check interval; default 15 seconds |
| `ZIMWEB_PROBE_TIMEOUT` | Source/reader probe deadline; default 5 seconds |

Use positive finite durations and reject invalid configuration explicitly.
Listen addresses must not collide. The archive path is a filesystem path, not an
S3 URL or a web URL. No S3 credentials, bucket, upload, or cache settings exist.
Do not expose operator configuration or source paths in reader responses.
Configuration is read from the environment at every full application startup.
Changing deployment values requires a rollout/recreation so the next process receives
the updated environment. `docker restart` alone does not change a container's environment.
No accounts, authentication/identity-provider inputs, or user-session configuration.

## Filesystem and NFS

The operator/runtime mounts the archive read-only. Local testing may bind a normal
file; production normally supplies a read-only NFS/PVC mount. The application does
not mount arbitrary NFS exports, copy files, stage content, or alter mount policies.

Require one complete regular seekable ZIM file; split archives, directories, URLs,
and unsupported/invalid formats fail explicitly. The helper opens the file descriptor
read-only and constructs libzim `Archive(fd)`, avoiding implicit sibling-file fallback.
Capture source size, UUID, stored trailer checksum where present, modification metadata,
and available device/inode data. Validate readable metadata without a full integrity scan.
Compare UUID/size/stored checksum to distinguish archives. Use descriptor/path stat
checks to reject a source changed during an operation; inode/device alone must not
reject restoration of the same archive after an NFS remount. Immutable source remains
an operator requirement; these checks cannot detect every adversarial in-place edit.

Run bounded source probes independently of reader caches. A blocked hard-NFS syscall
may outlive the probe deadline; isolate it in at most one helper process. Mark
readiness false and do not accumulate stuck helpers. A child in uninterruptible I/O
may also resist termination; do not start duplicate readers while it remains alive.
Document actual mount/kernel recovery behavior rather than promising immediate
recovery from every NFS stall.

All controller-side stat/open/read operations on source storage happen in the helper, not the Go
controller. One helper slot is shared by probes and listing; do not run independent
listing workers that defeat the NFS process bound. Allow at most four waiting listing
requests with a finite default 30-second deadline; full queues or a known stuck helper
return 503 with Retry-After. Keep at most one coalesced pending source check, prioritized
over queued listing work. Cancelled/expired requests must be removed, not run later.
An accepted list result may refresh source freshness after fingerprint verification.
Queue contention alone does not withdraw readiness; source/probe failure or freshness
exceeding probe interval plus timeout does.
Recovery uses backoff from 1 to 30 seconds; both source and private-reader checks
must succeed before readiness is restored.

A detected different archive latches `replacement-required` only within the current
controller instance, including through reader-child restarts. Any full application
restart, manual or automatic, discards that fingerprint, rereads environment variables,
and opens the currently configured file afresh. No stored state may block startup.
Storage readiness failure alone never triggers controller liveness restart.

## Private Kiwix search interface

The Go app calls the existing supervised Kiwix child over loopback HTTP, not an SDK
or per-query CLI process. Use the archive identifier discovered from its private
content prefix; readers cannot supply `content`, book filters, upstream addresses,
or filesystem paths. Request `/search` with `content`, `pattern`, `format=xml`,
`start`, and fixed `pageLength=20`, using standard URL query encoding.

Accept valid UTF-8 queries of at most 512 bytes after trimming. A blank query is an
explicit no-query state, not a successful zero-match search. Validate unsigned offsets
with wide arithmetic and require `offset + 20 <= UINT32_MAX` before native conversion.
Bound each adapter call to 30 seconds, 1 MiB of response data, and at most 20 result
rows. Limit adapter calls to four concurrent requests; reject excess admission
explicitly rather than create unbounded work. A client deadline does not guarantee
that native search computation stops; retain the existing one-child lifecycle bound.

Decode successful `application/rss+xml` using `encoding/xml`; render all result data
escaped and turn snippet markup into plain text. Accept result links only under the
selected archive's expected private content prefix, translating them with the existing
public URL mapping. Wrong-archive/external links, malformed/oversized responses, and
unexpected native errors are explicit protocol failures, not silently omitted rows.
Treat estimated totals as display text, not exact integers or proof of more results.

Recognize the pinned `fulltext-search-unavailable` error distinctly from unrelated
404s and successful empty results. Report unavailable/missing/unusable search to the
reader while leaving healthy content/listing access available. Storage readiness and
generation checks still gate accepted search results. Producer tags alone must not
decide capability. No PostgreSQL configuration, copied index, helper Xapian dependency,
or full-archive indexing operation is introduced.

This is an internal adapter contract only. Existing public archive paths, including
`/search`, remain unchanged; public reader-shell/search UI routing is separately scoped.

## Native helper interface

The private CLI accepts one versioned JSON request on stdin and returns one JSON
response on stdout; no network listener or public route. Source paths/expected
fingerprints come only from operator configuration and controller state, never a
reader-supplied filesystem path. Operation failures use categorized JSON plus nonzero
exit status; successful probes/pages may contain nonfatal main/row error codes.
Diagnostics go to stderr; unexpected exits/invalid JSON are explicit helper failures.

| Operation | Input | Output |
|-----------|-------|--------|
| `probe` | Configured path, optional expected fingerprint | Observed fingerprint, metadata readiness, main status/path, categorized failure |
| `list` | Configured path, expected fingerprint, raw start index, row/scan limits | Observed fingerprint, rows, next raw index, hasMore, categorized row/operation failures |

Every invocation compares descriptor/path fingerprints before and after work and
returns no accepted page when the source differs from the current session.
Probe handles main resolution within 16 hops plus a bounded initial payload read.
Missing/non-HTML/entry-specific broken main pages do not invalidate an otherwise
readable archive; archive-wide metadata/storage failure does.

Listing uses native raw-index access within the new-scheme content range or the
legacy archive range with user-namespace filtering. At most 50 rows and 200 raw
positions; no whole-index vector, per-entry payload/size scan, or search dependency.
Validate numeric indices using wide arithmetic before conversion to libzim index types.
Rows contain exact path, title, MIME type, and optional error code; Go owns MIME policy.
Cursor generation is controller-owned and changes after every full restart.

The controller validates bounded output (maximum 1 MiB) before rendering and applies
the configured five-second default deadline. Oversized/malformed output is an explicit
protocol failure, not a truncated success. At most one helper and one Kiwix child;
retain tracking of blocked processes until they exit rather than spawn replacements.

## Packaging

Use a multi-stage Go/native build and the pinned Kiwix image/binary distribution. Preserve
required license notices and upstream source-distribution obligations. Run non-root,
drop capabilities, and make the root filesystem read-only with narrowly scoped
writable runtime/temp volumes as required by the native reader.

No FUSE device, SYS_ADMIN capability, privileged container, or host Docker socket.
Archive data is external and read-only, never embedded in the image.
Initial memory limit is 2 GiB; measure native/kernel cache and four-reader behavior.
Build the C++17 helper and pinned libzim 9.5.0 as independent static musl code for
amd64/arm64; do not assume shared libzim exists in the inspected Alpine runtime.
Disable Xapian and whole-header-index buffering in the helper library build; retain
required compression libraries. Pin build inputs, verify static linkage/architecture,
and run helper smoke/fixture checks in the final runtime. No Go cgo dependency.
Document compatible GPL notices and corresponding-source obligations for distributed
native binaries. Missing toolchains/dependencies are build failures, not runtime fallbacks.

## Kubernetes

Deploy through `charts\zimweb`. One replica initially, one read-only NFS volume,
one reader Service. The operator supplies:

| Helm value | Meaning |
|------------|---------|
| `nfs.server` | Required existing NFS server hostname or IP |
| `nfs.exportPath` | Required absolute exported directory |
| `archive.relativePath` | Required ZIM filename/path beneath that export |
| `image.repository` / `image.tag` or `image.digest` | Explicit application image selection |
| `ingress.enabled` | Optional hostname routing; default false |
| `ingress.className` | Existing ingress class; omit only when the cluster has a suitable default |
| `ingress.host` | Required nonempty household DNS hostname when ingress is enabled |
| `ingress.tls.secretName` | Optional existing TLS secret for that hostname; empty means HTTP |

The chart mounts the export read-only at `/archives` and derives the application path.
Reject empty settings, absolute archive-relative paths, and `..` traversal segments
with chart schema/template validation. Preserve valid filenames containing spaces
or Unicode. No default Gutenberg filename, NFS server, or export is hard-coded.

The operator owns NFS availability and file permissions; the chart does not provision
an NFS server or modify its contents. Local testing may bind a normal file instead.

When enabled, render one `networking.k8s.io/v1` Ingress with root `/`, `Prefix`
path matching, and the reader Service backend. Do not strip/rewrite archive paths,
publish management port 8081, inject authentication, or install an ingress controller.
Render no Ingress when disabled. Validate enabled hostname/TLS values in schema/templates.
The operator owns ingress controller availability, household DNS, network restrictions,
and any referenced TLS secret. No identity provider or account provisioning is needed.

Readiness uses management `/readyz`; liveness uses `/healthz`. Reader Service exposes
8080 only. Startup probes check controller responsiveness, not archive readiness,
so a slow or unavailable archive does not force an avoidable restart.
There is no requirement to expose a browser progress screen while the pod is unready.

Every full restart or rollout starts a fresh archive session, not only an operator
restart. Document manual/automatic restarts, replacement, anonymous downloads,
fallback navigation, and household hostname checks alongside deployment instructions.
