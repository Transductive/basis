# Basis

**Hardened base images for Apache Spark and Apache Flink.** A Transductive project.

Basis starts with the Apache project's Ubuntu images, applies available OS
upgrades and limits what the runtime account can change. This first set of
local builds targets Java and Scala workloads on Linux. It has no Python or R
support guarantee.

| Bake target | Local image | Apache base | Runtime UID and GID |
| --- | --- | --- | --- |
| `spark3` | `basis/spark:3.5.10-java17` | Spark 3.5.10, Scala 2.12 | 185 |
| `spark4` | `basis/spark:4.3.0-java17` | Spark 4.3.0, Scala 2.13 | 185 |
| `flink1` | `basis/flink:1.20.6-java17` | Flink 1.20.6, Scala 2.12 | 9999 |
| `flink2` | `basis/flink:2.4.0-java17` | Flink 2.4.0, Scala 2.12 | 9999 |

## Build locally

Use Docker with Buildx and a Linux builder. Run from the repository root.
The [Bake file](docker-bake.hcl) supplies the required `BASE` argument for
each [Spark](containers/spark/Dockerfile) and [Flink](containers/flink/Dockerfile)
build. Tags are local development names. No registry upload is needed.

```sh
docker buildx bake --check
docker buildx bake --load
```

To build one target and force a fresh package check, run
`docker buildx bake --no-cache --load spark4`. A cached build can reuse the
previous package layer. The Apache image digests are pinned, but Ubuntu's
package repositories change over time. Update the version, digest and output
tag together when changing an upstream release.

## Verify the images

Run `./tests/smoke.ps1` in PowerShell after building all four images. The
tests use each image's entrypoint with networking disabled, Linux capabilities
dropped and privilege escalation disabled. They check permissions, run SparkPi
or WordCount locally and verify the result. To test a single image from a
Linux shell, use the version from its tag.

```sh
docker run --rm --pull=never --network=none --hostname=localhost \
  --cap-drop=ALL --security-opt=no-new-privileges \
  --mount "type=bind,src=$PWD/tests,dst=/tests,readonly" \
  basis/flink:2.4.0-java17 bash /tests/smoke.sh 2.4.0
```

## Export for containerd

Use a builder with the [OCI exporter](https://docs.docker.com/build/exporters/oci-docker/).
Create a `dist` directory if needed. The archive targets the builder's default
platform. Use a matching Linux host for import.

```sh
docker buildx bake flink2 --set "flink2.output=type=oci,dest=dist/flink2.tar"
```

Copy the archive to the destination. The following commands use containerd's
default namespace and require access to its socket.

```sh
ctr images import flink2.tar
ctr images ls
```

Docker is only used here to build the archive. For Kubernetes, use a registry
that the nodes can access or import into the namespace used by the cluster's
containerd integration on each relevant node.

## What changes

- [Ubuntu provisioning](provision/ubuntu-upgrade.sh) refreshes package indexes,
  applies `apt-get upgrade` and clears the package cache. This does not upgrade
  the bundled JVM or replace application JARs.
- Both images remove setuid and setgid bits from regular files under `/usr`.
  The runtime user cannot overwrite framework launchers or core libraries.
  Changing ownership in a derived image adds another copy of those files to
  the image layers.
- Spark keeps `work-dir`, `work` and `logs` writable under `/opt/spark`.
- Flink keeps `conf`, `log` and `plugins` writable under `/opt/flink` for the
  upstream entrypoint. Treat plugins and configuration as trusted inputs.

These tests cover local jobs on Linux amd64. They do not establish cluster
compatibility or assess vulnerabilities. Scanning, signing and scheduled
rebuilds are outside this initial local setup.

## Machine images

Bootable images would use separate [Packer](https://developer.hashicorp.com/packer)
templates for QEMU or cloud providers. A template could reuse the Ubuntu
upgrade script on a compatible guest. Keep privilege changes scoped to the
container Dockerfiles. A VM needs its own policies and tests for login,
services, boot and kernel updates.
