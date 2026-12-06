# Feature Specification: Serve ZIM Archives

**Feature Branch**: Not created; this workspace is not a Git repository.

**Created**: 2026-12-05

**Status**: Draft

**Input**: User description: "Build the initial household web app to browse and read books
directly from the approximately 200 GB Project Gutenberg English-language ZIM archive without
full extraction, supporting up to four concurrent users, containerized deployment to Kubernetes,
and maintained documentation with Mermaid diagrams."

## Clarifications

### Session 2026-12-05

- Scope update: Serve any compatible ZIM archive generically; Gutenberg is the initial
  large-archive acceptance witness, not an application-specific implementation target.
- Storage decision: Serve from a read-only filesystem path, normally mounted from NFS.
  S3 support is dropped entirely; no upload, object-store adapter, or staging workflow.
- Deployment decision: Supply NFS server, export path, and relative ZIM filename as
  Helm values. The chart configures a read-only Kubernetes mount and the app's file path.
- UX decision: No progress bar is required because no archive-copying workflow remains.
- Q: Should the first version display the archive's existing book pages and listings,
  or provide a new browsing and reading interface? -> A: Reuse the archive's existing
  listings and book pages; use a simple entry listing when its home page is unusable,
  without adding a custom reading interface.
- Q: If the archive becomes unavailable and is later restored, should the application
  require a restart or resume serving automatically? -> A: Automatically resume when
  access to the same archive is restored; replacing the archive still requires a restart.
- Access clarification: Readers are anonymous; no login, account, or user identity
  is required for browsing, viewing pages, or downloading archived files.
- Restart clarification: Every application restart, including an automatic restart,
  is a fresh bootstrap that rereads deployment environment variables and opens the
  currently configured archive. No archive-file fingerprint persists across restarts.
- Content clarification: Display archived web pages and provide download links for
  archived ebooks and other files that are not browser-viewable; no custom ebook reader.
- Q: If a ZIM lacks a usable home page, should the app provide a simple list of its
  pages and downloadable files? -> A: Yes; reuse archive navigation when available and
  provide a simple page/file listing as the fallback.
- Q: How should family members reach the application running in Kubernetes? -> A: The
  Helm chart optionally configures a household hostname through an existing ingress
  controller, without adding authentication or installing new routing infrastructure.
- Search scope update: Reuse an archive's existing embedded index for an internal
  content-search capability. Do not copy or rebuild the index or require a separate
  search database. A public search interface and reader-shell/navigation changes
  remain separately scoped.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Read an Archived Book (Priority: P1)

A family member opens a link to an archived book and reads its content in a web browser,
including the images, formatting, and linked sections that are available in the archive.
The first version displays the archived book page rather than a custom reading interface.

**Why this priority**: Reading existing content is the central value of the application,
even before a browsing entry point is available.

**Independent Test**: Open a known book address from a representative archive and follow
its available internal links. Verify readable content and archived supporting assets without
requiring a browsing interface.

**Acceptance Scenarios**:

1. **Given** a readable configured archive and a known book address, **When** a reader opens
   that address, **Then** the archived content is displayed as readable browser content.
2. **Given** a book with archived images and styles, **When** the reader opens it,
   **Then** those supporting assets load from the archive without requiring internet access.
3. **Given** a book with a link to another archived section or entry, **When** the reader
   follows it, **Then** the linked content opens within the application; same-page section
   links navigate to the intended section.
4. **Given** four family members using different book addresses, **When** they read and
   navigate concurrently, **Then** each receives the requested content without another
   reader's navigation changing their page.
5. **Given** an address that does not identify an archived entry, **When** a reader opens it,
   **Then** they receive a clear not-found message rather than unrelated content or an
   apparently successful blank page.
6. **Given** an archived page links to an EPUB or another non-browser-viewable file,
   **When** an anonymous reader follows that link, **Then** the file is offered as a
   download with a usable filename and unchanged archived bytes.
7. **Given** a reader has no account or session, **When** they request a page or file,
   **Then** no login or identity setup is required.

---

### User Story 2 - Browse the Archive and Choose a Book (Priority: P2)

A family member visits the application, browses the archive's available entry page and
listings, or a simple fallback entry listing, and selects a page to view or a file to
download without knowing its address in advance.
An internal content-search capability prepares indexed archives for a future search
interface without adding a public search page in this scope.

