#!/bin/bash
set -euo pipefail
version=$1
java=$2
grep -qx 'ID=wolfi' /etc/os-release
[[ $(id -un) == spark && $(id -u) == 9999 && $(id -g) == 9999 ]]
[[ -w $HOME && -w $SPARK_HOME/work-dir && ! -w $SPARK_HOME && ! -w /opt/entrypoint.sh ]]
writable=$(find "$SPARK_HOME"/{bin,jars,python} -writable -print -quit)
[[ -z $writable ]]
[[ $JAVA_VERSION == "$java" && $JAVA_HOME == "/usr/lib/jvm/java-$java-openjdk" ]]
java -version 2>&1 | grep -F "version \"$java."
[[ -z $(JAVA_VERSION=21 basis-java true 2>&1) ]]
export SPARK_LOCAL_IP=127.0.0.1
spark-submit --version 2>&1 | tee /tmp/version
grep -F "version $version" /tmp/version
grep -F 'Scala version 2.13.' /tmp/version
timeout 90 python3 - "$version" <<'PY'
import sys, pyspark
from pyspark.sql import SparkSession

assert pyspark.__version__ == sys.argv[1]
spark = (SparkSession.builder.master("local[2]").appName("basis")
         .config("spark.ui.enabled", "false").getOrCreate())
assert spark.sql("SELECT 40 + 2").first()[0] == 42
assert spark.sparkContext.parallelize([1, 2, 3]).map(lambda x: x * 7).sum() == 42
spark.stop()
print("Spark SQL and Python workers returned 42")
PY
