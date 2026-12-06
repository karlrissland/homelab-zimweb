# Licenses and distribution

The Go wrapper is MIT-licensed (`LICENSE`). The native helper and C++ fixture
generator are GPL-3.0-or-later (`native\zimweb-archive\LICENSE` and `COPYING`).
They link libzim under its GPL-2.0-or-later terms. Imported code retains its own
licenses; the wrapper's MIT license does not relicense the native binaries.

No archive content is included in these notices or source materials. An operator
must separately have appropriate rights to the archives they serve or distribute.

## Bundled components

The reader comes from the immutable Kiwix image
`ghcr.io/kiwix/kiwix-serve@sha256:e478554a9920412eeb5ce1d73f24e4b28445ebed233187cdd03c623c32be46a5`.
Versions below were read from that binary, not inferred from the helper build.

| Component | Version | License/material | Corresponding upstream source |
|---|---|---|---|
| Kiwix tools | 3.8.2 | GPL-3.0-or-later; full GPLv3 text | https://github.com/kiwix/kiwix-tools/tree/3.8.2 |
| libkiwix | 14.2.0 | GPLv3; full GPLv3 text | https://github.com/kiwix/libkiwix/tree/14.2.0 |
| libzim | 9.5.0, reader and helper | GPL-2.0-or-later; original COPYING and source tarball | https://github.com/openzim/libzim/tree/9.5.0 |
| Xapian | 1.4.23, reader only | GPLv2; release COPYING | https://github.com/xapian/xapian/tree/v1.4.23/xapian-core |
| libcurl | 8.4.0, reader | curl permissive license; release COPYING | https://github.com/curl/curl/tree/curl-8_4_0 |
| libmicrohttpd | 0.9.76, reader | LGPLv2.1/dual-license terms in release COPYING | https://ftp.gnu.org/gnu/libmicrohttpd/libmicrohttpd-0.9.76.tar.gz |
| zlib | 1.3.1, reader | zlib license; copyright notice in release README | https://github.com/madler/zlib/tree/v1.3.1 |
| ICU | 73.2, reader | ICU/Unicode and incorporated third-party notices; release LICENSE | https://github.com/unicode-org/icu/tree/release-73-2 |
| pugixml | 1.15, reader | MIT; release LICENSE.md | https://github.com/zeux/pugixml/tree/v1.15 |
| zstd | 1.5.7 reader; 1.6.0 helper | BSD option selected; each release LICENSE | https://github.com/facebook/zstd |
| liblzma/XZ | 5.2.6 reader; 5.8.5 helper | Original public-domain/other terms and current 0BSD; each release COPYING | https://github.com/tukaani-project/xz |
| nlohmann JSON | 3.11.3 helper headers | MIT; release LICENSE.MIT | https://github.com/nlohmann/json/tree/v3.11.3 |
| GCC C++/compiler runtime | 14.2.0 helper | GPLv3 with GCC Runtime Library Exception 3.1 | https://github.com/gcc-mirror/gcc/tree/releases/gcc-14.2.0 |
| musl | 1.2.5 helper/runtime base | MIT and included terms; release COPYRIGHT | https://git.musl-libc.org/cgit/musl/tree/?h=v1.2.5 |
| Go runtime/standard library | 1.27.1 | BSD-style upstream LICENSE copied from the pinned Go builder | https://go.dev/dl/ |

The reader's C++/libc build provenance is the upstream publisher's, not the helper's
GCC/musl toolchain. Its versions list does not enumerate every header-only or system
component. Before distribution, obtain the publisher's complete matching dependency/
copyright and build-provenance materials rather than assume this table is a complete
reader SBOM.

Verbatim third-party materials are in `native\licenses` and copied into
`/usr/share/zimweb/licenses/third-party`. GPLv3, libzim COPYING, the wrapper MIT
license, Go LICENSE and this notice are also included under `/usr/share/zimweb/licenses`.

## Matching helper source

The image contains the helper's source, Meson file, GPL notice and full license,
the exact Dockerfile, the original libzim 9.5.0 tarball and the local build-only patch
under `/usr/share/zimweb/sources`. The tarball SHA-256 is verified during the build:
`0e5290a21a4efe8281dfa2325c59d465ba8ace7ccc1082554763c1a58fdd3b42`.

The patch fixes only two optional ICU Meson keyword typos; the helper is built with
Xapian and whole-header buffering disabled. Builder image digests and declared APK
versions are recorded in the Dockerfile. Preserve those recipes and any further
changes alongside the exact sources for each binary you distribute.

To reconstruct the helper-only Docker build context from the bundled materials,
place `zimweb-archive` under `native`, the bundled patch at
`native/libzim-no-xapian.patch`, and the bundled Dockerfile at its root. Build
`--target native-build`; it does not require the separate Go wrapper/test trees.
The original library tarball is also supplied for source review/offline preparation.

## Distribution gate

No image has been published by this implementation work. Local license/source
packaging is not a certification that all obligations for an upstream static binary
have been fulfilled.

Before distributing an image or native binary:

1. Preserve all upstream copyright/license notices, the GPL text and any applicable
   runtime exceptions; do not present native components as MIT-only.
2. Provide recipients the complete matching corresponding source and scripts needed
   to build/install GPL-covered work, including your helper changes and the upstream
   reader's static build recipe/dependencies. Use a GPL-permitted delivery mechanism.
3. Obtain and verify the exact source/build provenance for the pinned prebuilt Kiwix
   artifact. Version-tag links alone are references, not a substitute for a complete
   corresponding-source delivery or an assurance that upstream sources were unmodified.
4. Review static LGPL dependencies and applicable exceptions/options. Rebuild from
   fully documented sources if the upstream provenance or required materials cannot
   be obtained; do not publish first and silently defer this check.

The source references here remain in the image for that review. Actual publication
and legal compliance approval are operator-owned and have not been performed.
