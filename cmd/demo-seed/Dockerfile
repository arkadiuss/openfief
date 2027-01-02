# OpenFief demo data loader: loads the synthetic demo dataset into a demo database and exits. The image also holds
# /demo-history, the core's own code built with the tag demohistory, which plays the demo's agent history into that
# database (D-300, docs/dev/demo.md). Only a Job that names it runs it: the entrypoint is the loader.
# Built by CI from the repository root (scripts/ci-images.sh), for linux/amd64 and linux/arm64:
# the Go build runs on the build platform and cross-compiles.
# Base images are pinned by digest; Renovate updates tag and digest together.
FROM --platform=$BUILDPLATFORM golang:1.27.5-trixie@sha256:9e90ede802d84ae4c908cea5ebd9751386bd5c925d94e51c45b38844341e4e50 AS build
WORKDIR /src
# The core module and the SDK module build as one Go workspace (go.work). The repository is private, so
# the SDK can't be fetched as a module version: it is copied in, and the workspace's checksums are in go.work.sum.
COPY go.mod go.sum go.work go.work.sum ./
RUN GOWORK=off go mod download
COPY sdk/go/ sdk/go/
# The core's authorization model, and the scripted agent, whose script the history plays.
COPY authz/ authz/
COPY plugins/ plugins/
COPY cmd/ cmd/
COPY internal/ internal/
ARG TARGETOS
ARG TARGETARCH
# Go's build cache is a BuildKit cache mount: one Dockerfile reuses what another already compiled.
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags='-s -w' -o /out/demo-seed ./cmd/demo-seed && \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags='-s -w' -tags demohistory -o /out/demo-history ./cmd/core

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /out/demo-seed /demo-seed
COPY --from=build /out/demo-history /demo-history
# Numeric, not nonroot:nonroot: the pods run with runAsNonRoot, and the kubelet refuses to start a container
# whose image names its user, since it can't tell that a name isn't root (CreateContainerConfigError).
# 65532 is distroless's nonroot user and group.
USER 65532:65532
ENTRYPOINT ["/demo-seed"]