**Why this priority**: Browsing makes the collection useful to family members who do not
already have direct links.

**Independent Test**: Visit the application entry point with an archive containing book
listings. Follow its listing navigation and choose a book without manually entering an
archive-entry address.
The internal search capability is independently checked with an indexed archive,
a no-match query, and an archive without a usable index.

**Acceptance Scenarios**:

1. **Given** the intended archive is available, **When** a reader visits the application
   entry point, **Then** they see the archive's entry page or an explicit browsing entry
   point that leads to its book listings.
2. **Given** an archived listing containing identifiable book links, **When** the reader
   chooses one, **Then** the corresponding book opens for reading.
3. **Given** a reader has opened a book from a listing, **When** they use browser Back,
   **Then** they can return to the listing and choose another book.
4. **Given** an archive has no home page, or its home page is unreadable or not
   browser-viewable, **When** a reader visits the application entry point, **Then** they
   see a simple listing of its addressable pages and files, using available titles or
   entry paths, with navigation through the listing and links for viewing or downloading.
5. **Given** a fallback listing contains a page and a non-browser-viewable file,
   **When** a reader selects each link, **Then** the page displays and the file downloads.
6. **Given** no addressable content entries are available, **When** the fallback listing
   opens, **Then** it explicitly reports that the archive contains no browsable content.
7. **Given** a configured archive has a usable embedded search index, **When** an
   internal consumer searches for known indexed content, **Then** matching results
   identify archived entries with usable addresses and available titles.
8. **Given** an archive has no usable embedded search index, **When** an internal
   consumer searches, **Then** search is explicitly unavailable while healthy
   browsing and direct content access remain available.
9. **Given** a usable index has no matches for a query, **When** an internal consumer
   searches, **Then** an explicit zero-match result is returned, distinct from search
   unavailability or failure.

---

### User Story 3 - Set Up and Maintain Household Access (Priority: P3)

The homelab operator uses the project documentation to provide an existing archive,
start the application, make it available to the family, and diagnose configuration or
archive-access failures.

**Why this priority**: Reproducible operation is necessary for sustained family use, but
does not add a new reading capability.

**Independent Test**: Follow the documented setup with a representative archive, confirm
readiness and a known entry, then repeat with a missing or unreadable archive and verify
that the operator can identify the problem.

**Acceptance Scenarios**:

1. **Given** an existing archive and a supported environment, **When** the operator follows
   the local and container setup instructions, **Then** the application becomes available
   without extracting the full archive or modifying its contents.
2. **Given** a Kubernetes cluster and storage accessible to it, **When** the operator follows
   the Helm deployment instructions with the NFS server, export path, ZIM filename,
   and optional household hostname routing through an existing ingress controller,
   **Then** family members can access the application anonymously without copying the archive,
   and the operator can verify that the configured archive is usable.
3. **Given** the configured archive is missing, unreadable, or invalid, **When** the
   application starts, **Then** it does not report itself ready to serve the archive,
   and the operator receives a diagnostic identifying the failure category.
4. **Given** a working deployment, **When** the application is restarted with the same
   archive configuration, **Then** it serves the same book addresses without importing
   the collection again or requiring readers to recreate personal state.
5. **Given** the operator consults the documentation, **When** they review configuration,
   storage, readiness, and troubleshooting guidance, **Then** the instructions describe
   supported behavior and the Mermaid diagrams agree with that behavior.
6. **Given** a running application has detected loss of archive access, **When** access
   to the same archive is restored, **Then** reading and archive readiness recover
   automatically without an operator restart.
7. **Given** access was lost and a different archive appears at the configured location,
   **When** the application attempts recovery, **Then** it remains archive-unready and
   tells the operator a restart is required before serving the replacement.
8. **Given** the configured archive or deployment settings have changed, **When** the
   application restarts for any reason, **Then** it rereads the environment settings and
   opens the currently configured archive without a persisted fingerprint blocking startup.

---

### Edge Cases

- A missing, unreadable, unsupported, or invalid archive prevents archive readiness and
  produces an operator-visible diagnostic.
