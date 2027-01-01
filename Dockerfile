# syntax=docker/dockerfile:1
# One image containing every openlog backend binary. Default entrypoint: openlog-allinone.

# Web UI (embedded into openlog-api / openlog-allinone via web/embed.go).
# The web and Go stages run on the build machine's platform and cross-compile (no QEMU emulation
# in multi-arch builds); only the final stage is per target platform.
FROM --platform=$BUILDPLATFORM node:22-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
COPY web/scripts ./scripts
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
ARG TARGETOS=linux
ARG TARGETARCH
WORKDIR /src
ENV CGO_ENABLED=0 GOFLAGS=-trimpath
COPY go.mod go.sum ./
# Local module replaced in go.mod; it must exist before dependencies are resolved.
COPY libs/release/go.mod libs/release/
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
# Replace the placeholder dist with the real UI build.
COPY --from=web /src/web/dist ./web/dist
# Product version and compiled-in release signing public keys (docs/contracts/releases-updates.md §1-2).
ARG VERSION=0.0.0-dev
ARG COMMIT=unknown
ARG DATE=
# Empty: the official keys from release-public-keys.txt (one base64 key per line), so a source build
# verifies official releases and can update itself to them.
ARG OPENLOG_RELEASE_PUBLIC_KEYS=
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    OPENLOG_RELEASE_PUBLIC_KEYS="${OPENLOG_RELEASE_PUBLIC_KEYS:-$(grep -v '^#' release-public-keys.txt | tr -s '\n' ',' | sed 's/,$//')}" && \
    mkdir -p /out && GOOS=$TARGETOS GOARCH=$TARGETARCH go build -ldflags="-s -w \
      -X github.com/onuragtas/openlog/internal/version.Version=${VERSION} \
      -X github.com/onuragtas/openlog/internal/version.Commit=${COMMIT} \
      -X github.com/onuragtas/openlog/internal/version.Date=${DATE} \
      -X github.com/onuragtas/openlog/internal/release.trustedKeys=${OPENLOG_RELEASE_PUBLIC_KEYS}" \
    -o /out/ ./cmd/... && \
    # openlog-renderer and openlog-scanner ship in their own images (targets `renderer` and `scanner`).
    rm -f /out/openlog-renderer /out/openlog-scanner

# openlog-renderer (D-097): docker build --target renderer -t openlog-renderer .
# Built without the web UI; Go cross-compiles, Chromium comes from Alpine packages of the target platform.
FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS renderer-build
ARG TARGETOS=linux
ARG TARGETARCH
WORKDIR /src
ENV CGO_ENABLED=0 GOFLAGS=-trimpath
COPY go.mod go.sum ./
COPY libs/release/go.mod libs/release/
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
# internal/app embeds web/dist (excluded by .dockerignore); the renderer serves no UI, a placeholder is enough.
RUN mkdir -p web/dist && printf '<!doctype html><title>openlog</title>\n' > web/dist/index.html
ARG VERSION=0.0.0-dev
ARG COMMIT=unknown
ARG DATE=
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    mkdir -p /out && GOOS=$TARGETOS GOARCH=$TARGETARCH go build -ldflags="-s -w \
      -X github.com/onuragtas/openlog/internal/version.Version=${VERSION} \
      -X github.com/onuragtas/openlog/internal/version.Commit=${COMMIT} \
      -X github.com/onuragtas/openlog/internal/version.Date=${DATE}" \
    -o /out/openlog-renderer ./cmd/openlog-renderer

FROM alpine:3.22 AS renderer
# chromium: headless browser; font-dejavu/font-noto: text glyphs (Latin incl. Turkish, symbols); tini reaps
# Chromium's child processes.
RUN apk add --no-cache ca-certificates tzdata tini chromium font-dejavu font-noto \
    && addgroup -S -g 10001 openlog && adduser -S -D -h /home/openlog -u 10001 -G openlog openlog
COPY --from=renderer-build /out/openlog-renderer /usr/local/bin/openlog-renderer
ENV OPENLOG_RENDERER_CHROMIUM_PATH=/usr/bin/chromium \
    HOME=/tmp \
    XDG_CONFIG_HOME=/tmp/.config \
    XDG_CACHE_HOME=/tmp/.cache
USER 10001:10001
EXPOSE 8090 9464
ENTRYPOINT ["/sbin/tini", "--", "/usr/local/bin/openlog-renderer"]

# openlog-scanner (D-162): docker build --target scanner -t openlog-scanner .
# The programs it runs are pinned by version and by the SHA-256 their projects publish; a download that differs fails the build. OpenVAS is
# not in the image: it runs as Greenbone's own containers (deploy/compose, profile openvas).
FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS scanner-build
ARG TARGETOS=linux
ARG TARGETARCH
WORKDIR /src
ENV CGO_ENABLED=0 GOFLAGS=-trimpath
COPY go.mod go.sum ./
COPY libs/release/go.mod libs/release/
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
ARG VERSION=0.0.0-dev
ARG COMMIT=unknown
ARG DATE=
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    mkdir -p /out && GOOS=$TARGETOS GOARCH=$TARGETARCH go build -ldflags="-s -w \
      -X github.com/onuragtas/openlog/internal/version.Version=${VERSION} \
      -X github.com/onuragtas/openlog/internal/version.Commit=${COMMIT} \
      -X github.com/onuragtas/openlog/internal/version.Date=${DATE}" \
    -o /out/openlog-scanner ./cmd/openlog-scanner

