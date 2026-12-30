# syntax=docker/dockerfile:1
FROM ghcr.io/jdx/mise:2026.11.5@sha256:3beda11ba592da44277cac15061103b844c69420a55cb5c41694dc4f2734d0cb AS mise

FROM cgr.dev/chainguard/wolfi-base@sha256:046a67617955321254c25dcffa15f1e0d237249e244286edebf0e3a4ea526a22 AS dev
COPY --from=mise /usr/local/bin/mise /usr/local/bin/mise
ARG BASIS_UID=1000
ARG BASIS_GID=1000
RUN --mount=type=bind,source=containers/devx/wolfi.packages,target=/tmp/wolfi.packages \
    apk upgrade --no-cache && xargs apk add --no-cache < /tmp/wolfi.packages && \
    addgroup -g "$BASIS_GID" basis && adduser -D -u "$BASIS_UID" -G basis basis && \
    install -d -o basis -g basis /workspace /home/basis/.cache
ENV HOME=/home/basis MISE_TRUSTED_CONFIG_PATHS=/workspace MISE_YES=1
WORKDIR /workspace
USER basis
COPY --chown=basis:basis mise.toml .
RUN mise install --include-task-tools
LABEL org.opencontainers.image.source="https://github.com/Transductive/basis"
ENTRYPOINT ["mise", "run"]
CMD ["default"]

FROM dev AS ops
USER root
RUN --mount=type=bind,source=containers/devx/wolfi.ops.packages,target=/tmp/wolfi.packages \
    xargs apk add --no-cache < /tmp/wolfi.packages && docker buildx version
USER basis