- An archive that becomes inaccessible during use causes explicit request failures and
  loss of archive readiness rather than successful-looking empty responses. Restoring
  access to the same archive triggers automatic recovery; a different archive at the
  same location is a replacement and is served only after a full application restart,
  whether manual or automatic.
- A corrupt entry produces an explicit retrieval failure without being confused with a
  missing entry; unaffected readable entries remain accessible when the archive reader
  can safely continue.
- Book addresses containing spaces, non-ASCII characters, or escaped characters resolve
  to the intended entries without being interpreted as access to unrelated host files.
- Archived redirects resolve to their targets; missing targets and redirect loops produce
  explicit failures rather than unbounded navigation.
- Missing supporting assets produce not-found responses while available book text
  remains readable.
- Links to external websites remain distinguishable as external destinations; the
  application does not promise to archive or make those destinations available offline.
- Non-browser-viewable content, including EPUB ebooks, is offered as a download;
  no conversion or embedded ebook reader is required.
- Four readers may request the same book or different books at the same time.
- Archive replacement is an operator action requiring a documented restart; hot
  replacement and simultaneous access to multiple archives are outside this feature.
- Embedded indexes may cover only some archived entries. Search does not replace
  complete browsing, and absence of an index does not prevent healthy archive serving.
- Search failures and results from a previous archive-reader session must not be
  reported as successful current-session results or empty matches.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The application MUST serve content from one operator-configured ZIM archive
  without full archive extraction, a duplicate expanded content tree, or loading the
  entire archive into memory. On-demand decompression of archive blocks is permitted.
- **FR-002**: The application MUST keep the archive read-only and MUST NOT modify it
  during startup, browsing, reading, or shutdown.
- **FR-003**: Readers MUST be able to open known addresses for browser-readable archived
  books and entries, including addresses containing spaces and non-ASCII characters.
- **FR-004**: The application MUST serve archived supporting assets and preserve usable
  links between archived entries, same-page sections, and resolvable archived redirects.
- **FR-005**: Readers MUST have a browsing entry point leading to the archive's available
  navigation and be able to select a page or file without knowing its entry address.
  The first version MUST reuse the archive's home page, listings, and content pages.
  If its home page is absent, unreadable, or not browser-viewable, the application MUST
  provide a simple navigable listing of addressable content entries, displaying available
  titles or entry paths and links to view pages or download files. Large listings MUST
  support moving between bounded pages rather than loading the whole list at once.
  An empty listing MUST explicitly report that no browsable content is available.
  A richer catalog and a custom reading interface remain outside scope.
- **FR-006**: The application MUST support at least four simultaneous readers browsing
  and reading the same or different books without interference between their navigation.
- **FR-007**: Missing entries and assets MUST produce explicit not-found responses.
  Unreadable entries, redirect loops, and archive-access failures MUST produce explicit
  failure responses and operator-visible diagnostics where operator action is needed.
- **FR-008**: The application MUST report archive readiness only when the configured
  archive is open and its metadata is readable. It MUST cease reporting archive readiness
  after detecting loss of archive access; it MUST NOT imply that every entry was checked.
  After runtime loss of access, it MUST automatically retry access and restore reading
  and archive readiness when the same archive is accessible and readable again.
  Within a running application instance, a detected replacement MUST require a restart
  before it is served. Every full application restart MUST reread the deployment
  environment and open the currently configured archive, whether that restart is manual
  or automatic. No stored fingerprint or previous-instance state may prevent that
  fresh bootstrap. Loss of access, recovery, and replacement detection MUST be
  operator-visible. A reader-child restart within the same application instance is
  not a full application restart.
- **FR-009**: Operators MUST be able to select the archive location and deployment-specific
  settings without editing application source.
- **FR-010**: Delivery MUST include a containerized application and documented Kubernetes
  deployment through a Helm chart. Operators MUST be able to supply the NFS server,
  export path, and relative ZIM filename as chart values; the chart MUST configure
  read-only archive storage and pass the mounted file path to the application.
  The archive MUST remain separate from the image and application releases.
  The chart MUST optionally configure hostname-based reader access through an existing
  ingress controller, with operator-supplied hostname and routing settings. It MUST NOT
  install an ingress controller or introduce reader authentication.
