#!/bin/bash
set -euo pipefail

case "${JAVA_VERSION-17}" in
    17) JAVA_HOME=/usr/lib/jvm/java-17-openjdk ;;
    21) JAVA_HOME=/usr/lib/jvm/java-21-openjdk ;;
    *)
        printf 'Unsupported JAVA_VERSION=%q. Choose 17 or 21.\n' "$JAVA_VERSION" >&2
        exit 64
        ;;
esac

if [[ ${JAVA_VERSION-17} == 21 && -n ${FLINK_HOME:-} ]]; then
    # The installed release determines both the warning and the docs branch.
    dist=("$FLINK_HOME"/lib/flink-dist-*.jar)
    if [[ ${#dist[@]} != 1 || ! -f ${dist[0]} ||
          ! ${dist[0]##*/} =~ ^flink-dist-([0-9]+\.[0-9]+\.[0-9]+)\.jar$ ]]; then
        echo 'Cannot determine a unique Flink version from flink-dist-*.jar' >&2
        exit 65
    fi
    version=${BASH_REMATCH[1]}
    printf '%s\n' \
        "WARNING: Java 21 support is experimental in Apache Flink $version. Java 17 is recommended." \
        "https://nightlies.apache.org/flink/flink-docs-release-${version%.*}/docs/deployment/java_compatibility/#java-21" >&2
fi

export JAVA_HOME
export PATH="$JAVA_HOME/bin:$PATH"
exec "$@"
