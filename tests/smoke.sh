#!/bin/bash
# Runs inside the image, through its normal entrypoint.
set -euo pipefail
trap 'echo "Failed at line $LINENO: $BASH_COMMAND" >&2' ERR

version=$1
expected_java=$2
grep -qx 'ID=wolfi' /etc/os-release
[[ $(id -un) == flink && $(id -u) == 9999 && $(id -g) == 9999 ]]

# Wolfi includes private directories such as /usr/man. The build strips bits
# across all of /usr as root. Here we inspect what the runtime can traverse.
privileged=$(find /usr -type d ! -readable -prune -o -type f -perm /6000 -print -quit)
[[ -z "$privileged" ]]
[[ ! -w "$FLINK_HOME" && ! -w /docker-entrypoint.sh && ! -w /usr/local/bin/basis-java ]]
[[ -w "$FLINK_HOME/conf" && -w "$FLINK_HOME/log" ]]
[[ -f "$FLINK_HOME/lib/flink-dist-$version.jar" ]]
[[ $(stat -c '%u:%g:%a' "$FLINK_HOME/usrlib") == 0:0:755 ]]
writable=$(find "$FLINK_HOME"/{bin,lib,opt,usrlib} -writable -print -quit)
[[ -z "$writable" ]]
[[ -w "$FLINK_HOME/plugins" && -k "$FLINK_HOME/plugins" ]]
[[ $(stat -c '%a' "$HOME/.flink-sql-history") == 600 ]]
[[ -w "$HOME/.flink-sql-history" ]]

[[ -f "$FLINK_HOME/lib/flink-scala_2.12-$version.jar" ]]
[[ $JAVA_VERSION == "$expected_java" && $JAVA_HOME == "/usr/lib/jvm/java-$expected_java-openjdk" ]]
[[ $(command -v java) == "$JAVA_HOME/bin/java" ]]
java -version 2>&1 | grep -F "version \"$expected_java."
[[ -z $(JAVA_VERSION=17 basis-java true 2>&1) ]]
warning=$(JAVA_VERSION=21 basis-java true 2>&1)
[[ $warning == *"Java 21 support is experimental in Apache Flink $version."* ]]
[[ $warning == *"https://nightlies.apache.org/flink/flink-docs-release-${version%.*}/docs/deployment/java_compatibility/#java-21" ]]
if JAVA_VERSION=11 basis-java true 2>/dev/null; then
    echo 'Unsupported Java version was accepted' >&2
    exit 1
else
    [[ $? == 64 ]]
fi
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

echo 'basis basis' > /tmp/words
timeout 90 "$FLINK_HOME/bin/flink" run -t local -p 1 \
    "$FLINK_HOME/examples/streaming/WordCount.jar" \
    --input /tmp/words --output /tmp/counts
grep -rF '(basis,2)' /tmp/counts
