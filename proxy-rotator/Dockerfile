FROM --platform=$BUILDPLATFORM golang:1.26.12-bookworm@sha256:d82c8c8dab5c865232fec0667bc1d1e7796800739ec1cac0c9ba88dd744adeb0 AS build
WORKDIR /src
COPY go.mod main.go ./
ARG TARGETOS=linux
ARG TARGETARCH
RUN set -eu; \
    case "${TARGETARCH}" in \
      amd64|arm64) ;; \
      *) echo "TARGETARCH must be amd64 or arm64, got '${TARGETARCH}'" >&2; exit 1 ;; \
    esac; \
    CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w" -o /out/proxy-rotator .; \
    go version -m /out/proxy-rotator | grep -q "GOARCH=${TARGETARCH}"

FROM scratch
COPY --from=build /out/proxy-rotator /proxy-rotator
USER 10001:10001
EXPOSE 3128
ENTRYPOINT ["/proxy-rotator"]
