# OpenFief's first-party EODHD market-data connector plugin (D-22, D-51, D-49). Built by CI from the repository root
# (scripts/ci-images.sh), for linux/amd64 and linux/arm64: the Go build runs on the build platform and cross-compiles.
# Base images are pinned by digest; Renovate updates tag and digest together.
FROM --platform=$BUILDPLATFORM golang:1.27.5-trixie@sha256:9e90ede802d84ae4c908cea5ebd9751386bd5c925d94e51c45b38844341e4e50 AS build
WORKDIR /src
# The core module and the SDK module build as one Go workspace (go.work). The SDK can't be fetched as a module
# version yet: it is copied in, and the workspace's checksums are in go.work.sum.
COPY go.mod go.sum go.work go.work.sum ./
RUN GOWORK=off go mod download
COPY sdk/go/ sdk/go/
COPY internal/ internal/
COPY plugins/ plugins/
ARG TARGETOS
ARG TARGETARCH
# Go's build cache is a BuildKit cache mount: one Dockerfile reuses what another already compiled.
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags='-s -w' -o /out/plugin ./plugins/eodhd

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
# The plugin's manifest (D-42), signed with the image: written from manifest.json by `task plugins:labels`.
LABEL io.openfief.plugin.manifest='{"capabilities":["connector"],"clusterService":{"description":"an in-cluster HTTPS service to call instead of EODHD, at the baseUrl path, its certificate issued for the baseUrl host"},"configSchema":{"additionalProperties":false,"properties":{"baseUrl":{"default":"https://eodhd.com","description":"The EODHD API, or a mirror of it: an https URL; the install shows its host and the grant approves it","maxLength":2048,"pattern":"^https://[A-Za-z0-9.-]+(:[0-9]{1,5})?(/[^?#\\s]*)?$","type":"string"},"indices":{"items":{"additionalProperties":false,"properties":{"name":{"minLength":1,"type":"string"},"ticker":{"pattern":"^[A-Za-z0-9_-]+[.]INDX$","type":"string"}},"required":["name","ticker"],"type":"object"},"type":"array"},"instruments":{"items":{"additionalProperties":false,"properties":{"exchange":{"enum":["WAR","LSE","XETRA","PA","AS","BR","LS","IR","MI","OL"]},"isin":{"pattern":"^[A-Z]{2}[A-Z0-9]{9}[0-9]$","type":"string"},"symbol":{"minLength":1,"type":"string"}},"required":["isin"],"type":"object"},"type":"array"},"start":{"maxLength":10,"minLength":10,"pattern":"^[0-9]{4}-[0-9]{2}-[0-9]{2}","type":"string"}},"type":"object"},"egress":["eodhd.com"],"egressFromConfig":["baseUrl"],"fiefInstruments":true,"indexLevels":true,"institutions":["eodhd"],"marketData":true,"secrets":[{"mountPath":"/etc/openfief/eodhd","role":"api-token"},{"mountPath":"/etc/openfief/ca-bundle","optional":true,"role":"ca-bundle"}]}'
COPY --from=build /out/plugin /plugin
# Numeric, not nonroot:nonroot: the pods run with runAsNonRoot, and the kubelet refuses to start a container
# whose image names its user, since it can't tell that a name isn't root (CreateContainerConfigError).
# 65532 is distroless's nonroot user and group.
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/plugin"]
