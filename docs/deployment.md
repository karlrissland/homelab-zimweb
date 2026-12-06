# Helm and NFS deployment

The chart implements a single-replica anonymous reader with one existing read-only
NFS export. Local rendering checks passed; actual Kubernetes/NFS/household-hostname
acceptance is still blocked pending operator-provided access and settings. No image,
NFS server, controller, DNS record or TLS secret has been provisioned by this work.

## Operator prerequisites

Supply a reachable existing NFS server/export and an immutable compatible ZIM file.
Archives can be downloaded from the
[Kiwix Content page](https://wiki.kiwix.org/wiki/Content); Wikipedia archives are
also available in the
[Mirror Service Wikipedia directory](https://www.mirrorservice.org/sites/download.kiwix.org/zim/wikipedia/).
Download the complete
`.zim` file, leave it unextracted, and place it on your existing NFS export before
deployment; the chart does not download or provision archive content.
The file must be readable by UID/GID 10001. Supply an application image accessible
to cluster nodes; building locally does not make an image available to a cluster.
Publishing requires explicit authorization.

For hostname access, supply an existing ingress controller/class, household DNS
pointing to it, appropriate household network restrictions, and optionally an
existing TLS secret. There is no authentication; do not expose the service to an
untrusted network. External archive links remain external.

Example operator values, not defaults or verified infrastructure:

```yaml
nfs:
  server: nfs.household.test
  exportPath: /exports/books
archive:
  relativePath: collections/archive.zim
image:
  repository: registry.household.test/zimweb
  tag: reviewed-build
ingress:
  enabled: true
  className: existing
  host: books.household.test
  tls:
    secretName: existing-books-tls
```

Use an immutable `image.digest: sha256:...` instead of a tag when available; the
digest takes precedence. Empty TLS secret selects HTTP. Ingress is disabled by
default. Empty storage/image settings, absolute/traversing archive-relative paths
and enabled ingress without a hostname are rejected. Spaces and Unicode in archive
filenames are preserved.

```powershell
helm lint .\charts\zimweb -f .\values.local.yaml --strict
helm template zimweb .\charts\zimweb -f .\values.local.yaml
# Only with authorized cluster access and operator-reviewed values:
helm upgrade --install zimweb .\charts\zimweb -f .\values.local.yaml
```

The chart mounts the export read-only at `/archives` and derives the configured file
path. It does not copy or extract content. The Service exposes 8080 only; optional
Ingress routes root `/` with `Prefix` matching and no rewrite/authentication.
Port 8081 is not published by the Service or Ingress.

## Architecture and health

```mermaid
flowchart LR
    Household[Anonymous household browser] --> Ingress[Optional existing ingress]
    Ingress --> Service[Reader Service 8080]
    Service --> Go[Go streaming reader]
    Go -->|private loopback content HTTP| Kiwix[Supervised Kiwix process]
    Search[Internal Go search operation] -->|private loopback XML search| Kiwix
    Controller[Go lifecycle controller] -->|bounded CLI probe/list| Helper[Static libzim helper]
    Controller -->|start / stop / private metadata verification| Kiwix
    Helper -->|read only| NFS[Existing NFS ZIM file]
    Kiwix -->|read only| NFS
    Kubelet[Kubelet probes] --> Management[Management listener 8081]
```

`/healthz` reports responsive controller liveness independently of source access.
`/readyz` succeeds only with a fresh source fingerprint and private Kiwix catalog
verification, including empty archives or unusable home pages. `/status` exposes
only state, failure code and last source probe time. Kubernetes startup/liveness
probes use health, not readiness, so archive loss does not deliberately restart
the controller. NFS volume-mount failures can still prevent the pod from starting;
health cannot respond before the controller is running.

Defaults are source checks every 15 seconds, a five-second operation deadline,
freshness expiry after interval plus deadline, and 1-30 second recovery backoff.
One helper executes with prioritized/coalesced source probes and at most four queued
listings. Search uses the current Kiwix process, not the helper.

```mermaid
stateDiagram-v2
    [*] --> preparing
    preparing --> ready: source and reader verified
    preparing --> recovering: temporary source loss
    preparing --> failed: invalid archive
    ready --> recovering: source or child failure
    recovering --> ready: same archive reopened
    ready --> replacement_required: changed archive detected
    recovering --> replacement_required: changed archive detected
    replacement_required --> stopping: full restart
    failed --> stopping: full restart
    ready --> stopping: shutdown
    recovering --> stopping: shutdown
    stopping --> [*]
```

The external state is `replacement-required`. It remains latched within an instance,
even if the old file is restored. A reader-child restart retains the initial archive
fingerprint and instance cursors but resets search capability. Every full process/pod
restart, manual or automatic, reads current environment and bootstraps a fresh
archive with new cursors and no persisted fingerprint. Roll out/restart the application
after intentionally changing source configuration or replacing an archive.

## Storage and sandbox limits

Keep the file immutable within an instance. UUID/length/stored checksum identify
the archive; pre/post descriptor/path checks detect inconsistent opens and replacement.
Inode changes alone do not reject a same-archive NFS remount. These checks are not
a whole-file integrity scan.
An inconsistent source check fails explicitly and retries; permanent replacement
latching requires a confirmed archive-identity mismatch, not an inode-only remount.

Hard-NFS I/O can remain blocked despite process cancellation. Deadlines withdraw
readiness, but do not guarantee kernel-level cancellation. Retain tracked blocked
helper/reader processes and do not spawn duplicates behind them; recovery may require
operator action on the mount/node. Controller liveness is independent while it runs.

Runtime isolation is best effort: non-root UID, dropped capabilities, no privilege
escalation, runtime-default seccomp, read-only root/source and a narrow `/tmp` volume.
There is no FUSE, privileged mount helper, Docker socket, extraction or database.
Archived HTML/scripts still run in the household browser under the reader origin;
there is no iframe or HTML rewriting. Only use archives and networks you trust.

## Acceptance before household release

Follow [browser acceptance](browser-acceptance.md) and record actual outside-cluster
page/download access, household participant timing, source loss/restoration,
replacement latching, manual/automatic full restarts, and management isolation in
[acceptance evidence](acceptance.md). Port-forwarding and local Helm rendering alone
do not establish household access or actual NFS stall behavior.
