# Quickstart Validation Guide

The app, tests, Dockerfile and Helm chart are implemented. This guide distinguishes
local verification from operator-owned household/Kubernetes/NFS acceptance.
See `docs\acceptance.md` for measured results and remaining external gates.

## Prerequisites

Go 1.27.1 and Docker with Linux containers; a read-only archive for testing.
Download a complete `.zim` file from the
[Kiwix Content page](https://wiki.kiwix.org/wiki/Content) or the
[Mirror Service Wikipedia directory](https://www.mirrorservice.org/sites/download.kiwix.org/zim/wikipedia/),
checking available disk space first. Keep it unextracted and use its actual location in the read-only bind
examples below; the app does not include or download an archive for you.
The Docker build supplies the C++17/static-libzim helper toolchain; Windows Go checks
use protocol stubs and do not require a native Windows libzim installation.
Kubernetes validation requires Helm 3 or a compatible newer Helm, authorized cluster
access, and an existing NFS server/export. Hostname validation additionally requires
an existing ingress controller and household DNS; optional TLS uses an existing secret.
No S3, FUSE, archive copying, user accounts, or identity-provider setup.

The fixture build creates original small synthetic archives covering HTML navigation, relative/root-
relative assets, Unicode/escaped addresses, redirects/loops, missing main entries,
missing content, and non-book content. It includes missing/non-HTML/unreadable main entries,
an empty content range, more than 50 entries, legacy namespaces, a title containing
HTML markup, and an EPUB/unknown binary download with original source bytes.
Do not depend on Gutenberg filenames or require title/full-text search indexes.
See [HTTP contract](contracts/http.md) and
[storage contract](contracts/configuration-and-storage.md).

## Build and focused checks

From the project root in PowerShell:

```powershell
go test .\internal\... && go vet .\...
docker build -t homelab-zimweb:dev .
docker build --target integration-test -t homelab-zimweb-integration:dev .
docker run --rm --network none --cap-drop ALL homelab-zimweb-integration:dev
```

The Linux integration image runs race, proxy/reader, and process-lifecycle tests
using fixtures. It also verifies the native helper protocol, static-link/runtime
compatibility, helper bounds, MIME policy, and fresh manual/automatic startup.
Test both Linux target architectures before declaring multi-architecture support.
The runner is `tests\integration\runner.ps1`. Temporary test containers are removed
automatically; the explicitly requested local deployment may remain running.
No production storage changes are permitted by the test suite.

## Local large-archive witness

```powershell
docker run --rm --name zimweb-validation --memory 2g --read-only --cap-drop ALL `
  --security-opt no-new-privileges:true --tmpfs /tmp:rw,noexec,nosuid,size=64m `
  -p 127.0.0.1:8080:8080 -p 127.0.0.1:8081:8081 `
  --mount 'type=bind,source=C:\Users\karl_\Downloads\gutenberg_en_all_2025-11.zim,target=/data/archive.zim,readonly' `
  -e ZIMWEB_ARCHIVE_PATH=/data/archive.zim `
  -e ZIMWEB_MANAGEMENT_LISTEN=:8081 homelab-zimweb:dev
```

In another terminal:

```powershell
curl.exe --fail http://127.0.0.1:8081/healthz
curl.exe --fail http://127.0.0.1:8081/readyz
curl.exe --fail --location --output NUL http://127.0.0.1:8080/
curl.exe --fail --output NUL http://127.0.0.1:8080/Home
curl.exe --fail --output NUL http://127.0.0.1:8080/css/style.css
```

Expected: readiness succeeds, root opens the archive's main page, assets load at
public archive paths without login, and no Kiwix catalog/toolbar appears. `Home` and `css/style.css`
are witness-specific checks, never application constants.

Select ten distinct books through actual listings. Record their addresses, sampled
assets, internal/section links, and redirects. Run the four-reader ten-minute exercise
and unassisted browsing acceptance checks from SC-002/SC-003. Measure memory during
use, not just idle startup. Verify no extraction tree, whole-file memory load, or
source modification. Stop the named helper after checks.

Follow an ebook link from an actual archived page. Expected: an EPUB download with
a usable filename, not a custom ebook viewer. Check archived PDF/audio/images and
CSS/JS/fonts still have their native browser/asset behavior. No application login,
identity redirect, or session setup may be required.

## Embedded search backend check

The existing pinned Kiwix image can verify the real archive independently of the
implemented Go adapter:

```powershell
docker run --rm --network none --read-only --cap-drop ALL `
  --mount 'type=bind,source=C:\Users\karl_\Downloads\gutenberg_en_all_2025-11.zim,target=/data/archive.zim,readonly' `
  --entrypoint /usr/local/bin/kiwix-search `
  ghcr.io/kiwix/kiwix-serve@sha256:e478554a9920412eeb5ce1d73f24e4b28445ebed233187cdd03c623c32be46a5 `
  /data/archive.zim Hamlet
```

Expected: results include archived Hamlet titles. This native check succeeded during
planning, as did title suggestions and the private HTTP XML search endpoint. It does
not replace the Go-adapter check below. The adapter is implemented, but no public
search UI is added. Search covers what
the producer indexed, not necessarily all files.

Run the focused Go-adapter witness check in the Linux test
image; these variables are test-only, not deployment inputs:

```powershell
docker run --rm --network none --cap-drop ALL `
  --mount 'type=bind,source=C:\Users\karl_\Downloads\gutenberg_en_all_2025-11.zim,target=/data/archive.zim,readonly' `
  -e ZIMWEB_TEST_INDEXED_ARCHIVE=/data/archive.zim `
  -e 'ZIMWEB_TEST_RUN=^TestEmbeddedSearchWitness$' `
  homelab-zimweb-integration:dev
```

The runner passes the selector to its Go test invocation, fails on test failures,
and records missing witness access as skipped/blocked. SC-011 is not satisfied by a
skip or the preceding native CLI check. The standard fixture integration run covers
the existing indexless fixture and continued content/fallback availability.

Adapter integration checks must cover actual indexed queries, successful zero matches,
an existing indexless fixture, the pinned search-unavailable error, unrelated errors,
pagination, escaped snippets, encoded/wrong-archive links, and bounded responses/deadlines.
Indexless archives must retain content and fallback browsing. Do not decide capability
from `_ftindex` tags: the witness reports `_ftindex:no` despite working search.
No PostgreSQL or extraction/index-build step is needed. See the
[private search contract](contracts/configuration-and-storage.md#private-kiwix-search-interface).
Public reader-shell/search UI routing remains separately scoped.

The ten-minute exercise is explicitly opt-in and never shortened for witness
acceptance. It streams ten distinct book targets and compares all reader responses
against native SHA-256 baselines:

```powershell
$env:ZIMWEB_TEST_RUN = '^TestFourReaderWitness$'
.\tests\integration\runner.ps1 -LongRun `
  -IndexedArchive 'C:\Users\karl_\Downloads\gutenberg_en_all_2025-11.zim'
Remove-Item Env:\ZIMWEB_TEST_RUN
```

Observe the owned test container with `docker stats` during the run; race/compiler
and harness overhead is included. Automated readers are not household participants.

## Anonymous downloads and fallback fixtures

Stop your named validation container before reusing its ports. Export the generated
original fixture files from their build image; this does not extract a ZIM:

```powershell
docker build --target fixture-build -t homelab-zimweb-fixtures:dev .
if ($LASTEXITCODE -ne 0) { throw 'Fixture image build failed' }
$fixture = docker create --entrypoint /bin/true homelab-zimweb-fixtures:dev
if ($LASTEXITCODE -ne 0) { throw 'Fixture export container creation failed' }
New-Item -ItemType Directory -Force .\.local\fixtures | Out-Null
docker cp "$($fixture):/fixtures/." .\.local\fixtures
if ($LASTEXITCODE -ne 0) { throw 'Fixture export failed' }
docker rm $fixture
```

Run the exported fallback fixture:

```powershell
docker run --rm --name zimweb-fallback-validation `
  -p 127.0.0.1:8080:8080 -p 127.0.0.1:8081:8081 `
  --read-only --cap-drop ALL --tmpfs /tmp:rw,noexec,nosuid,size=64m `
  --mount "type=bind,source=$((Get-Location).Path)\.local\fixtures\fallback.zim,target=/data/archive.zim,readonly" `
  -e ZIMWEB_ARCHIVE_PATH=/data/archive.zim `
  -e ZIMWEB_MANAGEMENT_LISTEN=:8081 homelab-zimweb:dev
```

Expected: `/readyz` succeeds despite the missing home page. Visit `/` in a fresh
browser session without credentials, open a page from the listing, download its
`book.epub` and `unknown.bin` links, follow Next, and return with browser Back.
The multi-page fixture must list non-front/non-HTML files without a search index.
Repeat missing, non-HTML, unreadable, and looping main variants; repeat an empty
fixture and confirm an explicit no-content message rather than a blank success.

Original source bytes are in `tests\fixtures\source\book.epub` and
`tests\fixtures\source\unknown.bin`; the EPUB fixture is opaque MIME/byte test data,
not a readable ebook. In another PowerShell terminal:

```powershell
New-Item -ItemType Directory -Force .\.local | Out-Null
curl.exe --fail --dump-header .\.local\epub.headers --output .\.local\download.epub http://127.0.0.1:8080/book.epub
curl.exe --fail --dump-header .\.local\binary.headers --output .\.local\download.bin http://127.0.0.1:8080/unknown.bin
if ((Get-FileHash .\.local\download.epub).Hash -ne (Get-FileHash .\tests\fixtures\source\book.epub).Hash) { throw 'EPUB bytes differ' }
if ((Get-FileHash .\.local\download.bin).Hash -ne (Get-FileHash .\tests\fixtures\source\unknown.bin).Hash) { throw 'Binary bytes differ' }
curl.exe --fail --head http://127.0.0.1:8080/book.epub
curl.exe --fail --header 'Range: bytes=0-15' --dump-header .\.local\range.headers --output .\.local\range.bin http://127.0.0.1:8080/unknown.bin
```

Inspect attachment disposition/filenames and the 206/Content-Range response; contract
tests compare range bytes and cover Unicode names, conditional responses, malformed
MIME headers, and errors without attachment headers. Verify an archived `_dl` or
`healthz` entry is not shadowed by application routes. Remove only the named outputs:

```powershell
Remove-Item .\.local\epub.headers, .\.local\binary.headers, .\.local\download.epub, .\.local\download.bin, .\.local\range.headers, .\.local\range.bin
```

The integration suite checks 50-row/200-position bounds, cursor overflow/staleness,
escaped labels, explicit row errors, and a single shared probe/list helper even under
concurrent requests. Four concurrent fallback requests must work under normal fixture
storage; queue overflow/deadlines fail explicitly without spawning helpers.
No full-index cache or extraction tree may be created.

## Generic archive and failure checks

Repeat using a compatible non-Gutenberg fixture by changing only the configured
archive mount/path. Open its main entry, content, and supporting assets.
Test fallback navigation and direct entry access when main navigation is absent.
Exercise both supported namespace schemes without application-specific routing.

Use fixtures, not the large witness, to simulate invalid/unreadable/missing archives,
missing assets/entries, corrupt entries, redirect loops, and encoded addresses.
Verify appropriate visible errors and no exposure of host files/configuration.

During temporary source loss, `/readyz` returns 503 and `/healthz` remains 200.
Restore the same immutable archive and verify automatic reader recovery without
controller restart. Replace it at the same location and verify replacement-required
remains latched in the current controller, including if the Kiwix child fails.
Restart the full application manually and through simulated controller process failure;
both must open the currently configured archive afresh. Verify a previous-instance
fallback cursor cannot select entries in the new instance.

Also recreate a local container with a different `ZIMWEB_ARCHIVE_PATH`, and change
Helm values followed by rollout. Verify the new process reads those settings.
Restarting an existing Docker container does not change its stored environment;
use recreation when changing settings. No fingerprint/state file is required.

Do not mistake a cached book request for source availability; native probes inspect
the mount independently. Test NFS interruption separately from local-file disappearance
and record blocked-kernel-I/O behavior. Verify controller `/healthz` remains responsive
even when helper stat/open/read is blocked; no second helper or duplicate reader starts.

Disconnect external internet while leaving NFS reachable. Archived text, assets, and
internal navigation must still work; external destinations are outside this guarantee.

## Kubernetes and NFS acceptance

With authorized cluster access, create an uncommitted operator values file
such as `.local\helm-values.yaml` with the actual image and existing NFS location:

```yaml
nfs:
  server: nfs.example.internal
  exportPath: /exports/archives
archive:
  relativePath: collection.zim
image:
  repository: registry.household.test/zimweb
  tag: reviewed-build
ingress:
  enabled: true
  className: existing-ingress
  host: zim.home.arpa
  tls:
    secretName: ""
```

These are illustrative inputs, not a deployed NFS server or published image.
The chart computes the container file path. Replace the NFS/image/ingress examples
with actual operator values; configure household DNS to resolve the hostname to the
existing controller. A TLS secret is optional, not provisioned by this chart.
Validate missing/escaping paths and filenames with spaces/Unicode in chart tests.
Also verify disabled ingress renders no resource, enabled ingress requires a hostname,
and root routing exposes only reader port 8080 without path rewriting or authentication.

```powershell
helm lint .\charts\zimweb -f .\.local\helm-values.yaml
helm template zimweb .\charts\zimweb -f .\.local\helm-values.yaml | kubectl apply --dry-run=server -f -
helm upgrade --install zimweb .\charts\zimweb -f .\.local\helm-values.yaml
kubectl rollout status deployment/zimweb-zimweb
kubectl get ingress zimweb-zimweb
curl.exe --fail --location --output NUL http://zim.home.arpa/
```

These are intentional deployment actions, not actions performed during planning.
Open the hostname on a household desktop/mobile device outside the cluster and
complete anonymous navigation, page viewing, and a linked file download. Port-forward
alone does not prove household access. Without ingress, an optional local check is
`kubectl port-forward service/zimweb-zimweb 8080:8080`; the operator separately owns routing.
Repeat known-entry, four-reader, restart, storage-interruption, and replacement
checks on the actual mount. Confirm only the reader port is published, storage
failure changes readiness but does not restart the controller, and no elevated
mount capabilities or archive copy are required.

Record actual cluster/storage results. Unavailable cluster access is blocked
acceptance, not deployment success.

## Acceptance coverage

SC-001/SC-002/SC-003: real-archive pages/assets, concurrent use, and household browsing.
SC-004: immutable direct access without extraction or whole-archive memory load.
SC-005: local/container/Kubernetes restart instructions and external household hostname.
SC-006: visible negative cases, same-archive recovery, and fresh full restarts.
SC-007/SC-008: offline archived content and configuration-only alternate archives.
SC-009: anonymous page/file access and exact saved download bytes.
SC-010: navigable bounded fallback, multi-page and empty fixtures.
