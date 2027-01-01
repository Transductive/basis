# Basis

Basis explores how container vulnerability remediation can keep pace with
AI-assisted vulnerability discovery. Our goal is just-in-time patching
for applications that need to stay on a particular release.

## Patching Between Engine Releases

We use Apache Flink and Apache Spark as test cases. When Wolfi publishes
a security fix for OpenJDK, we can rebuild either image with the patched
Java runtime while keeping the Apache distribution and its bundled JARs
intact.

To shorten the time from a fix to a tested image, we check for package
updates every 15 minutes. Before publication, we run
[cluster tests](docs/verification.md) on Java 17 and 21 and scan the rebuilt
image and its upstream counterpart using the same vulnerability database.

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

[Transductive OSS](https://transductive.github.io/) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md)
