FROM docker.io/library/golang:1.27.5-alpine3.25@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build

WORKDIR /src

# Alpine's base image ships no CA bundle (Alpine docker image).
RUN apk add --no-cache ca-certificates \
    && mkdir -p /tmp/ca/root \
    && apk fetch --no-cache -o /tmp/ca ca-certificates-bundle \
    && tar -xzf /tmp/ca/ca-certificates-bundle-20261020-r0.apk -C /tmp/ca/root etc/ssl/certs/ca-certificates.crt

COPY go.mod go.sum ./
RUN for attempt in 1 2 3; do \
      go mod download && exit 0; \
      status=$?; \
      if [ "$attempt" -eq 3 ]; then exit "$status"; fi; \
      echo "go mod download failed (attempt $attempt/3); retrying in $((attempt * 5))s" >&2; \
      sleep "$((attempt * 5))" || exit $?; \
    done

COPY deploy/observer/ ./deploy/observer/

ARG VERSION=""
ARG COMMIT=""
ARG OWNER=""
RUN case "$OWNER" in dannyota | dntmakers) ;; *) echo "OWNER must be dannyota or dntmakers" >&2; exit 1 ;; esac
RUN CGO_ENABLED=0 go -C deploy/observer build -trimpath \
    -ldflags "-s -w -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.owner=${OWNER}" \
    -o /out/observer ./cmd/observer
RUN CGO_ENABLED=0 go -C deploy/observer list -deps -json=ImportPath,Dir,Module ./cmd/observer > /out/golist.json

FROM docker.io/library/node:24.24.0-alpine3.25@sha256:deb5d6677935319519001805859a80efb24b45a7e9e291f574809f3b938eba6f AS licences

WORKDIR /src

COPY LICENSE THIRD_PARTY_NOTICES.md ./
COPY scripts/licences/ ./scripts/licences/
COPY third_party/licences/ ./third_party/licences/

ARG VERSION=""
RUN --mount=type=bind,from=build,source=/go/pkg/mod,target=/go/pkg/mod \
    --mount=type=bind,from=build,source=/usr/local/go,target=/usr/local/go \
    --mount=type=bind,from=build,source=/out/golist.json,target=/run/golist.json \
    node scripts/licences/generate.mjs go --image observer --list /run/golist.json \
        --goroot /usr/local/go --version "$VERSION" --out /out/licenses

FROM scratch AS runtime

COPY --from=build /tmp/ca/root/etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/observer /observer

USER 65532:65532

ENTRYPOINT ["/observer"]
CMD ["run", "--interval", "60s"]

FROM licences AS account

RUN --mount=type=bind,from=runtime,source=/,target=/rootfs \
    --mount=type=bind,source=deploy/observer/Dockerfile,target=/run/Dockerfile \
    node scripts/licences/generate.mjs account --image observer --rootfs /rootfs \
        --dockerfile /run/Dockerfile --version "$VERSION" --out /out/licenses

FROM runtime

COPY --from=account /out/licenses /licenses
