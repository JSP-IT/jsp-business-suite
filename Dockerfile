# syntax=docker/dockerfile:1
# The build stage runs on the build machine and cross-compiles, so multi-arch images need no emulation.
FROM --platform=$BUILDPLATFORM golang:1.27.5 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
# Set by BuildKit for the platform being built. They must not have defaults: a default would win over that value.
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" \
      -o /out/suite-portal ./cmd/suite-portal \
 && mkdir -p /out/data

# A minimal image: the static binary, CA certificates and time zone data; no shell.
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/suite-portal /usr/local/bin/suite-portal
# The dashboard's own database (people's layouts) lives in /data, a volume owned by the nonroot user.
COPY --from=build --chown=65532:65532 /out/data /data
COPY LICENSE THIRD_PARTY_LICENSES.txt /usr/share/doc/suite-portal/
ENV HOST=0.0.0.0 \
    PORT=8080
EXPOSE 8080
USER nonroot:nonroot
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD ["/usr/local/bin/suite-portal", "healthcheck"]
ENTRYPOINT ["/usr/local/bin/suite-portal"]
CMD ["serve"]
