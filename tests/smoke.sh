#!/bin/bash
# Runs inside the image, through its normal entrypoint.
set -euo pipefail
trap 'echo "Failed at line $LINENO: $BASH_COMMAND" >&2' ERR

version=$1
privileged=$(find /usr -type f -perm /6000 -print -quit)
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
        echo 'basis basis' > /tmp/words
        timeout 90 "$FLINK_HOME/bin/flink" run -t local -p 1 \
            "$FLINK_HOME/examples/streaming/WordCount.jar" \
            --input /tmp/words --output /tmp/counts
        grep -rF '(basis,2)' /tmp/counts
        ;;
    *) echo "Unexpected runtime identity: $(id)" >&2; exit 1 ;;
esac
