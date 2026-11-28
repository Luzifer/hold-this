ARG SOURCE_DATE_EPOCH=0

FROM golang:1.27.4-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS builder

ARG SOURCE_DATE_EPOCH

COPY . /src/hold-this
WORKDIR /src/hold-this

ENV CGO_ENABLED=0 \
    GOBIN=/rootfs/usr/bin \
    GOTOOLCHAIN=local

RUN <<-EOF
  set -ex

  apk --no-cache add \
    git

  # Create base file layout
  install -dm0755 "${GOBIN}"

  # Build binary
  go install \
    -buildvcs=false \
    -ldflags "-s -X main.version=$(git describe --tags --always || echo dev)" \
    -mod=readonly \
    -modcacherw \
    -trimpath

  # Install tmp-dir for default user
  install -dm0755 -o 1000 -g 1000 /rootfs/tmp
EOF


FROM scratch

LABEL maintainer="Knut Ahlers <knut@ahlers.me>"

COPY --from=builder /rootfs/ /

EXPOSE 3000
USER 1000:1000

ENTRYPOINT ["/usr/bin/hold-this"]
