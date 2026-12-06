# HTTP Contract

## Reader origin: port 8080

Only GET and HEAD are supported; other methods return 405 with `Allow: GET, HEAD`.
Every reader-origin path represents archive content, including paths named `healthz`
or `search`. Operational endpoints live on a different origin/port. Reader access is
anonymous: no account, login, identity-provider redirect, or application session cookie.

| Request | Result |
|---------|--------|
| `/` with usable HTML main entry | Resolve main entry and redirect to its public path |
| `/{entry-path}` | Corresponding archived content |
| `/` without usable main entry | 200 fallback page/file listing; direct entries remain usable |
| `/?cursor={cursor}` in fallback mode | Next bounded entry page |
| Malformed / out-of-range fallback cursor | 400 with explanation |
| Previous-instance fallback cursor | 409 with a link to restart browsing at `/` |
| Missing entry/asset | 404 |
| Invalid address/encoding | 400 |
| Unreadable entry / redirect loop | Explicit failure, not empty success |
| Archive not ready | 503 with sanitized explanation |
| Helper queue full, blocked, or listing deadline expired | 503 with `Retry-After: 1` |

Preserve MIME types, archived bytes, query strings, fragment navigation, supported
range/conditional responses, and HEAD semantics. Stream bodies; never extract an
archive or rewrite its HTML. Kiwix's overlay is disabled.
Disable Go transport's automatic decompression; retain upstream encoding negotiation
and `Content-Encoding` transparently. A saved download must match the unencoded
archived payload, including when the browser decodes a negotiated wire encoding.

## Viewing and downloads

Parse MIME types using the standard library, ignoring case and parameters for
classification but preserving valid upstream `Content-Type` values in responses.
One Go policy is shared by proxy headers and fallback View/Download labels:

| MIME type / category | Behavior |
|----------------------|----------|
| `text/html`, `application/xhtml+xml`, `text/plain` | Browser view |
| `application/pdf`, `application/json`, `application/xml`, `text/xml` | Native browser handling; no custom renderer |
| `image/*`, `audio/*`, `video/*` | Preserve browser media/asset handling |
| `text/css`, `text/javascript`, `application/javascript`, `application/x-javascript`, `application/wasm` | Preserve resource delivery |
| `font/*`, `application/font-woff`, `application/vnd.ms-fontobject`, `application/x-font-ttf`, `application/x-font-opentype`, `application/x-font-woff` | Preserve font delivery |
| `application/epub+zip`, `application/octet-stream`, other unrecognized types | File download |

For downloadable 200/206 responses and equivalent HEAD responses, add
`Content-Disposition: attachment` with a sanitized path-basename filename encoded
using `mime.FormatMediaType`; preserve Unicode through the standard extended filename
encoding. Never use an entry title as an unsanitized header. Add `nosniff` to attachment
responses. Do not turn 404/5xx/416 error bodies into successful-looking file downloads.
Missing/malformed upstream MIME headers produce an explicit upstream/protocol error
and diagnostic, not silent successful content classification.
Preserve Content-Length, range/conditional behavior, and payload bytes. No extension
or producer special cases; no conversion, embedded EPUB reader, or reserved download URL.
Existing archive-authored ebook links automatically download on their ordinary paths.

Map each public encoded entry path to the discovered private Kiwix content prefix.
Preserve RawPath consistently and do not double-decode, clean, or interpret the
address as a host filesystem path. Retain trailing slashes when present.

Translate only redirects targeting the expected private Kiwix origin/content prefix
back to public root-relative entry paths, retaining query/fragment. Do not forward
private hostnames, ports, or unrelated internal endpoints to readers. Legitimate
external destinations stay external. Do not follow redirects within the proxy.

The private catalog is used for prefix discovery and reader metadata checks, not
per-entry browsing; it is not public. Unknown reader paths must not invoke Kiwix search/catalog
handlers. The pinned libzim reader bounds ordinary redirect resolution to 50 hops and
fails on an unresolved redirect. Verify visible HTTP failure mapping against fixtures;
no duplicate Go archive redirect parser or HTML rewriting is planned.

The approved embedded-search adapter calls private Kiwix search intentionally;
this is separate from archive-path proxying. Its
[internal contract](configuration-and-storage.md#private-kiwix-search-interface)
does not reserve a public `/search` route or expose the private Kiwix UI/catalog.
Public search UI routing is outside this integration-only plan update.

## Fallback navigation

Use the native helper to resolve the main entry, including the library's special main
entry handling, within 16 redirect hops. HTML/XHTML plus a successful bounded initial
payload read selects archive navigation. Missing, non-HTML, corrupt, or looping main
entries select fallback and are categorized in operator diagnostics. A detected later
main payload failure selects fallback on the next root visit; the failed response
still fails explicitly. Source/metadata failures return 503, never a fake empty listing.

Fallback is server-rendered, keyboard-accessible HTML using `html/template`; escape
titles and paths and construct same-origin URLs from native entry paths. At most
50 rows per page and 200 raw-index scans per request. Label links View or Download
using the same MIME policy above. Preserve native legacy namespace path directories;
never hard-code a Gutenberg path. Use Next plus browser Back for navigation.
An actually empty content range shows an explicit no-content explanation. A filtered
empty page with remaining raw entries still shows Next. Row-specific read/redirect
failures are visible rather than silently skipped.
Only one helper executes, with at most four waiting listing requests and a default
30-second request deadline. Normal four-reader listing traffic serializes rather
than immediately failing all but one reader. Do not queue work behind a helper
already known to be stuck; archive-unready responses remain 503.

The versioned cursor carries the current instance generation and next raw index.
Validate encoding, integer bounds, generation, and current fingerprint before rendering.
Only fallback root requests consume `cursor`; when the main page is usable, query
strings retain normal archive routing semantics. No reserved listing endpoint exists.
Entries named `_dl`, `healthz`, `search`, or `status` must remain ordinary archive content.

## Management origin: port 8081

Default local bind is loopback. Kubernetes may bind on the pod address for probes,
but the reader Service/Ingress does not expose this port.

| Request | Response |
|---------|----------|
| `GET /healthz` | 200 when controller responds, independent of archive availability |
| `GET /readyz` | 200 only in `ready`; otherwise 503 |
| `GET /status` | Sanitized JSON: state, failureCode, lastProbeTime |

Operational errors and categorized lifecycle transitions are logged to stderr.
No progress API, upload endpoint, public administration form, or progress bar.

Readiness requires a current source-fingerprint check and a successful private Kiwix
archive probe. It must not imply every entry has been scanned. A missing archive
main entry is not an archive-wide access failure. The private reader probe must use
catalog/metadata accessibility rather than require an HTML main page or nonempty archive.

## Recovery

Preserve the controller's initial archive-file fingerprint through reader-child restarts.
Probe the actual source independently of reader caches. Detected access loss withdraws readiness;
automatic retry may reopen only the same archive. Detected replacement is latched
until a full application restart. Any full restart, manual or automatic, rereads
environment settings and starts a new session with the currently configured archive.
No fingerprint or browsing cursor persists across instances; no user identity is involved.

Do not let archive readiness failure trigger Kubernetes liveness restart. An
already-streaming response may terminate if underlying I/O fails, but must never
switch to bytes from another archive.
