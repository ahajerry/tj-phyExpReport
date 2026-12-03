ARG DOCKER_REGISTRY=docker.io
ARG TYPST_IMAGE=ghcr.io/typst/typst:0.15.1@sha256:032e292249bcd378480cc7c142cfa324b63ef8aadeb88d7e7230320c4c9c422f
ARG BROWSER_IMAGE=mcr.microsoft.com/playwright:v1.65.2-noble@sha256:d25b33f3d4d72b7cdc149823ebe8ced8df5d9cd2ceb543cfc92e1bfac071d2e5
FROM ${TYPST_IMAGE} AS typst-toolchain
FROM ${DOCKER_REGISTRY}/library/node:26.14.0-trixie-slim@sha256:0266f6c9d930c7e62881a56f737231ea23fc02b0e96703da0784a09032f71389 AS node-toolchain
FROM node-toolchain AS web
ARG NPM_REGISTRY=https://registry.npmjs.org
ENV npm_config_registry=${NPM_REGISTRY}
WORKDIR /src
COPY package.json pnpm-lock.yaml scripts/install-pnpm.mjs ./
RUN node install-pnpm.mjs && tar -xzf /tmp/pnpm.tgz --strip-components=1 -C /usr/local/bin package/pnpm && rm /tmp/pnpm.tgz
COPY pnpm-workspace.yaml ./
COPY scripts/require-pnpm.mjs ./scripts/require-pnpm.mjs
RUN --mount=type=cache,id=phyexp-pnpm-v12,target=/pnpm/store \
    pnpm install --frozen-lockfile --prefer-offline --store-dir=/pnpm/store
COPY tsconfig*.json vite.config.ts index.html ./
COPY src ./src
COPY public ./public
RUN pnpm build

FROM ${DOCKER_REGISTRY}/library/golang:1.27.4-trixie@sha256:0265811751813d84b20ece57dc7af6c2f9832595c5e8dc3d138f05aca9f9bf28 AS go-toolchain
FROM go-toolchain AS server
ARG GOPROXY=https://proxy.golang.org,direct
WORKDIR /src/server
COPY server/go.mod server/go.sum ./
RUN --mount=type=cache,id=phyexp-go-mod,target=/go/pkg/mod go mod download
COPY server ./
RUN --mount=type=cache,id=phyexp-go-mod,target=/go/pkg/mod \
    --mount=type=cache,id=phyexp-go-build,target=/root/.cache/go-build \
    report_revision=$(find . -type f -not -path './testdata/*' -print0 | sort -z | xargs -0 sha256sum | sha256sum | cut -d ' ' -f1) \
    && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.revision=${report_revision}" -o /reportd ./cmd/reportd

FROM ${DOCKER_REGISTRY}/library/debian:13.8-slim@sha256:8aa5a7bf5a1955bddbe7d74fcdd0b91ab30e74362a8b73af672b0481b35b44a0 AS render-runtime
COPY --from=go-toolchain /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=typst-toolchain /bin/typst /usr/local/bin/
COPY typst/fonts /usr/share/fonts/phyexp
ENV REPORT_FONT_DIR=/usr/share/fonts/phyexp
RUN cd /usr/share/fonts/phyexp && sha256sum -c SHA256SUMS \
    && typst --version | grep -F 'typst 0.15.1 ' \
    && typst fonts --ignore-system-fonts --font-path . | grep -Fx 'FandolSong'

FROM node-toolchain AS layout-qa
ARG DEBIAN_MIRROR=http://deb.debian.org
RUN --mount=type=cache,id=phyexp-trixie-archives,target=/var/cache/apt,sharing=locked \
    --mount=type=cache,id=phyexp-trixie-lists,target=/var/lib/apt/lists,sharing=locked \
    sed -i "s|http://deb.debian.org|${DEBIAN_MIRROR}|g" /etc/apt/sources.list.d/debian.sources \
    && rm -f /etc/apt/apt.conf.d/docker-clean && apt-get -o Acquire::Retries=2 -o Acquire::http::Timeout=30 update \
    && apt-get -o Acquire::Retries=2 -o Acquire::http::Timeout=30 install -y --no-install-recommends poppler-utils poppler-data
COPY scripts/test-layout.mjs /check-layout.mjs
COPY server/testdata/layout-baseline.json /layout-baseline.json
ENTRYPOINT ["node", "/check-layout.mjs", "--inside"]

FROM ${BROWSER_IMAGE} AS browser-qa
COPY --from=node-toolchain /usr/local/bin/node /usr/local/bin/node
WORKDIR /src
COPY --from=web /src/node_modules/.pnpm/playwright@*/node_modules/playwright/ ./node_modules/playwright/
COPY --from=web /src/node_modules/.pnpm/playwright-core@*/node_modules/playwright-core/ ./node_modules/playwright-core/
COPY package.json ./
COPY scripts ./scripts
COPY src ./src
COPY server/testdata ./server/testdata
ENTRYPOINT ["node"]

FROM render-runtime AS runtime
WORKDIR /app
RUN mkdir /data && chown 10001:10001 /data
COPY --from=server /reportd /app/reportd
COPY --from=web /src/dist /app/web
COPY typst/templates /app/typst/templates
ENV REPORT_ENV=production REPORT_HOST=0.0.0.0 REPORT_PORT=8000 \
    REPORT_DATA_DIR=/data REPORT_TEMPLATE_DIR=/app/typst/templates REPORT_STATIC_DIR=/app/web \
    TZ=Asia/Shanghai
USER 10001:10001
EXPOSE 8000
VOLUME ["/data"]
HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 CMD ["/app/reportd", "--healthcheck"]
ENTRYPOINT ["/app/reportd"]
