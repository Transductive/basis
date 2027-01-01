# Basis

Basis builds container images for Apache Flink and Apache Spark on Wolfi.
Each image keeps the JARs, startup scripts and licenses from a pinned Apache
release. This lets operators update the operating system packages without
changing the engine version their jobs depend on.

## Images

| Image | Runtime | Example |
| --- | --- | --- |
| [Apache Spark](containers/apache-spark/README.md) | Java 17 and 21, Scala 2.13, Python 3 | [Spark with Iceberg](examples/spark-iceberg/README.md) |
| [Apache Flink](containers/apache-flink/README.md) | Java 17 and 21, Scala 2.12 | [Flink with Iceberg](examples/iceberg/README.md) |

The default runtime is Java 17. Set `JAVA_VERSION=21` at container startup
to select Java 21. In a Flink cluster, use the same runtime on the JobManager
and every TaskManager.

## Guide

1. [Select an image](docs/deployment.md). Find the published tag, choose a
   runtime and package an application with its dependencies.
2. [Read a scan report](docs/verification.md). Compare the same Apache
   distribution on two base images and interpret the package findings.
3. [Build from source](CONTRIBUTING.md). Run a single version locally or
   verify the full matrix with the [task reference](docs/tasks.md).

The [published reports](https://transductive.github.io/basis/) describe a
particular build. Wolfi packages can change when an image is rebuilt.
Pin a digest to reproduce the image used in a deployment.

## License

Basis code is available under [Apache-2.0](LICENSE). Spark, Flink, Wolfi packages
and other bundled components retain their respective licenses. The site
ships [DM Sans](site/static/fonts/dm-sans-OFL.txt) and
[IBM Plex Mono](site/static/fonts/plex-mono-OFL.txt) under the SIL Open Font License.

[Report a vulnerability](SECURITY.md)
