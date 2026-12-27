FROM docker.io/library/golang:1.27.5-alpine3.24@sha256:73ccbb50bd7aee45389a12248d61e76f144a841429551fd6208201b535b09868 AS caddy-build
WORKDIR /src
COPY deploy/caddy/production/build/ ./
RUN for attempt in 1 2 3; do \
      go mod download && exit 0; \
      status=$?; \
      if [ "$attempt" -eq 3 ]; then exit "$status"; fi; \
      echo "go mod download failed (attempt $attempt/3); retrying in $((attempt * 5))s" >&2; \
      sleep "$((attempt * 5))" || exit $?; \
    done
RUN CGO_ENABLED=0 go build -tags=coraza.disabled_operators.validateSchema,nomysql -mod=readonly -trimpath -ldflags="-s -w" -o /out/caddy .
RUN CGO_ENABLED=0 go list -tags=coraza.disabled_operators.validateSchema,nomysql -mod=readonly \
    -deps -json=ImportPath,Dir,Module . > /out/golist.json

FROM docker.io/library/alpine:3.24@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf AS render
RUN apk add --no-cache bash grep openssl
COPY deploy/caddy/production/render.sh /render.sh
COPY deploy/caddy/public-roots.generated.caddy /generated.caddy
RUN bash /render.sh /generated.caddy >/routes.caddy
COPY deploy/caddy/production/maintenance-render.sh /maintenance-render.sh
COPY deploy/caddy/production/maintenance.html /maintenance.html
RUN bash /maintenance-render.sh /maintenance.html >/maintenance.generated.caddy

FROM docker.io/library/node:24.22.2-alpine3.24@sha256:8a32c8cf649a49915a66e81e7a609223c708d0adabf288ee3f4077d765542f85 AS licences

WORKDIR /src

COPY LICENSE THIRD_PARTY_NOTICES.md ./
COPY scripts/licences/ ./scripts/licences/
COPY third_party/licences/ ./third_party/licences/

ARG VERSION=""
RUN --mount=type=bind,from=caddy-build,source=/go/pkg/mod,target=/go/pkg/mod \
    --mount=type=bind,from=caddy-build,source=/usr/local/go,target=/usr/local/go \
    --mount=type=bind,from=caddy-build,source=/out/golist.json,target=/run/golist.json \
    node scripts/licences/generate.mjs go --image caddy --list /run/golist.json \
        --goroot /usr/local/go --version "$VERSION" --out /out/licenses

FROM docker.io/library/alpine:3.24@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf AS alpine-base

FROM docker.io/library/alpine:3.24@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf AS runtime
RUN apk upgrade --no-cache \
    && apk add --no-cache ca-certificates mailcap \
    && addgroup -S -g 10001 caddy \
    && adduser -S -D -H -u 10001 -G caddy -h /data -s /sbin/nologin caddy \
    && mkdir -p /config/caddy /data/caddy /etc/caddy /run/caddy /var/log/caddy/waf /var/log/caddy/crowdsec \
    && chown 10001:10001 /config/caddy /data/caddy /var/log/caddy/waf /var/log/caddy/crowdsec \
    && chmod 0700 /config/caddy /data/caddy /var/log/caddy/waf /var/log/caddy/crowdsec \
    && chmod 1777 /run/caddy
ENV XDG_CONFIG_HOME=/config XDG_DATA_HOME=/data
COPY --from=caddy-build /out/caddy /usr/bin/caddy
COPY deploy/caddy/production/Caddyfile /etc/caddy/Caddyfile
COPY deploy/caddy/production/Caddyfile.maintenance /etc/caddy/Caddyfile.maintenance
COPY deploy/caddy/production/edges/ /etc/caddy/edges/
COPY deploy/caddy/production/coraza/ /etc/caddy/coraza/
COPY --from=render /routes.caddy /etc/caddy/routes.caddy
COPY --from=render /maintenance.generated.caddy /etc/caddy/maintenance.generated.caddy
COPY deploy/caddy/production/maintenance.html /etc/caddy/maintenance-site/maintenance.html
COPY --chmod=0755 deploy/caddy/production/entrypoint.sh /usr/local/bin/aboutme-caddy
USER 10001:10001
ENTRYPOINT ["/usr/local/bin/aboutme-caddy"]

FROM runtime AS apk-policy
USER root
RUN apk policy --no-cache $(apk info -q) > /tmp/apk-policy

FROM licences AS account
RUN --mount=type=bind,from=runtime,source=/,target=/rootfs \
    --mount=type=bind,from=alpine-base,source=/,target=/base-rootfs \
    --mount=type=bind,from=apk-policy,source=/tmp/apk-policy,target=/run/apk-policy \
    --mount=type=bind,source=deploy/caddy/production/Dockerfile,target=/run/Dockerfile \
    node scripts/licences/generate.mjs account --image caddy --rootfs /rootfs \
        --base-rootfs /base-rootfs --dockerfile /run/Dockerfile --apk-policy /run/apk-policy \
        --version "$VERSION" --out /out/licenses

FROM runtime
COPY --from=account /out/licenses /licenses
