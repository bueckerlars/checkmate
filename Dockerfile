# All build stages run natively and cross-compile, so multi-platform builds need no emulation.
FROM --platform=$BUILDPLATFORM node:26-alpine AS web
WORKDIR /web
RUN npm install -g pnpm@12
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS server
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY web/embed.go ./web/
COPY --from=web /web/dist ./web/dist
# The release tag, such as v1.2.3
ARG VERSION=dev
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w -X main.version=$VERSION" -o /checkmate ./cmd/checkmate && mkdir /data

# The official build of Stockfish, a separate program under the GPL-3.0. CI installs the same one.
FROM --platform=$BUILDPLATFORM alpine:3 AS stockfish
COPY scripts/stockfish.sh /
ARG TARGETARCH
RUN sh /stockfish.sh "$TARGETARCH" /stockfish

# Stockfish needs glibc and libstdc++.
FROM gcr.io/distroless/cc-debian13
COPY --from=stockfish /stockfish/stockfish /usr/local/bin/stockfish
COPY --from=stockfish /stockfish/COPYING /stockfish/SOURCE /usr/share/doc/stockfish/
COPY LICENSE /usr/share/doc/checkmate/
COPY --from=server /checkmate /checkmate
COPY --from=server --chown=1000:1000 /data /data
USER 1000:1000
LABEL org.opencontainers.image.description="Self-hosted chess for you and your friends, with Stockfish"
ENV CHECKMATE_DATABASE_PATH=/data/checkmate.db
VOLUME /data
EXPOSE 8080
ENTRYPOINT ["/checkmate"]
