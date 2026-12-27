# The build stages run on the build machine's own platform and cross-compile,
# so ARM images build as fast as the x86-64 one.
# Base images are pinned by digest; Dependabot moves the digests weekly.

# --- web app ---
FROM --platform=$BUILDPLATFORM node:26-alpine@sha256:5f34ae846dc28d3666d2929d94301a3cf79ca946c36f467525ee869dfb171e33 AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# --- backend ---
FROM --platform=$BUILDPLATFORM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS backend
# Build with the Go version that go.mod's toolchain line names (downloaded and checked
# against the Go checksum database), not whichever one the pinned image happens to have.
ENV GOTOOLCHAIN=auto
ARG TARGETOS TARGETARCH TARGETVARIANT VERSION=dev
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download && go version
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH GOARM=${TARGETVARIANT#v} \
    go build -trimpath -ldflags="-s -w -X github.com/selfhostit/pusere/app.Version=$VERSION" -o /pusere .

# --- runtime ---
FROM alpine:3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e AS runtime
# Take Alpine's security fixes now rather than waiting for the base image to be rebuilt.
RUN apk upgrade --no-cache \
    && apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 1000 app \
    && mkdir -p /app/pb_data && chown app:app /app/pb_data
WORKDIR /app
COPY --from=backend /pusere /app/pusere
COPY --from=web /web/dist /app/pb_public
USER app
VOLUME /app/pb_data
EXPOSE 8090
HEALTHCHECK --interval=60s --timeout=5s CMD wget -qO- http://127.0.0.1:8090/api/health || exit 1
CMD ["/app/pusere", "serve", "--http=0.0.0.0:8090", "--dir=/app/pb_data", "--publicDir=/app/pb_public"]