- **FR-011**: Documentation MUST cover local setup, configuration, archive mounting,
  container operation, Kubernetes deployment, readiness verification, restart and archive
  replacement, automatic recovery after temporary loss of access, and troubleshooting.
  It MUST explain anonymous reader access, page-versus-download behavior, navigation
  fallback, and configuring a household hostname through an existing ingress controller.
  Architecture and workflow diagrams MUST use Mermaid.
- **FR-012**: Archived text, assets, and internal navigation MUST be usable without internet
  access after deployment when those resources are present in the archive. External links
  MUST remain external and are excluded from this offline guarantee. Access to configured
  NFS storage is a separate required dependency and remains available during this check.
- **FR-013**: Archive-entry requests MUST be confined to configured archive content and
  MUST NOT expose unrelated host files or operator configuration.
- **FR-014**: Archive serving MUST work through ZIM capabilities rather than special cases
  for individual books, archive producers, languages, or filenames. Any compatible ZIM
  MUST be configurable without source changes; books are the initial use case, not a
  restriction on archived content. Acceptance MUST use a representative archive from a
  different content source and the intended approximately 200 GB Gutenberg archive,
  including a four-reader exercise. Supported input is a complete single ZIM file
  readable by the packaged archive reader; unsupported or invalid archive formats MUST
  produce explicit errors, not format-specific application workarounds.
- **FR-015**: The application MUST serve directly from an operator-provided read-only
  filesystem path, including a runtime-mounted NFS share. S3 serving, uploads, staging,
  and application-managed NFS mounting are outside scope.
- **FR-016**: Browsing, page viewing, and archived-file downloads MUST allow anonymous
  access without accounts, authentication, or user-session provisioning.
- **FR-017**: The application MUST display archived web pages and serve their supporting
  assets. Linked non-browser-viewable entries, including EPUB ebooks and unknown binary
  formats, MUST be offered as downloads with usable filenames and unchanged bytes.
  Browser-viewable resources retain their appropriate content types. The application
  MUST NOT require an ebook conversion pipeline or a custom ebook reader.
- **FR-018**: The application MUST provide an internal content-search capability using
  the configured archive's existing embedded index when usable. Results MUST identify
  indexed archived entries with usable addresses and available titles, with optional
  plain-text snippets and bounded result pages. Search MUST be confined to the current
  configured archive and distinguish zero matches, unavailable search, invalid requests,
  and execution failures. Missing or unusable search indexes MUST NOT disable otherwise
  healthy browsing or direct content access. Search MUST NOT require index extraction,
  rebuilding, a separate search database, or a persistent searchable content copy.
  A public search interface and changes to public archive routing are outside this scope.

### Key Entities *(include if feature involves data)*

- **Archive**: The operator-provided ZIM file, identified by its configured location and
  an archive-file fingerprint, with available metadata, an access/readiness state,
  and a collection of entries. The fingerprint distinguishes restoration from replacement
  only within the current application instance; it is unrelated to reader identity and
  is not retained across full application restarts.
- **Archived Entry**: Addressable content within the archive, with an entry identifier,
  content type, available title, and content or redirect target.
- **Book**: A reader-facing work represented by one or more archived entries and any
  supporting assets; displayed titles and other descriptive data come from the archive.
- **Browsing Entry Point**: The archive's entry page or available listing navigation that
  connects readers to pages and files, or a simple fallback entry listing when the home
  page is unusable.
- **Operator Configuration**: Deployment-specific archive location and operational
  settings, separate from archive content and application releases.
- **Search Result Page**: A bounded set of matches from the current archive's embedded
  index, with entry addresses, available titles, optional snippets, and a distinction
  between valid results, zero matches, unavailable search, and failure.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: On the intended approximately 200 GB archive, a documented sample of at least
  ten distinct browser-readable books opens successfully, with all sampled archived
  supporting assets, internal entry links, section links, and redirects functioning.
  The sample MUST include each of those resource types when present in the archive.
- **SC-002**: Four readers each complete at least ten book-opening or internal-navigation
  actions during one ten-minute concurrent session on the intended archive, with zero
  unexpected retrieval failures or cross-reader content mix-ups.
- **SC-003**: At least three of four household testers can start at the application entry
  point, select a book, read it, and return to a listing without assistance within two
  minutes, using the intended archive's available browsing navigation.
