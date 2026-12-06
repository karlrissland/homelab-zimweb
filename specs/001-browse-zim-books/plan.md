# Implementation Plan: Generic ZIM Archive Serving

**Branch**: `001-browse-zim-books` (feature identifier; no Git branch exists)
| **Date**: 2026-12-05 | **Spec**: [spec.md](spec.md)

**Input**: `specs\001-browse-zim-books\spec.md`, including generic-archive serving
and the final filesystem/NFS, anonymous-access, fresh-restart, download, fallback-listing,
and optional-ingress decisions, plus the approved embedded-search integration.

## Summary

Reuse pinned Kiwix Serve for ZIM decoding and archived-content serving. Add one small
Go application for configuration, generic browser routing, MIME-based downloads,
embedded search through Kiwix's private HTTP interface, readiness, and automatic
recovery of the same archive. One small native libzim helper
provides source probes and bounded entry pages when the archive has no usable HTML
home page. Kubernetes or the operator mounts the archive read-only; no copying or extraction.
Readers are anonymous. Every full application restart rereads deployment environment
variables and opens the configured archive afresh; no fingerprint survives that restart.

No S3 support, FUSE adapter, upload/bootstrap-copy pipeline, progress bar, richer
catalog, custom reader, accounts, database, or separate search-index build/import is included.

## Technical Context

**Language/Version**: Go 1.27.1 with the standard library; C++17 for a small native
helper using libzim, not a new archive parser or content server.

**Primary Dependencies**: Kiwix Serve 3.8.2, supplied by the tested immutable image
digest in [research.md](research.md). The image contains libkiwix 14.2.0 and libzim
9.5.0. Build the helper against libzim 9.5.0 without Xapian; use an independently
static-linked musl binary for the inspected Alpine runtime, not an assumed image ABI.
Kiwix is a bundled, supervised server process, not an SDK imported into Go. Its
existing Xapian support supplies search; the helper still does not need Xapian.
Do not silently substitute latest upstream versions. Helm 3-compatible chart with
optional `networking.k8s.io/v1` Ingress using an existing ingress controller.

**Storage**: One read-only filesystem file, normally on a runtime-mounted NFS share.
No persistent application database, staging file, or imported collection.

**Testing**: Go unit, HTTP contract, integration, and race tests; Linux container
tests with original small synthetic ZIM fixtures; native-helper and static-link smoke
checks; browser and documented real-NFS/large-archive/Kubernetes acceptance exercises.

**Target Platform**: Linux amd64 and arm64 containers. Windows development/testing
uses Docker Desktop Linux containers; Kubernetes supplies the production NFS mount.

**Project Type**: One containerized web service with a supervised Kiwix child and
one bounded native helper slot shared by source probes and fallback-list requests.

**Performance Goals**: Four concurrent readers meeting SC-002 and SC-003. Kiwix starts
with four serving threads; no enforced four-user cap and no aggressive latency SLA.

**Constraints**: No full extraction, whole-archive memory load, producer-specific
logic, storage fallback, or hot adoption of a detected replacement within an instance.
Read-only source; generic relative/root-relative links; no public Kiwix catalog UI.
Initial container memory limit is 2 GiB, subject to measurement rather than assumed
sufficient for every compatible archive. Fallback pages show at most 50 rows, scan
at most 200 raw entries per helper invocation, and do not materialize a full index.
Serialize helper work with at most four waiting listing requests, supporting household
concurrency without spawning more helpers; overload or deadlines fail explicitly.
No management or download route may shadow an archive-entry path.

**Scale/Scope**: One compatible ZIM at a time. Initial Gutenberg witness is
221,251,590,584 bytes with 1,562,243 entries and 101,880 clusters. A non-Gutenberg
archive must work through configuration alone. No public internet hosting or accounts.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Pre-research | Post-design |
|-----------|--------------|-------------|
| Direct ZIM Access | Pass: mature ZIM reader, no extraction | Pass: Kiwix reads the external file directly |
| Household-Scale Simplicity | Pass: one app, four-reader scope | Pass: wrapper plus one bounded libzim helper; no S3/FUSE/custom reader |
| Containerized Kubernetes Deployment | Pass: external read-only archive | Pass: Helm NFS mount and optional existing-controller Ingress; no mount privileges |
| Verified Archive Serving | Pass: real-archive and negative checks required | Pass: anonymous downloads, fallback pages, restart, NFS, browser, and cluster gates defined |
| Documentation as a Deliverable | Pass: operator guide and Mermaid | Pass: research, contracts, quickstart, and lifecycle diagrams |

These are design-compliance gates, not release acceptance results. The local witness
probe establishes basic Kiwix compatibility only. Wrapper routing, concurrency,
alternate archives, failure recovery, NFS behavior, and Kubernetes remain mandatory
implementation checks, alongside helper packaging, fallback enumeration, downloads,
and household hostname access. Their failure blocks release, not the constitutional rule.
No exception or constitutional amendment is needed.

## Project Structure

### Documentation (this feature)

```text
specs\001-browse-zim-books\
  spec.md
  plan.md
  research.md
  data-model.md
  quickstart.md
  contracts\
    http.md
    configuration-and-storage.md
  checklists\
    requirements.md
```

Implementation work is maintained separately in `tasks.md` by `/speckit-tasks`;
planning does not implement that work or mark tasks complete.

### Source Code (repository root)

Planned layout; no implementation files are created during planning.

