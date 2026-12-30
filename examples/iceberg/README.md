# Iceberg on Basis

This example adds the Iceberg 1.12.0 Flink 2.3 runtime and Hadoop 3.5.0 client
JARs to `basis/flink-jvm:2.3.1`. The [Dockerfile](Dockerfile) pins each Maven
Central artifact by SHA-256. The public artifacts are fetched at build time.
The base image retains its non-root user and entrypoint.

From the repository root, first build the 2.3.1 base with `mise run build`
and `FLINK_VERSION=2.3.1`. Then run

```sh
docker build -t local/iceberg-demo examples/iceberg
docker run --rm --hostname localhost --network none --cap-drop ALL --security-opt no-new-privileges local/iceberg-demo
```

The [demo](demo.sql) uses a Hadoop catalog in `/tmp/warehouse`, inserts
one row into an Iceberg table and reads back `42`. The warehouse disappears
when the container exits. This test needs no bucket, credentials or external
catalog. It does not test remote storage.

## Extend the dependency layer

Build just the dependencies with
`docker build --target iceberg -t local/flink-iceberg examples/iceberg`.
A downstream repository can then put its own job in the last layer.

```dockerfile
FROM local/flink-iceberg
COPY --chmod=0644 job.jar /opt/flink/usrlib/job.jar
```

Match the Iceberg runtime artifact to the Flink minor version. Check
[Iceberg's compatibility matrix](https://iceberg.apache.org/multi-engine-support/)
before upgrading and update each checksum from a trusted release. The Basis
scan report covers the base image. Scan the derived image separately.