FROM --platform=$BUILDPLATFORM alpine:3.22 AS scanner-tools
ARG TARGETARCH
ARG TRIVY_VERSION=0.77.0
ARG TRIVY_SHA256_AMD64=c9504e6ff8184b91e8e7266c84ad8538f76347f1e5488e07cb083855883cd9a6
ARG TRIVY_SHA256_ARM64=fd74c0251b136a68532f1cdbe38c3a52c2da1b4f11b0b81f643babfbc36ca595
ARG NUCLEI_VERSION=3.11.1
ARG NUCLEI_SHA256_AMD64=ea63d4ae232808cd7c6bc00d0142428e231fab59dae01042246097d195835ab6
ARG NUCLEI_SHA256_ARM64=8044e3d9768ba0a744b2872c1a87e813006f013da97ca9f50f7661a4203bec07
ARG NUCLEI_TEMPLATES_VERSION=10.5.5
ARG NUCLEI_TEMPLATES_SHA256=8c822cc932e5d61bc43ebd5802347c027ed47260067d55671d8c32e5e8c069fa
RUN set -eu; mkdir -p /out/bin /out/nuclei-templates /out/licenses /tmp/dl; cd /tmp/dl; \
    case "$TARGETARCH" in \
      amd64) trivy=Linux-64bit; trivy_sum=$TRIVY_SHA256_AMD64; nuclei_sum=$NUCLEI_SHA256_AMD64;; \
      arm64) trivy=Linux-ARM64; trivy_sum=$TRIVY_SHA256_ARM64; nuclei_sum=$NUCLEI_SHA256_ARM64;; \
      *) echo "no scanner image for $TARGETARCH" >&2; exit 1;; \
    esac; \
    get() { wget -q -O "$1" "$2"; echo "$3  $1" | sha256sum -c -; }; \
    get trivy.tgz "https://github.com/aquasecurity/trivy/releases/download/v${TRIVY_VERSION}/trivy_${TRIVY_VERSION}_${trivy}.tar.gz" "$trivy_sum"; \
    tar xzf trivy.tgz trivy LICENSE; mv trivy /out/bin/; mv LICENSE /out/licenses/trivy; \
    get nuclei.zip "https://github.com/projectdiscovery/nuclei/releases/download/v${NUCLEI_VERSION}/nuclei_${NUCLEI_VERSION}_linux_${TARGETARCH}.zip" "$nuclei_sum"; \
    unzip -q -o nuclei.zip nuclei LICENSE.md; mv nuclei /out/bin/; mv LICENSE.md /out/licenses/nuclei; \
    get templates.tgz "https://github.com/projectdiscovery/nuclei-templates/archive/refs/tags/v${NUCLEI_TEMPLATES_VERSION}.tar.gz" "$NUCLEI_TEMPLATES_SHA256"; \
    tar xzf templates.tgz; cd "nuclei-templates-${NUCLEI_TEMPLATES_VERSION}"; \
    mv http helpers .nuclei-ignore /out/nuclei-templates/; mv LICENSE.md /out/licenses/nuclei-templates; \
    echo "$NUCLEI_TEMPLATES_VERSION" > /out/nuclei-templates/VERSION; chmod 0755 /out/bin/*

FROM alpine:3.22 AS scanner
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S -g 10001 openlog && adduser -S -D -H -u 10001 -G openlog openlog \
    && mkdir -p /var/cache/openlog-scanner /var/lib/openlog-scanner && chown 10001:10001 /var/cache/openlog-scanner /var/lib/openlog-scanner \
    # A new volume takes this owner and mode: the scanner's own API key is kept there (D-170).
    && chmod 0700 /var/lib/openlog-scanner
COPY --from=scanner-tools /out/licenses /usr/share/licenses/openlog-scanner
COPY --from=scanner-tools /out/nuclei-templates /usr/share/nuclei-templates
COPY --from=scanner-tools /out/bin/ /usr/local/bin/
COPY --from=scanner-build /out/openlog-scanner /usr/local/bin/openlog-scanner
ENV OPENLOG_SCANNER_TRIVY_PATH=/usr/local/bin/trivy \
    OPENLOG_SCANNER_NUCLEI_PATH=/usr/local/bin/nuclei \
    OPENLOG_SCANNER_NUCLEI_TEMPLATES=/usr/share/nuclei-templates \
    OPENLOG_SCANNER_CACHE_DIR=/var/cache/openlog-scanner
USER 10001:10001
HEALTHCHECK --interval=60s --timeout=10s --start-period=120s CMD ["/usr/local/bin/openlog-scanner", "-healthcheck"]
# No tini: an init process would carry the API key in an environment that the programs the scanner starts can read (scanner.Protect).
ENTRYPOINT ["/usr/local/bin/openlog-scanner"]

# Default target: openlog backend binaries.
FROM alpine:3.22
# wget (busybox) is used by container health checks.
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S -g 10001 openlog && adduser -S -D -H -u 10001 -G openlog openlog \
    # Mount points of the Compose volumes `data-exports`, `source-maps` and `geoip`: a new or empty named volume takes this
    # owner, so the non-root process can write archives, source maps and crash symbols, and an operator's copy can be replaced.
    && mkdir -p /var/lib/openlog/exports /var/lib/openlog/sourcemaps /var/lib/openlog/geoip && chown -R 10001:10001 /var/lib/openlog \
    # The volume of openlog-reviewer (D-184), for nobody else: Claude Code keeps its own sign-in there. Claude Code itself is not in this image;
    # the reviewer gets it from Anthropic when somebody chose it.
    && mkdir -m 0700 /var/lib/openlog-reviewer && chown 10001:10001 /var/lib/openlog-reviewer
COPY --from=build /out/ /usr/local/bin/
USER 10001:10001
EXPOSE 4317 4318 8080 9464
ENTRYPOINT ["/usr/local/bin/openlog-allinone"]
