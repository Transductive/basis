# PySpark with Apache Iceberg

The [Dockerfile](Dockerfile) adds the [Iceberg Spark 4.1 runtime](https://iceberg.apache.org/multi-engine-support/)
for Scala 2.13 to a local Basis image. Docker checks the SHA-256 of the
1.12.0 JAR at build time. The [job](demo.py) creates a local Hadoop catalog,
writes one row and reads it back with Spark SQL.

From the repository root in Bash, run

```sh
SPARK_VERSION=4.1.4 mise run build
docker build -t local/spark-iceberg examples/spark-iceberg
docker run --rm --network=none --cap-drop=ALL --security-opt=no-new-privileges local/spark-iceberg
docker run --rm --network=none --cap-drop=ALL --security-opt=no-new-privileges -e JAVA_VERSION=21 local/spark-iceberg
```

Both runs should print `Iceberg round trip returned 42`. The warehouse
lives in the disposable container under `/tmp/warehouse`. The connector is
part of this downstream example and falls outside the published base image
scan counts.
