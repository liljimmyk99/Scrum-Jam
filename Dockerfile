# Scrum Jam as one static binary in an empty image (docs/deploy.md).
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1 AS build
ARG TARGETOS TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /out/scrumjam ./cmd/scrumjam && \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /out/wscheck ./tools/wscheck && \
    mkdir -p /out/data

# Test tool for the tunnel, only built with --target wscheck.
FROM scratch AS wscheck
COPY --from=build /out/wscheck /wscheck
USER 65532:65532
ENTRYPOINT ["/wscheck"]

# The app; last, so it is the default target.
FROM scratch
COPY --from=build /out/scrumjam /scrumjam
# DATA_DIR for the team history; a new named volume mounted here takes this
# owner, so the non-root user can write it.
COPY --from=build --chown=65532:65532 /out/data /data
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/scrumjam"]
