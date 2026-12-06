# Acceptance evidence

## Implementation status

Setup, native probes/process bounds, anonymous reading, bounded fallback browsing,
internal embedded search, recovery, management endpoints and the Helm chart are
implemented. This is local evidence, not full release acceptance.
Remaining tasks and external acceptance gates remain unchecked in
`specs\001-browse-zim-books\tasks.md`. No reviewer checklist markers were changed.

## Local checks: 2026-12-05

- Go unit tests and vet passed on Windows; the Linux integration suite passed with
  the race detector. Checks cover configuration failures, serialized/prioritized
  helper work, stalled-helper tracking, instance replacement latching, and live-child
  duplication prevention.
- Native probes passed for original modern, legacy, empty, absent/non-HTML,
  redirect-loop, and corrupt-main fixtures. Real Kiwix startup passed for modern,
  fallback, empty, and legacy archives.
- Reader checks passed for encoded/Unicode addresses, reserved-looking archived
  names, exact-byte downloads, GET/HEAD, 206/416, 304, wire encoding, malformed MIME,
  redirect translation, and explicit 404 versus native redirect-loop 500.
- The initial static helper and release scaffolding built/executed on amd64 and
  arm64 as UID 10001 with read-only root and dropped capabilities. The latest
  release builds/execution are recorded below.

## Large-archive witness: preliminary T020 check

Source: the operator-supplied `gutenberg_en_all_2025-11.zim`, mounted read-only.
The container ran as UID 10001, with read-only root, all capabilities dropped,
and a 2 GiB memory limit. No archive extraction or copying operation was invoked.

| Public entry | Result |
|---|---|
| `/` | Redirected to `/Home`, then 200 |
| `/Home` | 200, HTML, 96,590 bytes |
| `/css/style.css` | 200, CSS, 11,420 bytes |
| `/favicon.ico` | 200, icon, 39,190 bytes |
| `/fonts/font-awesome/css/font-awesome.css` | 200 |
| `/lcc_shelf_home` | 200, HTML, 95,430 bytes |
| `/Frankenstein%3B%20Or%2C%20The%20Modern%20Prometheus.84` | 200, HTML, 438,051 bytes |
| Same book address plus `.epub` | 200, attachment, 475,956 bytes |
| `/missing-entry-d345` | Sanitized 404 |

The EPUB's SHA-256 was
`d9429e870b90e84c611ea095b6286fc012d01cfcaec290bdcc63eca66cb2b2c4`
through both the Go wrapper and the same pinned native reader's private content URL.
The filename was `Frankenstein; Or, The Modern Prometheus.84.epub`.
Sampled container memory rose from 25.32 MiB to 45.69 MiB; this was not a load test.
The temporary witness container was stopped and removed.

## Outstanding acceptance

Household participant timings, browser assets/internal/section-link acceptance,
real NFS stall/recovery, Kubernetes/hostname access, and
internet-disconnected-with-NFS-reachable acceptance remain unverified.
Ten-book streaming, four-reader ten-minute behavior and final local architecture
checks have now passed as recorded below. T047/T048 remain open behind T046's
external acceptance prerequisite; their local checks/documentation are prepared.
Browser automation initially could not start because its configured Chrome
executable was missing; HTTP checks above are not visual/participant acceptance.
No cluster, NFS server, controller, DNS, image publication, or external storage
changes were performed.

## Bounded browsing and internal search: 2026-12-05

The Linux race suite passed actual Kiwix fallback journeys for missing/non-HTML/
looping/corrupt main entries, empty archives and legacy namespace paths. Four
simultaneous fallback readers succeeded. Native enumeration stayed within 50 rows/
200 raw positions, retained explicit redirect errors, listed corrupt payload metadata
without reading it, and rejected or retained the expected identity during atomic
source replacement. Filtered legacy windows retained Next. A periodic source probe
does not forget a later main-payload failure within the same reader generation.
The updated static helper executed in the final Alpine runtime as UID 10001 with
read-only root and dropped capabilities.

The original indexless archive returned explicit search-unavailable through the Go
adapter without affecting page/fallback access or its ordinary `/search` content.
The pinned native XML error has an unterminated declaration; only that known envelope
is normalized before validating the exact unavailable message and detail.

`TestEmbeddedSearchWitness` passed through the supervised Go operation with the
operator's large archive mounted read-only: `Hamlet` returned 20 rows and estimated
total text `14,884`. The first verified public result was
`/Shakespearean%20Tragedy%3A%20Lectures%20on%20Hamlet%2C%20Othello%2C%20King%20Lear%2C%20Macbeth.16966`
and opened with 200. An original nonsense query returned zero matches while
capability remained available. No index was copied or built, no database was used,
and no public search UI or route was introduced.

T028 remains blocked: household participants/timings are unavailable and actual
browser acceptance has not been performed. HTTP journeys do not complete that gate.

## Recovery, Helm and distribution preparation

Native/Go integration checks passed actual fixture-file disappearance/restoration,
confirmed replacement latching, and fresh bootstrap. The actual Go executable
kept management health responsive during source loss, restored readiness for the
same archive, accepted replacement after full process recreation, and selected
another archive after environment changes and recreation. These are local-file
tests, not hard-NFS interruption evidence.

