# check=skip=InvalidDefaultArgInFrom

# Bake supplies a digest-pinned source for every release. No floating fallback.
ARG FLINK_IMAGE
FROM ${FLINK_IMAGE} AS flink

FROM cgr.dev/chainguard/wolfi-base@sha256:046a67617955321254c25dcffa15f1e0d237249e244286edebf0e3a4ea526a22
# Apache's entrypoint expects jemalloc under the Debian multiarch path.
RUN set -eu; \
    apk upgrade --no-cache; \
    apk add --no-cache bash coreutils findutils gettext-envsubst libjemalloc2 \
        openjdk-17-default-jvm-headless openjdk-21-jre-headless procps snappy; \
    addgroup -S -g 9999 flink; \
    adduser -S -D -H -u 9999 -G flink -h /home/flink flink; \
    install -d -m 0700 -o flink -g flink /home/flink; \
    find /usr -type f -perm /6000 -exec chmod ug-s {} +; \
    libdir="/usr/lib/$(uname -m)-linux-gnu"; \
    mkdir -p "$libdir"; \
    test -f /usr/lib/libjemalloc.so.2; \
    ln -s /usr/lib/libjemalloc.so.2 "$libdir/libjemalloc.so"

ENV FLINK_HOME=/opt/flink JAVA_HOME=/usr/lib/jvm/default-jvm HOME=/home/flink
ENV JAVA_VERSION=17
ENV PATH="${FLINK_HOME}/bin:${PATH}"
WORKDIR /opt/flink
COPY --from=flink --chown=0:0 --chmod=0755 /docker-entrypoint.sh /docker-entrypoint.sh
# Allow entrypoint config updates, log writes and new plugin links. The sticky
# bit protects existing root-owned plugin directories against replacement.
# Normalize owner-only upstream directories in the same layer as the copy.
ARG FLINK_VERSION
RUN --mount=from=flink,source=/opt/flink,target=/mnt/flink \
    cp -a --no-preserve=ownership /mnt/flink/. ./ && \
    chmod -R u=rwX,go=rX . && \
    test -f "lib/flink-dist-$FLINK_VERSION.jar" && \
    install -d -m 0755 -o root -g root usrlib && \
    chown -R flink:flink conf log && \
    chgrp flink plugins && chmod 1775 plugins && \
    install -m 0600 -o flink -g flink /dev/null "$HOME/.flink-sql-history"

COPY --chown=0:0 --chmod=0755 containers/basis-java.sh /usr/local/bin/basis-java
LABEL org.opencontainers.image.source="https://github.com/Transductive/basis" \
      org.opencontainers.image.title="Basis Flink JVM" \
      org.opencontainers.image.version="${FLINK_VERSION}" \
      org.opencontainers.image.vendor="Transductive"
USER 9999:9999
RUN test -r "lib/flink-dist-$FLINK_VERSION.jar" && test -x bin/flink && basis-java true
EXPOSE 6123 8081
ENTRYPOINT ["/usr/local/bin/basis-java", "/docker-entrypoint.sh"]
CMD ["help"]
