# check=skip=InvalidDefaultArgInFrom

ARG SPARK_IMAGE
FROM ${SPARK_IMAGE} AS spark

FROM cgr.dev/chainguard/wolfi-base@sha256:046a67617955321254c25dcffa15f1e0d237249e244286edebf0e3a4ea526a22
RUN --mount=type=bind,source=containers/apache-spark/wolfi.packages,target=/tmp/wolfi.packages \
    set -eu; \
    apk upgrade --no-cache; \
    xargs apk add --no-cache < /tmp/wolfi.packages; \
    addgroup -S -g 9999 spark; \
    adduser -S -D -H -u 9999 -G spark -h /home/spark spark; \
    install -d -m 0700 -o spark -g spark /home/spark; \
    find /usr -type f -perm /6000 -exec chmod ug-s {} +; \
    test -x /usr/bin/tini; test -x /usr/bin/python3

ENV SPARK_HOME=/opt/spark JAVA_HOME=/usr/lib/jvm/default-jvm HOME=/home/spark \
    JAVA_VERSION=17 PYSPARK_PYTHON=/usr/bin/python3 PYTHONDONTWRITEBYTECODE=1
ENV PATH="${SPARK_HOME}/bin:${PATH}" \
    PYTHONPATH="${SPARK_HOME}/python:${SPARK_HOME}/python/lib/py4j.zip"

COPY --from=spark --chown=0:0 --chmod=0755 /opt/entrypoint.sh /opt/decom.sh /opt/
COPY --chown=0:0 --chmod=0755 containers/basis-java.sh /usr/local/bin/basis-java
ARG SPARK_VERSION
RUN --mount=from=spark,source=/opt/spark,target=/mnt/spark \
    set -eu; mkdir -p "$SPARK_HOME"; cd "$SPARK_HOME"; \
    cp -a --no-preserve=ownership /mnt/spark/. ./; chmod -R u=rwX,go=rX .; \
    test -f "jars/spark-core_2.13-$SPARK_VERSION.jar"; \
    set -- python/lib/py4j-*-src.zip; test -f "$1"; ln -s "/opt/spark/$1" python/lib/py4j.zip; \
    install -d -m 0755 -o spark -g spark work-dir logs work
LABEL org.opencontainers.image.source="https://github.com/Transductive/basis" \
      org.opencontainers.image.title="Basis Spark JVM Python 3" \
      org.opencontainers.image.version="${SPARK_VERSION}" \
      org.opencontainers.image.vendor="Transductive"
WORKDIR /opt/spark/work-dir
USER 9999:9999
RUN test -r "$SPARK_HOME/jars/spark-core_2.13-$SPARK_VERSION.jar" && test -x "$SPARK_HOME/bin/spark-submit"
ENTRYPOINT ["/usr/local/bin/basis-java", "/opt/entrypoint.sh"]
CMD ["spark-submit", "--version"]
