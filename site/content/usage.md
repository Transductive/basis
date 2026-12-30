+++
title = "Usage"
template = "page.html"
+++

Basis builds Apache Flink images locally. From the Basis repository, install [mise](https://mise.jdx.dev/) and start Docker with a Linux builder. The examples use Flink 2.4.0.

## Build an image

```sh
mise install
FLINK_VERSION=2.4.0 mise run build
docker run --rm basis/flink-jvm:2.4.0 flink --version
```

In PowerShell, set `$env:FLINK_VERSION = '2.4.0'` before running `mise run build`. Clear it with `Remove-Item Env:FLINK_VERSION` to select every release.

The tags `2.4.0` and `2.4.0-wolfi` point to the same image. Wolfi is the default for all listed Flink versions. Rebuilding can change the installed Wolfi packages.

## Choose a JRE

Java 17 is the default. Set `JAVA_VERSION=21` when creating both the JobManager and TaskManagers to opt into Java 21. The launcher prints the [experimental support guidance](https://nightlies.apache.org/flink/flink-docs-release-2.4/docs/deployment/java_compatibility/#java-21) for the installed release.

```sh
docker run --rm -e JAVA_VERSION=21 basis/flink-jvm:2.4.0 java -version
docker exec -it jm basis-java bash
```

The second command opens a shell in an existing container named `jm`. The wrapper selects the JRE because `docker exec` skips the entrypoint.

## Add a job

Prepare the application JAR on the host. Build the following Dockerfile with `job.jar` alongside it.

```dockerfile
FROM basis/flink-jvm:2.4.0
COPY --chmod=0644 job.jar /opt/flink/usrlib/job.jar
```

Use the same image on each node. Add shared connectors to `/opt/flink/lib/` during the build. Put isolated plugins in their own directories under `/opt/flink/plugins/`. For remote artifacts, use [ADD with a verified SHA-256 digest](https://docs.docker.com/reference/dockerfile/#add---checksum). Download private dependencies in a separate builder stage with a secret mount.

Flink runs as UID and GID 9999. It can update configuration, logs and plugin links. Installed binaries, libraries and application JARs remain root-owned.
