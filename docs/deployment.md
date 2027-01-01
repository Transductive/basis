# Deploying Basis images

Use the image for the engine and release your application targets. The
plain version tag and its `-wolfi` alias identify the same build at publication.
A later refresh can move both tags. Pin a digest for repeatable deployments.

| GHCR repository | Tags |
| --- | --- |
| `ghcr.io/transductive/basis/flink-jvm` | Version and version with `-wolfi` |
| `ghcr.io/transductive/basis/spark-jvm-python3` | Version and version with `-wolfi` |
| `ghcr.io/transductive/basis/dev` | `latest` |
| `ghcr.io/transductive/basis/ops` | `latest` |

Use release tags or immutable digests for downstream builds. Tags beginning
with `candidate-` are temporary staging references. The shorter names in the version table
are local tags created by Bake. Use the GHCR prefix to pull a published image.

## Image tags

Bake pins the upstream distribution for each release.

| Repository | Included releases |
| --- | --- |
| `basis/spark-jvm-python3` | 4.1.4 |
| `basis/flink-jvm` | 2.4.0, 2.3.1, 2.3.0, 2.2.2, 2.2.1, 2.2.0, 2.1.3, 2.1.2, 2.1.1, 2.1.0, 2.0.2, 2.0.1, 2.0.0 |

```dockerfile
FROM ghcr.io/transductive/basis/spark-jvm-python3:4.1.4
```

```dockerfile
FROM ghcr.io/transductive/basis/flink-jvm:2.4.0
```

## Choose a Java runtime

Java 17 is the default. Set `JAVA_VERSION=21` at container startup to opt
into Java 21. The [Bash launcher](../containers/basis-java.sh)
sets `JAVA_HOME` and `PATH` before handing control to Apache's entrypoint.
It rejects values other than `17` or `21` and prints a warning to stderr
for Java 21 on Flink. It reads the installed version from `lib/flink-dist-*.jar`
and links to the matching minor release's Java guidance, for example
[Flink 2.0](https://nightlies.apache.org/flink/flink-docs-release-2.0/docs/deployment/java_compatibility/#java-21)
or [Flink 2.4](https://nightlies.apache.org/flink/flink-docs-release-2.4/docs/deployment/java_compatibility/#java-21).

```sh
docker run --rm ghcr.io/transductive/basis/flink-jvm:2.4.0-wolfi java -version
docker run --rm -e JAVA_VERSION=21 ghcr.io/transductive/basis/flink-jvm:2.4.0-wolfi java -version
```

Set the same value for JobManagers and TaskManagers. Recreate the containers
to change the runtime. For commands in a running container, use
`docker exec <container> basis-java flink --version` because Docker exec skips
the entrypoint. Leave Flink's `env.java.home` unset to use the selected JRE.

## Inspect a running container

For a container named `jm`, run `docker exec -it jm basis-java bash` to open
a shell with the selected JRE. Use `printenv JAVA_HOME FLINK_HOME`, `ps` or `flink --version`
to inspect the runtime. Bash and the Flink CLI run as the unprivileged Flink user.

## Build an application image

Place the Dockerfile next to the application JAR and build with
`docker build -t local/my-job .`. Use the same image on the JobManager
and TaskManagers. [The Flink guide](../containers/apache-flink/README.md)
covers shared libraries and isolated plugins.

```dockerfile
FROM ghcr.io/transductive/basis/flink-jvm:2.4.0
COPY --chmod=0644 job.jar /opt/flink/usrlib/job.jar
```

## Runtime permissions

- Both engines run as UID and GID 9999. Root owns the entrypoint, launchers and JARs.
  The build removes setuid and setgid bits from regular files under `/usr`.
- Flink can write configuration, logs and private CLI history. The sticky bit
  on `plugins` protects existing root-owned directories while allowing new links.
  Treat plugin inputs as trusted.
- Flink's JVM options reference `jdk.compiler`. The headless JRE reports
  warnings for these exports. Use a separate JDK to compile Java applications.

For complete applications, see [Flink with Iceberg](../examples/iceberg/README.md)
and [Spark with Iceberg](../examples/spark-iceberg/README.md).

---

[Contents](../README.md)   |   Next · [Tests and scan reports](verification.md)
