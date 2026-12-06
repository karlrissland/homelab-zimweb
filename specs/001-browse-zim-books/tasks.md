---
description: "Implementation tasks for generic, read-only ZIM archive serving"
---

# Tasks: Generic ZIM Archive Serving

**Input**: Design documents in `specs\001-browse-zim-books\`.
**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md),
[data-model.md](data-model.md), [HTTP contract](contracts/http.md), and
[storage contract](contracts/configuration-and-storage.md).
**Tests**: Focused tests and reproducible acceptance checks are included for the
archive verification explicitly required by FR-014/FR-018, SC-001 through SC-011, and
constitution principle IV. No broad coverage project or unrelated test tooling.
**Organization**: Setup, foundation, three prioritized user stories, then shared
acceptance and delivery checks. All tasks are initially unchecked.

## Format: `[ID] [P?] [Story] Description`

- `[P]` identifies separate-file work eligible to run together after its listed
  prerequisites are satisfied; it never overrides dependencies.
- `[US1]`, `[US2]`, and `[US3]` identify user-story tasks.
- Paths are project-relative Windows paths. File names beneath planned directories
  make the plan's package layout concrete; they do not add new product scope.

## Path Conventions

One standard-library Go module: `cmd\zimweb\`, `internal\`, `tests\`, `charts\zimweb\`,
and `docs\`, with a C++17 libzim helper in `native\zimweb-archive\`. No Go ZIM decoder,
content database, richer catalog, custom reader, accounts, S3, FUSE, copying, progress
bar, NFS/controller provisioning, or application-managed mounting.
Embedded search reuses the bundled Kiwix child; no public search UI, new reader
origin, iframe/tree browser, index extraction/build, or PostgreSQL is introduced.
Tests use original fixtures; real archive/NFS/cluster/participant access is an explicit
acceptance prerequisite, not permission to invent results or modify external storage.

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Initialize buildable Go/native entry points and reproducible packaging.

- [X] T001 Initialize the Go 1.27.1 standard-library module in `go.mod`, buildable entry points in `cmd\zimweb\main.go` and `native\zimweb-archive\main.cpp`, and the planned package directories; use C++17/libzim for native access without Go cgo, an additional server, or a custom decoder.
- [X] T002 [P] Add `.dockerignore` and `.gitignore` exclusions for ZIM archives, local operator configuration, generated binaries, and temporary test output so the 221 GB witness cannot enter the build context or source control.
- [X] T003 Create `Dockerfile` and `native\zimweb-archive\meson.build` for the Go app and independent static-musl helper on amd64/arm64; pin the Kiwix image digest and libzim 9.5.0/build inputs from `specs\001-browse-zim-books\research.md`, set `default_library=static`, `static-linkage=true`, `with_xapian=false`, `USE_BUFFER_HEADER=false`, disable production library examples/tests/docs and Meson fallback downloads, and supply static compression/C++ dependencies. Package non-root, capability-free runtime with external read-only archive and narrow temporary storage; do not assume image-shipped shared libzim. [FR-001, FR-002, FR-010, FR-015]

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Shared configuration, native probes, typed sessions, fixtures, and process bounds.
**Gate**: Complete this phase before implementing any story.

- [X] T004 [P] Implement environment configuration and focused tests in `internal\config\config.go` and `internal\config\config_test.go` using both binary paths, listen/probe defaults, positive finite durations, noncolliding addresses, and threads 1-256 from the storage contract; preserve "Require one read-only mounted ZIM file. Reject malformed settings and contradictory paths." and "Configuration changes require restart; do not fall back to another archive." Validate strings without source stat/open/read in Go, and add no authentication/session settings. [FR-009, FR-015, FR-016]
- [X] T005 [P] Create the original fixture generator in `tests\fixtures\generate.cpp` using the already-selected libzim writer, with native-build-stage compile/run instructions in `tests\fixtures\README.md` and source bytes in `tests\fixtures\source\book.epub` and `tests\fixtures\source\unknown.bin`. Generate `tests\fixtures\fallback.zim` and small book/non-book, main/absent/non-HTML/unreadable/looping-main, empty, multi-page, legacy-namespace, escaped-title, relative/root-relative asset, Unicode/encoded-path, missing/corrupt-entry, and redirect variants; a minimal original test-only legacy binary fixture is permitted if the current writer cannot emit that scheme. Isolate generator dependencies in test builds, omit search indexes for fallback witnesses, and never copy copyrighted books. [FR-003, FR-004, FR-005, FR-007, FR-014, FR-017, SC-008, SC-009, SC-010]
- [X] T006 Implement native `probe` in `native\zimweb-archive\main.cpp` and fixture tests in `tests\integration\probe_test.go`: open one regular file read-only with libzim `Archive(fd)`, reject split/directory/unsupported input, validate metadata, and compare descriptor/path stat plus UUID/length/optional stored checksum before/after work without a whole-file scan. Preserve "A usable main entry resolves within 16 hops to HTML/XHTML with a successful bounded initial read." Use `getMainEntry()`, distinguish nonfatal missing/non-HTML/broken main from archive-wide failure, and return versioned JSON with categorized operation failures/nonzero exit and nonfatal main codes. [FR-001, FR-002, FR-005, FR-007, FR-008, FR-014]
- [X] T007 Implement typed helper requests/results in `internal\archive\types.go` and the serialized subprocess client/scheduler in `internal\archive\helper.go` with `internal\archive\helper_test.go`; preserve "Operations: `probe` and `list`.", "Only one invocation may be running, with at most four waiting listing requests and one coalesced pending periodic probe.", and "Source probes have priority; listing requests have a finite default 30-second deadline." Bound output to 1 MiB, apply the five-second default execution deadline, validate JSON/numeric fields, remove cancelled work, return 503/Retry-After on overload, and retain timed-out/stuck helpers until exit instead of spawning replacements. All controller-side source filesystem I/O belongs in the helper. [FR-001, FR-006, FR-007, FR-008, FR-013, FR-015]
- [X] T008 Implement source comparison and synchronized session state in `internal\archive\fingerprint.go`, `internal\supervisor\session.go`, and their tests, with fingerprint, main status/path, private prefix, ephemeral instance generation, Kiwix generation, reader/helper status, failure code, and last probe time. Preserve "Device/inode alone do not reject restoration after an NFS remount.", "States: `preparing`, `ready`, `recovering`, `replacement-required`, `failed`, `stopping`.", and "Only `ready` permits content, fallback-list, and internal search requests." Compare native metadata without reading storage in Go; retain the fingerprint through child restarts but never persist it or cursor state across full restarts. [FR-008, FR-009, FR-018]
- [X] T009 Implement startup/child lifecycle in `internal\supervisor\process.go` with `internal\supervisor\process_test.go`: invoke packaged Kiwix directly on loopback/private port with `-n` and configured threads, verify the source before/after opening, and track/stop/reap at most one reader without replacing a still-alive blocked process. Preserve "Capture it on the first successful open per controller process. Reader-child restarts and temporary storage failures retain it." Expose startup/child failures to session state; no automatic cross-instance fingerprint fencing. [FR-002, FR-007, FR-008, FR-014]

**Checkpoint**: Configuration, original fixtures, native source probes, typed instance state,
and single-helper/single-reader boundaries are available without a Go archive decoder.

---

## Phase 3: User Story 1 - Read an Archived Book (Priority: P1) MVP

**Goal**: Anonymous archived pages, assets, links, and file downloads through ordinary
archive URLs, independent of a browsing landing page.
**Independent Test**: Start with a fixture or local read-only archive, open a known
entry, and exercise its available assets, entry links, section links, and redirects.
Download a linked EPUB/unknown binary with exact fixture bytes and a usable filename
without logging in. Unknown addresses fail explicitly; reader navigation is independent.

### Tests for User Story 1

Write focused tests before the corresponding implementation and demonstrate that
they fail for the missing behavior, not for unrelated setup problems.

- [X] T010 [P] [US1] Add reader-origin contract tests in `internal\server\proxy_test.go` for exact encoded paths, spaces, Unicode, percent sequences, queries, trailing slashes, root-relative resources, and entries named `_dl`, `healthz`, `search`, or `content`; require anonymous access without host-file/configuration leakage or reserved download routes. [FR-003, FR-004, FR-013, FR-016]
- [X] T011 [P] [US1] Add MIME/disposition cases in `internal\server\media_test.go` for the complete HTTP-contract policy, case/parameters, EPUB/unknown binaries, Unicode/control-character filenames, malformed/missing headers, and CSS/JS/fonts/media/PDF staying native; cover attachment headers only on successful content/HEAD responses, not 404/5xx/416 errors. [FR-007, FR-017, SC-009]
- [X] T012 [P] [US1] Add native-reader integration cases in `tests\integration\reading_test.go` for anonymous HTML/assets and linked downloads, exact saved EPUB/binary bytes, GET/HEAD, 206/416, conditional responses, wire encoding, archived redirects/loops, missing/corrupt entries, and configuration-only non-Gutenberg content. Distinguish native 50-hop redirect failure from missing content; no duplicate Go parser. [FR-003, FR-004, FR-007, FR-014, FR-016, FR-017, SC-006, SC-008, SC-009]

### Implementation for User Story 1

- [X] T013 [P] [US1] Discover the selected archive's private prefix and metadata in `internal\archive\catalog.go` with `internal\archive\catalog_test.go`; derive them from the single-reader catalog, match its archive identifier to the current native fingerprint, and probe reader metadata even when main/content entries are absent. Do not expose the catalog or hard-code producer/name/language. [FR-008, FR-014]
- [X] T014 [US1] Implement the shared MIME policy in `internal\server\media.go`, reused later by fallback labels; preserve valid content types and native resources, classify EPUB/unknown formats as downloads, use `mime.FormatMediaType` on sanitized path basenames for Unicode attachment names, and add attachment `nosniff` without changing payloads or adding extension/producer rules. [FR-017, SC-009]
- [X] T015 [US1] Implement the streaming proxy in `internal\server\proxy.go` using the private prefix and shared MIME policy, preserving encoded paths, query/range/conditional/HEAD behavior and upstream wire encoding with transport auto-decompression disabled. Preserve "Encoded addresses must not be double-decoded, cleaned as filesystem paths, or mapped to host files." No HTML rewriting, full archive load, login/session cookie, or reserved download path. [FR-001, FR-003, FR-004, FR-013, FR-016, FR-017]
- [X] T016 [US1] Implement private-prefix-only redirect translation in `internal\server\redirects.go` with `internal\server\redirects_test.go`, preserving queries/fragments/external links without following redirects or leaking private endpoints. Use pinned native bounded redirect resolution and verify loop failures are explicit; do not introduce a Go archive redirect parser. [FR-004, FR-007, FR-012, FR-013]
- [X] T017 [US1] Implement reader failures in `internal\server\errors.go` with `internal\server\errors_test.go` for 400, 404, 405/Allow, upstream/protocol failures, and archive-unready 503; distinguish missing from corrupt/looping content, retain unaffected readable entries where safe, notify session state on archive-wide loss, and sanitize reader diagnostics. Preserve "Never expose source paths, environment contents, or private Kiwix endpoints to readers." [FR-007, FR-008, FR-013]
- [X] T018 [US1] Wire configuration read on each process startup, native probing, reader lifecycle/prefix discovery, anonymous reader service, readiness-gated requests, and signal shutdown in `cmd\zimweb\main.go`; bootstrap the currently configured archive without prior-instance state and surface startup failures. Do not claim automatic recovery/management support until US3 integration. [FR-003, FR-008, FR-009, FR-015, FR-016, FR-017]
- [X] T019 [US1] Add the isolated Linux `integration-test` target and native fixture-generator build to `Dockerfile`, with `tests\integration\runner.ps1` running native-helper/reader and Go race checks against original fixtures; verify static helper execution in the final runtime and clean up only named containers. Keep writer/test dependencies out of the release image.
- [X] T020 [US1] Run the direct-page/assets/links/download slice against the supplied read-only large witness using `specs\001-browse-zim-books\quickstart.md`, recording actual addresses, filenames, explicit errors, and memory in `docs\acceptance.md`; this is preliminary SC-001/SC-004 evidence, not completion of full household/NFS/cluster acceptance. [FR-014, FR-016, FR-017, SC-001, SC-004, SC-009]

**Checkpoint**: US1 is usable through known entry addresses. This is a local reading
MVP, not a claim that the full household/Kubernetes feature is release-ready.

---

## Phase 4: User Story 2 - Browse the Archive and Choose a Book (Priority: P2)

**Goal**: Reuse working archive navigation, otherwise show bounded page/file listings;
provide an internal embedded-search operation without a public search interface.
**Independent Test**: Open root with a listing fixture, select an entry, and return
with browser Back. Without a usable home page, anonymously view a listed HTML page,
download a file, move between pages, and distinguish empty content from a filtered page.
Independently call the internal search operation against indexed/indexless archives,
distinguish matches/zero matches/unavailability/errors, and open a verified result URL.

### Tests for User Story 2

- [X] T021 [P] [US2] Add native list cases in `tests\integration\listing_test.go` for no-index/new/legacy archives, content-only windows including non-front files, title absence, empty/filtered pages, raw-index overflow, metadata-only access, redirect/row errors, and source replacement during enumeration; enforce 50 rows/200 raw scans and fingerprint agreement. [FR-001, FR-005, FR-007, FR-014, SC-010]
- [X] T022 [P] [US2] Add root/cursor contract cases in `internal\server\index_test.go` and `internal\server\cursor_test.go` for valid main redirects, missing/non-HTML/unreadable/looping main fallback, later main read failure, anonymous View/Download links, escaped labels, stale/malformed cursors, filtered Next links, and empty-archive readiness. Require normal queries/entry paths to stay unreserved outside fallback mode. [FR-005, FR-008, FR-013, FR-016, FR-017, SC-009, SC-010]
- [X] T023 [P] [US2] Write `docs\browser-acceptance.md` for native archive navigation, fallback keyboard links/Next/Back, page display/file downloads, assets/sections/external links, and SC-003's three-of-four unassisted testers within two minutes; keep archive-authored UI primary and require no reader login. [FR-004, FR-005, FR-016, FR-017, SC-003, SC-009, SC-010]

### Implementation for User Story 2

- [X] T024 [US2] Implement native `list` in `native\zimweb-archive\main.cpp`, using the modern content range and indexed lookup or legacy raw range with `A`/`I`/`J`/`-` filtering as researched; retain exact native paths and expected-fingerprint checks. Preserve "At most 50 rows and 200 scanned raw positions per invocation.", "Each row contains exact native path, available title, resolved MIME type, and optional categorized retrieval/redirect error.", and "Unreadable rows are displayed as explicit errors, not silently omitted or classified as successful downloads." Return next raw index with wide arithmetic, no payload/size/full-index scan, no signed `offset(int, int)` narrowing, and no duplicate native MIME policy. [FR-001, FR-005, FR-007, FR-014, SC-010]
- [X] T025 [US2] Implement bounded page response validation in `internal\archive\listing.go` with `internal\archive\listing_test.go`, and versioned instance-generation/raw-index cursor encoding in `internal\server\cursor.go` using the shared helper slot. Preserve "Cursor fields: protocol version, instance generation, and next raw index, encoded for a root-query URL.", "Validate all fields and raw range using wide arithmetic; never narrow an arbitrary index into a signed pagination offset.", "A stale cursor returns 409 with a link to start again; a malformed cursor returns 400.", and "No server-side cursor history or cookies." Reject overflow, fingerprint mismatch, oversized rows, or invalid helper output before rendering. [FR-005, FR-007, FR-008, FR-013, SC-010]
- [X] T026 [US2] Implement main/fallback selection in `internal\server\index.go` and escaped, keyboard-accessible listing HTML in `internal\server\templates\index.html` using `html/template`, native titles or paths, shared Go View/Download policy, Next/browser Back, and explicit empty/row-error messages. Preserve "Fields: mode (`archive-main` or `fallback`), resolved main path, and categorized main failure where applicable." Handle later main-entry failure on subsequent root visits without disguising archive-wide failures; never reserve a listing/download path or consume `cursor` outside fallback root mode. [FR-005, FR-008, FR-013, FR-016, FR-017, SC-009, SC-010]
- [X] T027 [US2] Wire root/fallback behavior and main-failure notification into `cmd\zimweb\main.go` and `internal\server\proxy.go`, adding/running `tests\integration\browsing_test.go` for anonymous page/file journeys, legacy path preservation, empty/no-main readiness, and four simultaneous fallback readers using the bounded queue. Verify one helper slot, normal four-reader success, source-probe priority, overload/deadline failures, and no hidden catalog/search routes. [FR-005, FR-006, FR-008, FR-016, FR-017, SC-009, SC-010]
- [ ] T028 [US2] Execute `docs\browser-acceptance.md` on the actual large archive and original fallback fixtures, recording native navigation, page/file selection, Back/Next, and participant timing in `docs\acceptance.md`; keep missing household participants blocked and never substitute fixture browsing for SC-003 on the intended archive. [SC-001, SC-003, SC-008, SC-009, SC-010]

### Embedded Search Backend: Tests, Implementation, and Integration

- [X] T029 [P] [US2] Add failing internal-adapter contract tests in `internal\search\client_test.go` and `internal\search\results_test.go` using original bounded RSS/error fixtures and a fake private HTTP server. Cover fixed selected-archive parameters, UTF-8/512-byte query validation, blank-query state, unsigned offset overflow, matches/zero matches, pinned search-unavailable versus unrelated 404/errors, escaped/plain-text snippets, encoded/wrong-archive/external links, 20-row/1-MiB/30-second bounds, cancellation, and four-call admission. Preserve "A successful RSS response establishes availability even with zero matches;" and "the pinned search-unavailable response establishes no usable index. Other failures are explicit request errors, not empty results or evidence that the index is absent." Assert producer tags cannot override actual reader responses and public `/search` remains archive content. [FR-007, FR-013, FR-018, SC-011]
- [X] T030 [US2] Implement typed internal requests/results and categorized errors in `internal\search\types.go`, the private loopback client in `internal\search\client.go`, and bounded `encoding/xml` result decoding/link mapping in `internal\search\results.go`; pass T029 without importing a native SDK or invoking a per-query CLI. Follow the private search contract's fixed `content`/`pattern`/`format=xml`/`start`/`pageLength=20`, request/response/admission bounds, and explicit failures. Preserve "Request fields: UTF-8 query, raw result offset, fixed page length, and current archive/reader generation.", "Result fields: title, verified public entry URL, optional plain-text snippet, returned row count, and optional estimated-total text.", and "Do not retain a searchable content copy or persistent query/result cache." Apply existing archive URL-mapping semantics, treat estimated totals as display text, and introduce no HTML rewriting, copied index, database, or helper Xapian dependency. [FR-001, FR-002, FR-007, FR-013, FR-018, SC-011]
- [X] T031 [US2] Bind a callable internal search operation to the supervised reader/session in `internal\supervisor\search.go`, with `internal\supervisor\search_test.go` and startup wiring in `cmd\zimweb\main.go`; use the discovered archive identity and current reader generation, reject unready or stale-session results, and keep healthy content/listing access available when search is unavailable. Preserve "Search uses the current Kiwix child, not the native helper.", "Capability state is `unknown`, `available`, or `unavailable`, scoped to the current Kiwix generation.", "Reset capability state when the child is restarted; retain no cross-restart search state.", "Only accept results from the current ready archive/reader generation.", and "Archive identity comes from controller state, never reader-supplied book IDs or file paths." Reuse the existing one-child lifecycle, do not read source storage in Go, and add no public route, session cookie, UI, or new origin. [FR-008, FR-013, FR-018, SC-006, SC-011]
- [X] T032 [US2] Add native-backed adapter checks in `tests\integration\search_test.go`, including opt-in `TestEmbeddedSearchWitness`, and support test-only `ZIMWEB_TEST_INDEXED_ARCHIVE`/`ZIMWEB_TEST_RUN` in `tests\integration\runner.ps1` and its `Dockerfile` integration target. Run the original indexless fixture checks with explicit search-unavailable plus healthy content/fallback; provide the read-only indexed-witness test for known matches, zero matches, correct public result links, and current-generation acceptance through the Go adapter. Keep missing witness access explicitly skipped/blocked; T046 must execute the real indexed check before SC-011 can pass, and native CLI checks never count as completed adapter acceptance. Document the focused runner in `tests\fixtures\README.md`. Do not copy/build indexes, add production configuration, modify archives, or expose search publicly. [FR-001, FR-002, FR-008, FR-014, FR-018, SC-011]

**Checkpoint**: Pages/files are navigable with either archived UI or a bounded fallback,
and internal embedded search is implemented without producer-specific logic, a richer
catalog/custom reader, or a public search interface. Witness acceptance remains required.

---

## Phase 5: User Story 3 - Set Up and Maintain Household Access (Priority: P3)

**Goal**: Documented local Docker and Helm/NFS operation with correct health reporting,
same-archive recovery, fresh full restarts, and optional existing-controller ingress.
**Independent Test**: Follow the documented setup with a fixture, confirm readiness
and an anonymous page/download, then demonstrate missing-source failure, restoration,
replacement detection, and manual/automatic fresh startup. With authorized cluster
access, open the configured hostname from a household device outside the cluster.

### Tests for User Story 3

- [X] T033 [P] [US3] Add lifecycle/management tests in `internal\supervisor\recovery_test.go` and `internal\server\health_test.go` for startup/metadata failures, lost/stalled source access, same-file NFS restoration, changed-file latching through reader-child restart, independent health/readiness, freshness expiry, and shutdown. Cover both manual/automatic full restart with current environment, new generation/cursor invalidation, no persisted fingerprint, and no duplicate/stuck helper or reader. [FR-007, FR-008, FR-009, SC-006]
- [X] T034 [P] [US3] Add chart schema/render checks in `tests\integration\helm-values.ps1` for missing NFS/image/hostname values, absolute/escaping archive paths, valid spaces/Unicode, derived read-only mount, management-port exclusion, disabled/enabled ingress, existing class/TLS secret settings, root Prefix routing, and no authentication/path rewrite/controller installation. Keep generated values/output disposable and do not contact/provision production storage. [FR-009, FR-010, FR-013, FR-015, FR-016]

### Implementation for User Story 3

- [X] T035 [US3] Implement periodic source/private-reader checks and recovery in `internal\supervisor\recovery.go` using 15-second/default probe interval, five-second/default deadline, 1-30 second backoff, prioritized/coalesced probes, and freshness expiry at interval plus timeout. Recover only the same archive within an instance; latch a detected replacement and retain blocked processes. Preserve "Every full restart, manual or automatic, discards this fingerprint, rereads the environment, and opens the currently configured archive as a fresh bootstrap." No archive-health-triggered controller restart or inode-only rejection after NFS remount. [FR-008, SC-006]
- [X] T036 [US3] Implement management `/healthz`, `/readyz`, and `/status` in `internal\server\health.go`, separating responsive controller liveness from verified source/reader readiness and reporting sanitized state/failureCode/lastProbeTime. Permit empty/no-main readable archives to become ready; log categorized transitions, expose no source/configuration/private endpoints or progress API. [FR-007, FR-008, FR-013]
- [X] T037 [US3] Integrate management listeners, shared helper scheduling, source/reader recovery, and graceful shutdown into `cmd\zimweb\main.go`; preserve T031's internal search binding, read configuration on every new process, gate content/fallback/search operations on current readiness, and keep startup/liveness responsive while NFS helper I/O is blocked. Run focused lifecycle/HTTP checks, distinguishing reader-child recovery from fresh manual/automatic full startup and retaining search capability reset on reader restart. [FR-008, FR-009, FR-015, FR-016, FR-018, SC-006, SC-011]
- [X] T038 [US3] Create `charts\zimweb\Chart.yaml`, `charts\zimweb\values.yaml`, and `charts\zimweb\values.schema.json` for NFS server/export/relative archive, explicit image, and optional `ingress.enabled`/`className`/`host`/`tls.secretName`. Reject missing/escaping storage/image settings and enabled ingress without hostname; default ingress disabled and optional empty TLS secret to HTTP, never to a Gutenberg-specific location or identity integration. [FR-009, FR-010, FR-014, FR-016]
- [X] T039 [US3] Implement `charts\zimweb\templates\deployment.yaml` and `charts\zimweb\templates\_helpers.tpl` deriving `ZIMWEB_ARCHIVE_PATH` under read-only `/archives`, one replica, non-root/capability-free/read-only runtime and narrow writable temp volumes, explicit image, and separate responsiveness startup/liveness versus archive readiness probes. No archive copy, NFS privileges, or external storage provisioning. [FR-002, FR-008, FR-010, FR-015]
- [X] T040 [US3] Implement `charts\zimweb\templates\service.yaml`, `charts\zimweb\templates\ingress.yaml`, and `charts\zimweb\templates\NOTES.txt`: Service publishes only 8080; optional `networking.k8s.io/v1` Ingress uses existing class, root Prefix path, configured hostname and existing TLS secret. Preserve entry paths without rewriting/authentication, never publish 8081/install a controller, and explain operator-owned DNS/TLS/network restrictions and fresh rollout behavior. [FR-010, FR-011, FR-013, FR-016]
- [X] T041 [US3] Document implemented Helm/NFS/optional hostname setup, existing DNS/controller/TLS prerequisites, anonymous access, value validation, health distinctions, fresh versus child restarts, same-file recovery, source immutability, and hard-NFS stall limits in `docs\deployment.md`; include accurate Mermaid architecture/lifecycle diagrams, not planned behavior presented as tested. [FR-010, FR-011, FR-016, SC-005, SC-006]
- [X] T042 [US3] Document local Docker read-only file binds, environment/bootstrap semantics, native helper build/testing, page-versus-download MIME behavior, fallback pagination, internal embedded-search checks and unavailable-index behavior, and troubleshooting in `README.md` and `docs\development.md`. Explain the bundled Kiwix process, no database/index-build requirement, test-only witness selector, and deferred public search UI. Use the supplied Windows archive path only as an example; explain container recreation when changing stored Docker environment and link to Helm/NFS instructions. [FR-009, FR-011, FR-014, FR-015, FR-016, FR-017, FR-018, SC-005, SC-011]
- [ ] T043 [US3] Run chart checks and authorized Kubernetes/NFS/hostname acceptance with operator-provided accessible image, cluster, export, controller and DNS; record actual anonymous outside-cluster page/download, readiness/liveness, manual/automatic restart, storage-loss/recovery/replacement, and management isolation in `docs\acceptance.md`. Port-forward alone cannot prove household access; missing prerequisites remain blocked, and external storage/controller provisioning or image publishing requires explicit approval. [FR-008, FR-010, FR-015, FR-016, FR-017, SC-005, SC-006, SC-009]

**Checkpoint**: All three stories are implemented; real cluster and household
acceptance may still be blocked pending access or participants.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Complete required shared evidence and release checks, not speculative polish.

- [X] T044 [P] Add bundled Kiwix/libzim/static dependency and helper license notices plus corresponding-source/distribution guidance in `docs\licenses.md`; preserve matching materials/source references in `Dockerfile` for the pinned native builds without embedding archive contents.
- [X] T045 Add and run the four-reader exercise in `tests\integration\concurrency_test.go` against fixtures and the actual large archive, with four readers each completing at least ten actions during ten minutes and zero unexpected failures/mix-ups; record measured memory/per-reader results in `docs\acceptance.md` and distinguish automated clients from household browsing participants. Do not impose a four-user connection cap. [FR-006, FR-014, SC-002, SC-003]
- [ ] T046 Complete the ten-distinct-book/assets/links sample, alternate-source archive, anonymous exact-byte EPUB/binary download, bounded fallback, no-extraction/immutable-source, internal Go-adapter search checks on the indexed witness and indexless fixture, and internet-disconnected-with-NFS-reachable exercises in `specs\001-browse-zim-books\quickstart.md`; record actual results and outstanding blocks in `docs\acceptance.md`. Native-only search evidence does not satisfy SC-011. Fixtures cannot replace the 221 GB witness or real household/cluster evidence. [FR-001, FR-002, FR-012, FR-014, FR-016, FR-017, FR-018, SC-001, SC-004, SC-007, SC-008, SC-009, SC-010, SC-011]
- [ ] T047 Run `gofmt`, focused Go tests/vet, Linux integration/race, native compilation/protocol/static-link/runtime smoke, Helm lint/render, and amd64/arm64 build/execution checks for `cmd\zimweb\`, `internal\`, `native\zimweb-archive\`, `tests\integration\`, `charts\zimweb\`, and `Dockerfile`; fix only implementation-caused issues and record unavailable architecture/tooling as blocked in `docs\acceptance.md`, not passing.
- [ ] T048 Reconcile `README.md`, `docs\development.md`, `docs\deployment.md`, `docs\browser-acceptance.md`, and `specs\001-browse-zim-books\quickstart.md` with implemented commands/environment, native build, MIME/download/fallback behavior, internal search/no-index behavior, anonymous hostname access, and fresh restart evidence. Keep Mermaid accurate, preserve public-search-UI deferral, and remove unsupported claims or stale browsing-unavailable/persisted-fingerprint/S3/progress instructions. [FR-011, FR-018, SC-005, SC-011]

**Release gate**: Required checks must pass before claiming the corresponding
capability. Do not mark a blocked acceptance task complete merely because a procedure
exists. Obtain reviewer evaluation of custom checklists; implementation must not
approve or change their checkbox state on the reviewer's behalf.

---

## Dependencies & Execution Order

### Phase Dependencies

Setup precedes foundation. Every story depends on completed foundation. US2 and
US3 reuse US1's content service; final US3 entry-point wiring follows US2's root wiring
to avoid conflicting `main.go` changes. Tests/browser criteria/chart preparation can
start after foundation. Each story has an independent acceptance procedure, not an
independent implementation of its shared runtime.
External acceptance tasks T020/T028/T043 can be blocked without preventing unrelated
code/document preparation; they must not be marked complete merely to advance.

### Task Dependencies

The table lists every task's direct prerequisites; transitive prerequisites are
implied by the graph, not task numbering. T005 and T009 together imply completion
of the whole foundation. Shared-file edits, especially `main.go`, `Dockerfile`,
native `main.cpp`, and `docs\acceptance.md`, must be serialized even where logical
acceptance prerequisites differ. `[P]` never overrides these file boundaries.

| Task(s) | Direct prerequisites |
|---------|----------------------|
| T001, T002 | None |
| T003 | T001, T002 |
| T004, T005 | T003 |
| T006 | T005 |
| T007 | T004, T006 |
| T008 | T007 |
| T009 | T004, T007, T008 |
| T010, T011, T012, T013 | T005, T009 |
| T014 | T011 |
| T015 | T010, T013, T014 |
| T016, T017 | T012, T015 |
| T018 | T016, T017 |
| T019 | T005, T012, T018 |
| T020 | T019 |
| T021, T022, T023 | T005, T009 |
| T024 | T006, T021 |
| T025 | T007, T008, T024 |
| T026 | T014, T018, T022, T025 |
| T027 | T019, T026 |
| T028 | T023, T027 |
| T029 | T005, T009 |
| T030 | T016, T029 |
| T031 | T008, T009, T027, T030 |
| T032 | T019, T031 |
| T033, T034 | T005, T009 |
| T035 | T009, T033 |
| T036 | T008, T017, T033 |
| T037 | T031, T035, T036 |
| T038 | T034 |
| T039 | T037, T038 |
| T040 | T039 |
| T041 | T037, T040 |
| T042 | T032, T037 |
| T043 | T027, T034, T041, T042 |
| T044 | T003, T024 |
| T045 | T019, T027, T032, T037, T044 |
| T046 | T020, T028, T032, T043, T045 |
| T047 | T044, T045, T046 |
| T048 | T047 |

### User Story Dependencies

```mermaid
flowchart LR
    S[Setup] --> F[Foundation]
    F --> U1[US1: Direct reading MVP]
    F --> U2P[US2: Tests and browser criteria]
    F --> U3P[US3: Tests and chart inputs]
    U1 --> U2[US2: Browsing and internal search]
    U2P --> U2
    U2 --> U3[US3: Operational and hostname integration]
    U3P --> U3
    U1 --> A[Shared acceptance and release checks]
    U2 --> A
    U3 --> A
