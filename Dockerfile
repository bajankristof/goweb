# syntax=docker/dockerfile:1


# ------------------------------------------------------------------------------
# Frontend
# ------------------------------------------------------------------------------

FROM --platform=$BUILDPLATFORM node:26-trixie-slim AS frontend-base

WORKDIR /src/frontend
COPY frontend/package.json ./
RUN npm install -g --allow-scripts=pnpm "$(node -p 'require("./package.json").packageManager')"


FROM frontend-base AS frontend-development

RUN mkdir -p node_modules packages/ui/node_modules /pnpm/store \
 && chown -R node:node node_modules packages /pnpm/store

USER node

CMD ["sh", "-c", "pnpm install --frozen-lockfile --store-dir /pnpm/store && exec pnpm dev"]


FROM frontend-base AS frontend-build

COPY frontend/pnpm-lock.yaml frontend/pnpm-workspace.yaml ./
COPY frontend/packages/ui/package.json ./packages/ui/
RUN --mount=type=cache,target=/pnpm/store \
    pnpm install --frozen-lockfile --store-dir /pnpm/store
COPY frontend/ ./
RUN pnpm build


# ------------------------------------------------------------------------------
# Backend
# ------------------------------------------------------------------------------

FROM golang:1.27-trixie AS development

ENV GOCACHE=/go/cache \
    GOFLAGS=-buildvcs=false

RUN mkdir -p /go/pkg/mod /go/cache \
 && chmod 0777 /go/pkg/mod /go/cache

WORKDIR /src

CMD ["go", "tool", "air"]


FROM --platform=$BUILDPLATFORM golang:1.27-trixie AS build

WORKDIR /src
COPY . .
COPY --from=frontend-build /src/frontend/dist ./frontend/dist

ARG TARGETOS TARGETARCH
ARG VERSION=0.0.0-dev

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath \
      -ldflags "-s -w -X github.com/bajankristof/goweb.Version=${VERSION}" \
      -o /out/goweb ./cmd/goweb


# ------------------------------------------------------------------------------
# Production
# ------------------------------------------------------------------------------

FROM gcr.io/distroless/static-debian13:nonroot

ARG VERSION=0.0.0-dev
ARG REVISION=unknown

LABEL org.opencontainers.image.title="goweb" \
      org.opencontainers.image.source="https://github.com/bajankristof/goweb" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${REVISION}"

WORKDIR /app
COPY --from=build /out/goweb /usr/local/bin/goweb
COPY goweb.oci.toml /app/goweb.toml

USER nonroot:nonroot
EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/goweb"]
CMD ["serve"]