```text
cmd\zimweb\main.go
internal\config\
internal\archive\
internal\server\
internal\search\
internal\supervisor\
native\zimweb-archive\main.cpp
native\zimweb-archive\meson.build
tests\integration\
tests\fixtures\
charts\zimweb\Chart.yaml
charts\zimweb\values.yaml
charts\zimweb\values.schema.json
charts\zimweb\templates\
docs\
go.mod
Dockerfile
.dockerignore
README.md
```

**Structure Decision**: One Go module using the standard library. Configuration,
source-fingerprint comparison, proxy contracts, MIME policy, fallback HTML rendering,
and child lifecycle are small packages with colocated unit tests. Controller-side source
filesystem I/O happens in the native helper; it uses libzim for archive metadata,
main-entry resolution, and indexed content iteration. No Go ZIM decoder is introduced.
Use `html/template` for escaped fallback pages and a shared Go MIME policy for both
listing labels and response headers. The Linux suite covers helper/process/storage
behavior; Windows Go tests use helper protocol stubs.
Search-adapter tests cover indexed/indexless responses, encoded result links,
pagination, escaped snippets, deadlines, and explicit protocol errors.
Helm values `nfs.server`, `nfs.exportPath`, and `archive.relativePath` configure the
Kubernetes volume and mounted file path; no user needs to configure an internal
container path manually. Schema/template validation rejects missing settings and
paths escaping the mounted export. Optional `ingress.enabled`, `ingress.className`,
`ingress.host`, and `ingress.tls` configure household hostname access; no controller
or identity provider is installed. Local Docker testing uses a read-only file bind.

## Embedded Search Integration

The Go app queries the same supervised `kiwix-serve` child used for content serving.
The embedded Xapian databases stay inside the configured read-only ZIM. No index is
extracted, copied into the image, imported into PostgreSQL, or rebuilt at startup.

Use the discovered archive identifier with private
`/search?content={archive}&pattern={query}&format=xml&start={offset}&pageLength=20`.
Decode bounded RSS/XML with Go's `encoding/xml`; return escaped titles/plain-text
snippets and translate only verified result links under this archive's private
content prefix to normal public entry URLs. Existing MIME/download handling applies
when a result is opened. Search covers entries indexed by the archive producer, not
necessarily every asset or ebook format. It does not replace complete entry enumeration.

The intended Gutenberg file contains `X/fulltext/xapian` and `X/title/xapian`;
native full-text/title queries and the private HTTP full-text endpoint returned results.
Do not infer search availability from producer tags: its catalog reports `_ftindex:no`
despite working full-text search. Use actual reader responses. Missing/unusable indexes
produce explicit search-unavailable state; empty results, malformed responses, and
transient failures remain distinct. Browsing and direct content serving still work
without a searchable index.

This update adds the Kiwix search integration only. It does not choose new public
reader-shell origins, add an iframe/tree browser, or reserve `/search` away from archive
content. The internal interface is defined in the
[configuration contract](contracts/configuration-and-storage.md).
Reader-shell/public search UI routing remains a separate follow-up, as requested.
FR-018 and SC-011 now define the backend-only scope. The refreshed 48-task list adds
T029-T032 for search contracts, implementation, session binding, and native-backed
adapter checks, with final verification depending on them. Public UI requirements
still need a separate specification update before that UI is implemented.

## Phase 0 Outcome

[research.md](research.md) resolves the new enumeration, MIME, restart, and packaging
decisions. Kiwix's catalog discovers the private content prefix, not per-entry lists.
libzim's content range and raw-index lookup supply bounded native entry windows without
a title/full-text index or signed cursor narrowing. A static helper avoids nonexistent runtime
development libraries. Embedded-search backend research now confirms private HTTP
reuse without a database; the separately scoped reader-shell design is not decided here.

## Phase 1 Outcome

[data-model.md](data-model.md) defines instance-local fingerprints, helper requests,
fallback cursors, and lifecycle transitions. [HTTP](contracts/http.md) and
[configuration/storage](contracts/configuration-and-storage.md) contracts define
anonymous access, normal-path attachments, root-only fallback pagination, fresh
bootstrap after any full restart, and optional Ingress. [quickstart.md](quickstart.md)
covers SC-001 through SC-011, including exact download bytes and external household
hostname access, plus a reproducible native search check. The internal search model
and contract distinguish index unavailability from empty results and failures.
The post-design constitution gates above pass without exceptions.

| Requirements | Design/acceptance location |
|--------------|----------------------------|
| FR-001, FR-002, FR-015; SC-004 | Read-only external file, native reader, no extraction/staging |
| FR-003, FR-004, FR-007, FR-012, FR-013, FR-017; SC-001, SC-007, SC-009 | HTTP paths/assets, offline access, errors, confinement, native browser display and downloads |
| FR-005; SC-003, SC-010 | Archive-authored navigation and bounded fallback listing |
| FR-006, FR-014; SC-002, SC-008 | Four-reader and configuration-only alternate-archive checks |
| FR-008, FR-009; SC-005, SC-006 | Instance lifecycle, environment bootstrap, readiness/recovery contracts |
| FR-010, FR-011, FR-016; SC-005, SC-009 | Container/Helm/Ingress, anonymous access, operator guide and Mermaid |
| FR-018; SC-011 | Internal embedded-index reuse, bounded private search adapter, indexless/error handling, witness checks; no public search UI |

## Complexity Tracking

No constitutional violations. A thin Go wrapper is justified because stock Kiwix
does not provide explicit archive readiness, instance-local replacement checks,
public origin-root mapping, or a complete bounded per-entry HTTP listing.
The helper reuses the already-selected ZIM library and shares the probe process bound;
it is justified by FR-005/SC-010, not speculative search/catalog features.
No archive decoding, HTML rewriting, custom reader, or persistent catalog is implemented.
