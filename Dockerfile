# syntax=docker/dockerfile:1
FROM alpine:3.22.5@sha256:14358309a308569c32bdc37e2e0e9694be33a9d99e68afb0f5ff33cc1f695dce AS native-build
RUN apk add --no-cache build-base=0.5-r3 meson=1.8.1-r0 samurai=1.2-r7 \
    pkgconf=2.4.3-r0 curl=8.14.1-r4 nlohmann-json=3.11.3-r0 \
    xz-dev=5.8.5-r0 xz-static=5.8.5-r0 zstd-dev=1.6.0-r1 zstd-static=1.6.0-r1
WORKDIR /src
COPY native/libzim-no-xapian.patch /src/libzim-no-xapian.patch
RUN curl -fLsS https://codeload.github.com/openzim/libzim/tar.gz/refs/tags/9.5.0 -o libzim.tar.gz \
    && echo '0e5290a21a4efe8281dfa2325c59d465ba8ace7ccc1082554763c1a58fdd3b42  libzim.tar.gz' | sha256sum -c - \
    && tar -xzf libzim.tar.gz \
    && patch -d libzim-9.5.0 -p1 < libzim-no-xapian.patch \
    && meson setup libzim-build libzim-9.5.0 --prefix=/usr/local --libdir=lib \
       --wrap-mode=nofallback -Ddefault_library=static -Dstatic-linkage=true \
       -Dwith_xapian=false -DUSE_BUFFER_HEADER=false -Dexamples=false -Dtests=false -Ddoc=false \
    && meson compile -C libzim-build && meson install -C libzim-build
COPY native/zimweb-archive /src/helper
RUN meson setup helper-build helper --prefix=/usr/local --wrap-mode=nofallback \
    && meson compile -C helper-build && meson install -C helper-build \
    && ! readelf -l /usr/local/bin/zimweb-archive | grep -q INTERP \
    && /usr/local/bin/zimweb-archive --version

FROM --platform=$BUILDPLATFORM golang:1.27.1@sha256:162be5298a40ed317005c8339c6de4d10d3eef336d66dc8e9259b03ab9d3a6d2 AS go-build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /out/zimweb ./cmd/zimweb

FROM native-build AS fixture-build
COPY tests/fixtures /src/fixtures
RUN c++ -std=c++17 -Wall -Wextra -Werror -static /src/fixtures/generate.cpp \
    $(pkg-config --static --cflags --libs libzim) -o /src/generate \
    && /src/generate /fixtures /src/fixtures/source

FROM ghcr.io/kiwix/kiwix-serve@sha256:e478554a9920412eeb5ce1d73f24e4b28445ebed233187cdd03c623c32be46a5 AS reader-binary

FROM alpine:3.22.5@sha256:14358309a308569c32bdc37e2e0e9694be33a9d99e68afb0f5ff33cc1f695dce AS runtime
COPY --from=reader-binary /usr/local/bin/kiwix-serve /usr/local/bin/kiwix-serve
COPY --from=go-build /out/zimweb /usr/local/bin/zimweb
COPY --from=native-build /usr/local/bin/zimweb-archive /usr/local/bin/zimweb-archive
COPY --from=native-build /src/libzim.tar.gz /usr/share/zimweb/sources/libzim-9.5.0.tar.gz
COPY --from=native-build /src/libzim-no-xapian.patch /usr/share/zimweb/sources/libzim-no-xapian.patch
COPY --from=native-build /src/libzim-9.5.0/COPYING /usr/share/zimweb/licenses/libzim-COPYING
COPY LICENSE /usr/share/zimweb/licenses/Go-wrapper-MIT.txt
COPY --from=go-build /usr/local/go/LICENSE /usr/share/zimweb/licenses/Go-upstream-LICENSE.txt
COPY native/licenses /usr/share/zimweb/licenses/third-party
COPY native/zimweb-archive/COPYING /usr/share/zimweb/licenses/GPL-3.0.txt
COPY native/zimweb-archive /usr/share/zimweb/sources/zimweb-archive
COPY Dockerfile /usr/share/zimweb/sources/Dockerfile
COPY docs/licenses.md /usr/share/zimweb/licenses/NOTICE.md
USER 10001:10001
EXPOSE 8080 8081
ENTRYPOINT ["/usr/local/bin/zimweb"]

FROM go-build AS integration-test
COPY --from=runtime /usr/local/bin/zimweb /usr/local/bin/zimweb
COPY --from=runtime /usr/local/bin/kiwix-serve /usr/local/bin/kiwix-serve
COPY --from=runtime /usr/local/bin/zimweb-archive /usr/local/bin/zimweb-archive
COPY --from=fixture-build /fixtures /fixtures
COPY tests ./tests
ENV ZIMWEB_TEST_HELPER=/usr/local/bin/zimweb-archive ZIMWEB_TEST_FIXTURES=/fixtures
ENTRYPOINT ["/bin/sh", "-c", "if [ -n \"$ZIMWEB_TEST_RUN\" ]; then exec go test -race -timeout=15m -count=1 -v -run \"$ZIMWEB_TEST_RUN\" ./...; else exec go test -race -timeout=15m -count=1 ./...; fi"]

FROM runtime AS release
