ARG SOURCE_DATE_EPOCH=0

FROM golang:1.27.5-alpine@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1 AS builder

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
