#!/bin/bash
set -euo pipefail

case "${JAVA_VERSION-17}" in
    17) JAVA_HOME=/usr/lib/jvm/java-17-openjdk ;;
    21)
        JAVA_HOME=/usr/lib/jvm/java-21-openjdk
        # Scope this advice to the release line covered by the linked docs.
        dist=("$FLINK_HOME"/lib/flink-dist-2.4.*.jar)
        if [[ -f ${dist[0]} ]]; then
            version=${dist[0]##*/flink-dist-}
            printf '%s\n' \
                "WARNING: Java 21 support is experimental in Apache Flink ${version%.jar}. Java 17 is recommended." \
                'https://nightlies.apache.org/flink/flink-docs-release-2.4/docs/deployment/java_compatibility/#java-21' >&2
        fi
        ;;
    *)
        printf 'Unsupported JAVA_VERSION=%q. Choose 17 or 21.\n' "$JAVA_VERSION" >&2
        exit 64
        ;;
esac

export JAVA_HOME
export PATH="$JAVA_HOME/bin:$PATH"
exec "$@"
