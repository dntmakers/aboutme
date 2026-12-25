FROM mcr.microsoft.com/playwright:v1.66.1-noble@sha256:6e4815b5ff11cda4a541946976a4d75be8ad3aa034198628327e1e251067d79e

LABEL org.opencontainers.image.source="https://github.com/dannyota/aboutme" \
      org.opencontainers.image.description="HTTPS proof browser base: Playwright 1.66.1 noble with libnss3-tools 2:3.98-1ubuntu0.3" \
      io.aboutme.dev-https-browser-base.playwright="1.66.1" \
      io.aboutme.dev-https-browser-base.libnss3-tools="2:3.98-1ubuntu0.3"

USER root

ARG NODE_VERSION=24.24.0
RUN npm install --prefix /tmp/pinned-node --ignore-scripts "node-linux-x64@${NODE_VERSION}" \
    && install -m 0755 /tmp/pinned-node/node_modules/node-linux-x64/bin/node /usr/local/bin/node \
    && test "$(node --version)" = "v${NODE_VERSION}" \
    && rm -rf /tmp/pinned-node \
    && npm cache clean --force

RUN apt-get -o Acquire::Retries=5 update \
    && apt-get install -y --no-install-recommends libnss3-tools=2:3.98-1ubuntu0.3 \
    && rm -rf /var/lib/apt/lists/*
