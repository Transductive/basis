+++
title = "Usage"
template = "page.html"
+++

Pick an [image family](/), open a release and copy its `FROM` line. Each version has a matching `-wolfi` alias. Both tags select the same build.

## Build locally

Install [mise](https://mise.jdx.dev/) and start Docker with a Linux builder. From the Basis repository, run the commands for the engine you need. Local builds work before an image is published.

```sh
mise install
FLINK_VERSION=2.4.0 mise run build
docker run --rm basis/flink-jvm:2.4.0 flink --version

SPARK_VERSION=4.1.4 mise run build
docker run --rm basis/spark-jvm-python3:4.1.4 spark-submit --version
```

In PowerShell, set `$env:SPARK_VERSION = '4.1.4'` before running `mise run build`. Clear it with `Remove-Item Env:SPARK_VERSION`. Set one engine filter at a time. Leave both unset to build the full matrix.

## Choose a JRE

Java 17 is the default. Set `JAVA_VERSION=21` across the cluster at startup to switch. Flink prints a link to the installed release’s [Java 21 guidance](https://nightlies.apache.org/flink/flink-docs-release-2.4/docs/deployment/java_compatibility/#java-21).

```sh
docker run --rm -e JAVA_VERSION=21 basis/spark-jvm-python3:4.1.4 java -version
docker exec -it worker basis-java bash
```

The second command opens a shell in an existing container named `worker`. The wrapper selects the JRE because `docker exec` skips the entrypoint.

## Add application code

Install your application and connectors when you build a downstream image. The runtime user (UID and GID 9999) can write job state and logs. Root owns the engine binaries and shared libraries.

For Flink, place application JARs in `usrlib`, shared dependencies in `lib` and isolated plugins in separate directories under `plugins`.

```dockerfile
FROM basis/flink-jvm:2.4.0
COPY --chmod=0644 job.jar /opt/flink/usrlib/job.jar
```

For Spark, copy your Python job and any shared connectors into the image. Match the connector to Spark 4.1 and Scala 2.13. The repository’s `examples/spark-iceberg` directory includes a tested Iceberg example.

```dockerfile
FROM basis/spark-jvm-python3:4.1.4
COPY --chmod=0644 job.py /opt/spark/job.py
CMD ["spark-submit", "/opt/spark/job.py"]
```

Use [ADD with a verified checksum](https://docs.docker.com/reference/dockerfile/#add---checksum) for remote artifacts and a separate builder stage with a secret mount for private downloads. Use the same application image across the cluster.

## Check your build

Run `mise run verify` to test both JREs and compare Trivy results with upstream. Run `mise run audit` for layer inspection and advisory data. [Method](/method/) explains how to read the results.
