# tally: one static binary (CGO off; pure-Go SQLite) on distroless, non-root.
# The same image runs `tally serve` (default) and `tally backup` (backup CronJob).
FROM --platform=$BUILDPLATFORM golang:1.26 AS build
ARG TARGETOS TARGETARCH VERSION=dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/tally ./cmd/tally

FROM gcr.io/distroless/static-debian12:nonroot
LABEL org.opencontainers.image.source="https://github.com/jfryman/tally"
COPY --from=build /out/tally /usr/local/bin/tally
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/tally"]
CMD ["--config", "/etc/tally/tally.yaml", "serve"]
