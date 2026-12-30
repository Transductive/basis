# Basis

**Hardened base images for Apache Spark and Apache Flink.** A Transductive project.

The default build is **flink-jvm** on Wolfi with OpenJDK 21 and Scala 2.12.
The [Dockerfile](containers/apache-flink/wolfi.Dockerfile) copies the installed
`/opt/flink` tree and `/docker-entrypoint.sh` directly from Apache's pinned
`flink:2.4.0-java21` image. Wolfi supplies the operating system, Bash, the
headless JRE and native libraries. The build keeps the Apache CLI, examples,
optional connectors, licenses and bundled Scala JARs.

## Build locally

The [Bake file](docker-bake.hcl) defines one default target and two local
tags for the same image, `basis/flink-jvm:2.4.0-java21-wolfi` and
`basis/flink-jvm:s240-j21-wolfi`. The earlier Java 17 Ubuntu builds are
separate under the `legacy` group.

Use Docker with Buildx and a Linux builder. Run from the repository root.

```sh
docker buildx bake --print
docker buildx bake --check
docker buildx bake --load
docker run --rm --pull=never basis/flink-jvm:s240-j21-wolfi flink --version
```

Run `docker buildx bake --no-cache --load flink-jvm` to refresh Wolfi packages.
Both image inputs are pinned by digest. The APK repositories change over time.
When upgrading Flink, update the Apache reference and both tags together.

## Runtime permissions

- Flink runs as UID and GID 9999. Root owns the entrypoint, launchers and JARs.
  The build removes setuid and setgid bits from regular files in `/usr`.
- The runtime can write configuration, logs and a private home directory for
  CLI history. The sticky bit on `plugins` lets the entrypoint add links while
  protecting existing root-owned directories. Treat plugin inputs as trusted.
- Apache's JVM options reference `jdk.compiler`. The headless JRE reports
  warnings for these exports. Use a separate JDK to compile Java applications.

## Verify the image

Run `./tests/smoke.ps1` in PowerShell. It reads Bake's default target, verifies
that both tags resolve to the same image and runs the [smoke test](tests/smoke.sh)
through Apache's entrypoint. The test checks Wolfi, Java, Scala, Flink and file
permissions, then runs a local SQL query and WordCount with networking disabled
and all Linux capabilities dropped. The equivalent job test in a Linux shell is

```sh
docker run --rm --pull=never --network=none --hostname=localhost \
  --cap-drop=ALL --security-opt=no-new-privileges \
  --mount "type=bind,src=$PWD/tests,dst=/tests,readonly" \
  basis/flink-jvm:s240-j21-wolfi bash /tests/smoke.sh 2.4.0 flink-jvm
```

## Export for containerd

Use a builder with the [OCI exporter](https://docs.docker.com/build/exporters/oci-docker/).
Create a `dist` directory if needed. The archive targets the builder's default
platform. Use a matching Linux host for import.

```sh
docker buildx bake flink-jvm --set "flink-jvm.output=type=oci,dest=dist/flink-jvm.tar"
```

Copy the archive to the destination. The following commands use containerd's
default namespace and require access to its socket.

```sh
ctr images import flink-jvm.tar
ctr images ls
```

Docker is only used here to build the archive. For Kubernetes, use a registry
that the nodes can access or import into the namespace used by the cluster's
containerd integration on each relevant node.

## Earlier local targets

| Bake target | Local image | Apache base | Runtime UID and GID |
| --- | --- | --- | --- |
| `spark3` | `basis/spark:3.5.10-java17` | Spark 3.5.10, Scala 2.12 | 185 |
| `spark4` | `basis/spark:4.3.0-java17` | Spark 4.3.0, Scala 2.13 | 185 |
| `flink1` | `basis/flink:1.20.6-java17` | Flink 1.20.6, Scala 2.12 | 9999 |
| `flink2` | `basis/flink:2.4.0-java17` | Flink 2.4.0, Scala 2.12 | 9999 |

These tests cover local jobs on Linux amd64. They do not establish cluster
compatibility or assess vulnerabilities. Scanning, signing and scheduled
rebuilds are outside this initial local setup.

## Machine images

Bootable images would use separate [Packer](https://developer.hashicorp.com/packer)
templates for QEMU or cloud providers. A template could reuse the Ubuntu
upgrade script on a compatible guest. Keep privilege changes scoped to the
container Dockerfiles. A VM needs its own policies and tests for login,
services, boot and kernel updates.
