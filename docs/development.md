# Development

The reader, native probe/list helper, bounded scheduler, fallback navigation,
internal search, same-archive recovery, management listener and Helm chart are
implemented. External acceptance and final release checks are tracked separately.

Use Go 1.27.1 and Docker Desktop Linux containers:

```powershell
go test .\... && go vet .\...
docker build -t homelab-zimweb:dev .
docker run --rm --network none --read-only --cap-drop ALL `
  --entrypoint /usr/local/bin/zimweb-archive homelab-zimweb:dev --version
```

The native builder uses pinned Alpine 3.22.5, libzim 9.5.0, and static musl
compression/C++ dependencies. The Go builder uses the pinned Debian Go 1.27.1
image with CGO disabled; the `1.27.1-alpine3.22` image is unavailable.

`native\libzim-no-xapian.patch` corrects two upstream Meson keyword typos
(`'required:false'` to `required:false`) in the optional ICU dependency branch.
This enables the approved no-Xapian/no-ICU helper build without changing libzim's
runtime implementation. The original source archive and patch are included in
the runtime image under `/usr/share/zimweb/sources`.

`tests\integration\runner.ps1` builds the Linux test image and runs the fixture
and race suite without network access. Original modern, legacy, empty, looping-main,
and corrupt-main archives are generated in its build stages; writer/test tooling
is not installed in the release image.

The current reader preserves encoded paths, MIME types, bytes, wire encoding,
GET/HEAD, byte ranges, and conditional responses. It translates only selected-archive
redirects and returns sanitized errors. Existing archived names such as `search`
and `healthz` remain content, not application endpoints.

Fallback uses at most 50 rows/200 raw positions, one executing helper and four queued
listings. Cursors are versioned and instance-bound; stale cursors return 409, malformed
cursors return 400. Main read failures select fallback until a fresh reader reevaluates
the main entry. MIME classification is shared with download headers.

Internal search is `supervisor.Process.Search(ctx, query, offset)`, bound to the
current ready archive/reader generation. It uses private Kiwix XML HTTP, 20 rows,
512-byte trimmed UTF-8 queries, a 1 MiB response limit, 30-second deadline and four
concurrent admissions. It does not add a public handler, Xapian helper dependency,
copied index or PostgreSQL requirement. See the
[test-only indexed-witness runner](../tests/fixtures/README.md); zero matches and
unavailable indexes are distinct states. A future public UI must escape result text.

Management is a separate origin: GET `/healthz`, `/readyz`, `/status` on port 8081.
The recovery loop independently checks the mounted source, keeps the initial
fingerprint through child restarts, and latches replacements until a fresh process.
Defaults/backoff, hard-NFS limits, best-effort sandboxing and Helm operations are
documented in [deployment](deployment.md).

```powershell
.\tests\integration\helm-values.ps1
```

Chart checks use disposable local values and do not contact a cluster. Tests that
replace source files operate only on original fixture copies, never the supplied
read-only witness. Full application startup reads environment again; Docker
restarts retain stored environment, so recreate the container to change settings.

The actual ten-minute witness exercise is opt-in:

```powershell
$env:ZIMWEB_TEST_RUN = '^TestFourReaderWitness$'
.\tests\integration\runner.ps1 -LongRun -IndexedArchive 'C:\path\indexed-archive.zim'
Remove-Item Env:\ZIMWEB_TEST_RUN
```

The default suite runs the short original-fixture concurrency check and explicitly
skips the long witness run. The indexed run always lasts ten minutes; see acceptance
evidence for measured four-reader results. The Go build cross-compiles for the
requested Docker target architecture; native helper/reader stages use that target.