- **SC-004**: Setup and the reading exercise require zero full-archive extraction operations
  and zero archive-content modifications. Verification records demonstrate that no
  duplicate expanded content tree or whole-archive memory load is required.
- **SC-005**: An operator unfamiliar with the implementation can follow the documentation
  to establish access, verify readiness, open a known book, and repeat those checks after
  a restart in each documented deployment mode, without undocumented setup steps.
  In the Kubernetes hostname-routing exercise, a household device outside the cluster
  MUST open the configured hostname and view archived content without logging in.
- **SC-006**: All deliberate missing-archive, unreadable-archive, invalid-archive,
  missing-entry, and redirect-loop checks produce the specified visible failure, and
  startup archive failures never produce an archive-ready status. A runtime-access-loss
  check demonstrates automatic recovery after the same archive becomes readable again,
  without restarting. A replacement-at-the-same-location check remains archive-unready
  until a full application restart, after which the replacement's known entry can be
  opened. Both manual and automatic restart checks reread current deployment settings
  without being blocked by a previous instance's archive-file fingerprint.
- **SC-007**: Archived content remains readable during an internet-disconnected reading
  exercise, with zero attempted external fetches required for the sampled archived
  text, supporting assets, and internal navigation. Connectivity to the configured
  NFS storage remains available; the offline guarantee excludes that dependency.
- **SC-008**: A compatible non-Gutenberg ZIM's main entry, a known content entry, and its
  available supporting assets can be opened using configuration changes alone, with
  no producer-specific application logic.
- **SC-009**: Without logging in, a reader can browse archived navigation, view an
  archived web page, and download a linked EPUB and a linked unknown binary fixture.
  Both downloads have usable filenames and match the archived source bytes exactly;
  neither requires an in-browser ebook reader.
- **SC-010**: A fixture without a usable home page presents a fallback listing from
  which an anonymous reader can open an archived web page and download a file without
  knowing either entry address. A multi-page fixture supports moving between listing
  pages, and an empty fixture reports that no browsable content is available.
- **SC-011**: Documented internal-search checks demonstrate all three cases: a known
  indexed-content query returns a matching entry whose address opens the corresponding
  archived content; a no-match query explicitly returns zero matches; and an indexless
  archive explicitly reports unavailable search while a known entry and its browsing
  listing remain usable. Invalid, failed, and stale-session searches are not reported
  as successful results or zero matches. Checks require zero archive modifications,
  index extraction operations, or index-building operations.

## Assumptions

- The operator already possesses the archive and is responsible for making its storage
  accessible as a read-only filesystem path. Archive downloading, copying, generating,
  and updating are outside scope. S3 support is explicitly dropped, not deferred within
  this implementation plan.
- The initial deployment serves one archive on a trusted household network. Public
  hosting and per-user permissions are outside scope; all reader access is anonymous.
  The operator is responsible for restricting network access to household users.
  Optional hostname routing requires an existing ingress controller and household name
  resolution; installing those network dependencies is outside the application scope.
- Browsing reuses archive-provided navigation when its home page is usable, otherwise
  providing only a simple entry listing. A richer catalog, custom reading interface,
  custom title/author search, recommendations, bookmarks, and saved reading progress
  are outside scope. Internal reuse of an existing embedded content-search index is
  included; public search UI, iframe/tree browsing, new reader-shell origins, archive
  crawling, and creating or importing a separate search index remain outside scope.
- The intended archive is expected to contain browser-readable books and usable listing
  navigation. Its actual entry structure, asset types, and redirect behavior must be
  inspected during planning; intended-archive browsing acceptance requires exercising
  that archive's navigation rather than relying only on fallback fixtures.
- Readers use current desktop or mobile web browsers and have access to the homelab
  network. Specialized readers for non-browser formats are not included.
- The operator supplies sufficient local or cluster-accessible storage for the archive
  and an environment able to read it, normally through NFS. No full local copy or
  expanded-content import is assumed or permitted.
- The concurrency target is four users, not an enforced four-user cap. High-concurrency
  tuning and distributed infrastructure are not required without a demonstrated need.
- Acceptance uses constitution v1.0.0. Small representative fixtures support repeatable
  checks, but cannot substitute for the required intended-archive and household-use checks.
  Missing archive or cluster access must be recorded as blocked verification, not success.