Listing-only protocol/output failures return 502 without invalidating otherwise
healthy entries. Source-wide failures withdraw readiness. An inconsistent read
retries; only a confirmed UUID/length/stored-checksum mismatch permanently latches
replacement within the instance.

Helm schema, lint and render checks passed valid/invalid storage and image values,
Unicode/spaces, disabled/enabled ingress, root routing, separate management probes
and reader-only Service exposure. They did not contact a cluster. T043 remains
blocked on authorized cluster/image/NFS/controller/DNS inputs.

The operator selected MIT for Go and GPL-3.0-or-later for the native helper.
Matching notices, helper sources, original libzim tarball/patch and build recipe
are bundled in the runtime. Exact upstream prebuilt-reader static-build provenance
and complete corresponding-source delivery remain pre-publication review gates;
no image was published and no compliance certification is claimed.

## Four-reader witness and final local checks: 2026-12-06

`TestFourReaderWitness` passed on the actual read-only 221,251,590,584-byte archive.
Four automated readers each completed 15 actions over `10m0.030989892s`
(60 total), with zero unexpected failures or body mix-ups. Ten distinct targets
were selected through bounded embedded-search pages. Every full response body was
streamed and compared against its unique native-reader SHA-256 baseline:

| Public book address |
|---|
| `/Shakespearean%20Tragedy%3A%20Lectures%20on%20Hamlet%2C%20Othello%2C%20King%20Lear%2C%20Macbeth.16966` |
| `/Hamlet.10606` |
| `/Jeremy%20and%20Hamlet.60325` |
| `/The%20memorials%20of%20the%20hamlet%20of%20Knightsbridge%20%3A%20%24b%20With%20notices%20of%20its%20immediate%20neighbourhood.45695` |
| `/Some%20Remarks%20on%20the%20Tragedy%20of%20Hamlet%2C%20Prince%20of%20Denmark%2C%20Written%20by%20Mr.%20William%20Shakespeare%20(1736).14899` |
| `/Shakspere%20and%20Montaigne.8139` |
| `/The%20Man%20Shakespeare%20and%20His%20Tragic%20Life%20Story.9079` |
| `/Curiosities%20of%20the%20American%20Stage.39617` |
| `/Jeremy.3474` |
| `/Montaigne%20and%20Shakspere.25535` |

The source fingerprint/stat fields remained unchanged. Sampled Docker test-container
memory was 115.7-335.7 MiB within the 2 GiB limit, including compiler, race detector
and test-harness overhead. These are sampled Docker memory figures, not a guaranteed
maximum or a per-reader allocation. The short four-reader fixture exercise also
passed; automated clients do not satisfy household participant acceptance.
Detailed hashes/counts and memory samples are preserved in session artifacts
`four-reader-witness.log` and `four-reader-memory.log`.

Windows Go tests/vet, Linux integration/race, native compilation/protocol/static-link
checks and local Helm checks passed. Current amd64 and arm64 release images built
and executed successfully, including the static helper, witness readiness and
`/Home`. ARM64 execution used Docker emulation, not physical ARM hardware.
T045 is complete; full release remains blocked on external acceptance.

## Persistent local Docker smoke: 2026-12-06

At the operator's request, container `zimweb-local-d345e601` was deployed from
`homelab-zimweb:dev` before any cluster deployment. The downloaded
`gutenberg_en_all_2025-11.zim` is bound read-only at `/data/archive.zim`.
The container uses UID/GID 10001, read-only root, dropped capabilities,
no-new-privileges, a narrow `/tmp` tmpfs and a 2 GiB limit.

The reader is `http://127.0.0.1:8080/`. For this local smoke only, management is
bound to `:8081` inside the container and published on host loopback
`http://127.0.0.1:8081/`; the normal default is container loopback and the chart
never publishes management through Service/Ingress.

Health, readiness and sanitized status passed. Root redirected to `/Home`.
Home, CSS, favicon, Font Awesome CSS, Frankenstein and Hamlet returned 200.
The actual archived WOFF reference resolved to
`/fonts/font-awesome/fonts/fontawesome-webfont.woff?v=4.1.0` and returned 200,
83,760 bytes, `font/woff`, without attachment disposition.
The latest favicon payload measured 15,086 bytes; native/public SHA-256 equality
was independently verified:
`7d68caced2b07135ccd6348e15976bbb94d6f5f1bfd807d4124d5b1316700627`.
This is the payload baseline for this smoke, distinct from the preliminary
favicon measurement above.

Frankenstein EPUB returned 475,956 exact bytes with the SHA-256 recorded above
and attachment filename. HEAD retained length/disposition; range 0-15 returned
206 with 16 exact bytes and `bytes 0-15/475956`.
A missing entry returned sanitized 404 without attachment. Readiness remained 200.
Standalone container memory was 25.21 MiB in one post-smoke snapshot, not a peak.

The container is intentionally left running for local inspection. These are HTTP
checks, not visual/browser or participant acceptance. No cluster, NFS, controller,
DNS or image-publication changes were performed.