```

### Within Each User Story

Focused tests precede the related implementation. Runtime integration precedes
actual acceptance. Documents describe implemented behavior, not unchecked proposals.
Do not modify source archives to manufacture failure tests; use named disposable
fixtures. Do not publish images or change external storage without explicit approval.

---

## Parallel Example: User Story 1

After foundation, T010/T011/T012 test files and T013 catalog implementation/tests
may be authored together. T014 waits for MIME tests; T015 waits for path tests,
catalog discovery, and MIME policy. Do not edit or rebuild the Dockerfile concurrently
with its runtime/test/license packaging changes.

## Parallel Example: User Story 2

After foundation, T021 native-list tests, T022 root/cursor tests, and T023 browser
criteria and T029 search-adapter contract tests may proceed together. T024 extends the existing native helper only after
T006/T021; T026 waits for listing/cursors and the US1 runtime. Native `main.cpp` edits
and shared root/proxy/main wiring are not parallel tasks.
T030 waits for search tests and URL translation; T031 follows root wiring, and T032
verifies the callable backend without a public search endpoint.

## Parallel Example: User Story 3

After foundation, T033 lifecycle/management tests and T034 chart cases may proceed
together. After their listed dependencies, T035 recovery and T036 management health
have separate files; T038 chart inputs can proceed separately. T037 waits for US2
entry-point wiring, and chart deployment/hostname acceptance waits for runtime and
operator prerequisites. Never edit `docs\acceptance.md` concurrently.

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete setup and foundation.
2. Complete US1 anonymous direct reading/downloads, explicit errors, and local Docker integration.
3. Demonstrate known-entry access and linked downloads against read-only fixtures and the witness.

This is a reading MVP, not permission to skip the required Helm/NFS, recovery,
documentation, and large-archive/four-reader acceptance for full feature delivery.

### Incremental Delivery

1. Add archive navigation, bounded fallback listing, and internal embedded search with
   explicit no-index behavior; keep public search UI separately scoped.
2. Add health/recovery, fresh full restarts, Helm NFS/optional ingress, and operator documentation.
3. Complete fixture, real-archive, household, cluster, platform, and license checks.

### Parallel Team Strategy

Use the explicit graph and file ownership above. Parallel test/document preparation
does not bypass the foundation gate, runtime prerequisites, or reviewer checklist gate.

## Notes

- 48 tasks: setup 3, foundation 6, US1 11, US2 12, US3 11, cross-cutting 5.
- 14 tasks have `[P]` markers; additional separate-file work is described by dependencies.
- The 31 custom readiness-checklist items remain reviewer-owned and unchecked until
  an authorized review; task generation does not evaluate them.
- Every full restart is approved fresh bootstrap, including automatic restarts;
  only within-instance reader recovery retains the file fingerprint. Compatibility
  follows the packaged reader for complete single files, not producer-specific rules.
- No application source, chart, archive, or deployment is created by this command;
  this task artifact is regenerated and the plan's task-generation status is refreshed.
