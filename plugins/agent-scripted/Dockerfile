# OpenFief's first-party scripted agent (D-233, D-263). Built by CI from the repository root
# (scripts/ci-images.sh), for linux/amd64 and linux/arm64: the Go build runs on the build platform and cross-compiles.
# Base images are pinned by digest; Renovate updates tag and digest together.
FROM --platform=$BUILDPLATFORM golang:1.27.5-trixie@sha256:9e90ede802d84ae4c908cea5ebd9751386bd5c925d94e51c45b38844341e4e50 AS build
WORKDIR /src
# The core module and the SDK module build as one Go workspace (go.work). The SDK can't be fetched as a module
# version yet: it is copied in, and the workspace's checksums are in go.work.sum.
COPY go.mod go.sum go.work go.work.sum ./
RUN GOWORK=off go mod download
COPY sdk/go/ sdk/go/
COPY plugins/ plugins/
ARG TARGETOS
ARG TARGETARCH
# Go's build cache is a BuildKit cache mount: one Dockerfile reuses what another already compiled.
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags='-s -w' -o /out/plugin ./plugins/agent-scripted

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
# The plugin's manifest (D-42), signed with the image: written from manifest.json by `task plugins:labels`.
LABEL io.openfief.plugin.manifest='{"capabilities":["agent"],"configSchema":{"additionalProperties":false,"properties":{"lowTurnoverIsin":{"description":"refusals only: an instrument of the fief whose turnover is under the least the fief allows","pattern":"^[A-Z]{2}[A-Z0-9]{9}[0-9]$","type":"string"},"script":{"description":"What the agent does: trade day by day, send 50 intents at once, send one intent that each rule denies, or keep one order open","enum":["trade","burst","refusals","resting"]},"unlisted":{"additionalProperties":false,"description":"refusals only: an instrument the fief may not buy","properties":{"isin":{"pattern":"^[A-Z]{2}[A-Z0-9]{9}[0-9]$","type":"string"},"limitPrice":{"description":"A limit price near its quote, a decimal string in the currency of the lease","pattern":"^[0-9]{1,12}([.][0-9]{1,12})?$","type":"string"},"symbol":{"pattern":"^[A-Z0-9][A-Z0-9.-]{0,19}$","type":"string"}},"required":["isin","symbol","limitPrice"],"type":"object"}},"required":["script"],"type":"object"}}'
COPY --from=build /out/plugin /plugin
# Numeric, not nonroot:nonroot: the pods run with runAsNonRoot, and the kubelet refuses to start a container
# whose image names its user, since it can't tell that a name isn't root (CreateContainerConfigError).
# 65532 is distroless's nonroot user and group.
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/plugin"]
