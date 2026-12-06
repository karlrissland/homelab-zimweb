# Homelab ZIM Web

An anonymous, read-only ZIM reader for household use. The Go application supervises
a pinned Kiwix server and a small libzim helper. It serves archived pages and assets
at their ordinary paths, with EPUB and unknown binary formats offered as downloads.
It does not extract the collection or require a database or reader accounts.

Direct reading, bounded fallback browsing, internal embedded search, same-archive
recovery, separate management endpoints and a Helm/NFS chart are implemented.
Household/browser, real cluster/NFS and final release acceptance remain outstanding.

## Download a ZIM archive

Find downloadable archives on the [Kiwix Content page](https://wiki.kiwix.org/wiki/Content).
Wikipedia ZIM downloads are also available from the
[Mirror Service Wikipedia directory](https://www.mirrorservice.org/sites/download.kiwix.org/zim/wikipedia/).
Choose the collection and language you want, check its download size and available
disk space, and download the complete `.zim` file before starting the application.
No archive is included with the app.

Keep the file unextracted. For local Docker, replace `C:\path\collection.zim` below
with its downloaded location and mount it read-only. For Kubernetes, place it on
your existing NFS export and configure its relative path as described in the
[deployment guide](docs/deployment.md).

## Build and run

Use Go 1.27.1 and Docker with Linux containers:

```powershell
go test .\... && go vet .\...
docker build -t homelab-zimweb:dev .
docker run --rm --name zimweb --read-only --cap-drop ALL --memory 2g `
  --security-opt no-new-privileges:true `
  --tmpfs /tmp:rw,noexec,nosuid,size=64m -p 127.0.0.1:8080:8080 `
  --mount 'type=bind,source=C:\path\collection.zim,target=/archives/collection.zim,readonly' `
  -e ZIMWEB_ARCHIVE_PATH=/archives/collection.zim homelab-zimweb:dev
```

Open `http://127.0.0.1:8080/`. Requests return 503 until the file and reader are verified.
Root uses usable archived navigation, otherwise a bounded View/Download listing with
Next and browser Back. Keep archive files immutable during operation. Docker
environment changes require container recreation, not merely `docker restart`.
The 2 GiB limit is an initial budget, not a guarantee for every archive.

EPUB/unknown types download on their ordinary archive paths; browser-viewable pages
and resources retain native handling. No conversion, login or reserved download URL
is required. Embedded indexes are queried privately through the bundled Kiwix
process, not a Go SDK; there is no public search UI, database or index-build step.

Management defaults to container loopback port 8081 and is not published:

```powershell
docker exec zimweb wget -qO- http://127.0.0.1:8081/status
```

Health means the controller responds; readiness additionally requires current source
and reader verification. Same-file restoration retries automatically. Detected
replacement requires a full restart. Recreate a Docker file-bind container after
replacing the host file so the mount points to its current inode.

## Checks and status

```powershell
.\tests\integration\runner.ps1
```

The Linux integration image generates original fixtures and runs native/Go race
checks. See [development](docs/development.md), [fixtures](tests/fixtures/README.md),
and [acceptance evidence](docs/acceptance.md). Local checks do not establish
household usability or Kubernetes/NFS deployment readiness.
See [Helm/NFS deployment](docs/deployment.md) for operator-owned image, storage,
existing-controller/DNS/TLS prerequisites and optional household hostname routing.

The Go wrapper is MIT-licensed; the native helper/fixture generator are
GPL-3.0-or-later. See [licenses and distribution duties](docs/licenses.md) before
publishing an image containing the prebuilt native reader.
