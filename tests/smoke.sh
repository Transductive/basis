#!/bin/bash
# Runs inside the image, through its normal entrypoint.
set -euo pipefail
trap 'echo "Failed at line $LINENO: $BASH_COMMAND" >&2' ERR

version=$1
# Wolfi includes private directories such as /usr/man. The build strips bits
# across all of /usr as root. Here we inspect what the runtime can traverse.
privileged=$(find /usr -type d ! -readable -prune -o -type f -perm /6000 -print -quit)
[[ -z "$privileged" ]]
case "$(id -un)" in
    spark)
        [[ $(id -u) == 185 && -w "$SPARK_HOME/work-dir" ]]
        [[ ! -w "$SPARK_HOME" && ! -w /opt/decom.sh ]]
        writable=$(find "$SPARK_HOME"/{bin,sbin,jars} -writable -print -quit)
        [[ -z "$writable" ]]
        examples=("$SPARK_HOME"/examples/jars/spark-examples_*-"$version".jar)
        [[ -f ${examples[0]} ]]
        timeout 90 "$SPARK_HOME/bin/spark-submit" --master 'local[2]' \
            --conf spark.ui.enabled=false --class org.apache.spark.examples.SparkPi \
            "${examples[0]}" 2 > /tmp/spark.out
        grep 'Pi is roughly 3\.' /tmp/spark.out
        ;;
    flink)
        [[ $(id -u) == 9999 && ! -w "$FLINK_HOME" ]]
        [[ -w "$FLINK_HOME/conf" && -w "$FLINK_HOME/log" ]]
        [[ -f "$FLINK_HOME/lib/flink-dist-$version.jar" ]]
        writable=$(find "$FLINK_HOME"/{bin,lib,opt} -writable -print -quit)
        [[ -z "$writable" ]]
        if [[ ${2:-} == flink-jvm ]]; then
            grep -qx 'ID=wolfi' /etc/os-release
            [[ $(id -g) == 9999 && ! -w /docker-entrypoint.sh ]]
            [[ -w "$FLINK_HOME/plugins" && -k "$FLINK_HOME/plugins" ]]
            [[ $(stat -c '%a' "$HOME/.flink-sql-history") == 600 ]]
            [[ -w "$HOME/.flink-sql-history" ]]
            [[ -f "$FLINK_HOME/lib/flink-scala_2.12-$version.jar" ]]
            java -version 2>&1 | grep -F 'version "21.'
            java -cp "$FLINK_HOME/lib/*" scala.tools.nsc.Main -version 2>&1 | grep -F 'version 2.12.'
            flink --version | grep -F "Version: $version"
            cat >/tmp/basis.sql <<'SQL'
SET 'execution.runtime-mode' = 'batch';
SET 'execution.target' = 'local';
SET 'parallelism.default' = '1';
SET 'sql-client.execution.result-mode' = 'tableau';
SELECT 20 + 22 AS total_x;
SQL
            timeout 90 sql-client.sh -f /tmp/basis.sql | tee /tmp/basis.out
            grep -Eq '\|[[:space:]]*42[[:space:]]*\|' /tmp/basis.out
        fi
        echo 'basis basis' > /tmp/words
        timeout 90 "$FLINK_HOME/bin/flink" run -t local -p 1 \
            "$FLINK_HOME/examples/streaming/WordCount.jar" \
            --input /tmp/words --output /tmp/counts
        grep -rF '(basis,2)' /tmp/counts
        ;;
    *) echo "Unexpected runtime identity: $(id)" >&2; exit 1 ;;
esac
