# Flink JVM base image

`basis/flink-jvm:<version>` selects Wolfi. Add `-wolfi` to make the OS explicit.
The [release matrix](../../docker-bake.hcl) pins each Apache Java 21 source
image by digest. The [Dockerfile](wolfi.Dockerfile) copies its installed Flink
tree and entrypoint. Wolfi supplies the system libraries and both headless JREs.

## Extend at build time

Build the desired Basis release locally before building a downstream image.
Use `COPY` for local artifacts and a checksum-pinned `ADD` for public downloads.
See the [Iceberg example](../../examples/iceberg/README.md) for a working
SQL catalog and a separate application layer.

| Destination | Contents | Permission for UID 9999 |
| --- | --- | --- |
| `/opt/flink/usrlib/` | Application JARs | Read and traverse |
| `/opt/flink/lib/` | Shared libraries on the Flink classpath | Read and traverse |
| `/opt/flink/opt/` | Optional artifacts | Read and traverse |
| `/opt/flink/plugins/<name>/` | Isolated plugin and its dependencies | Root-owned directories are protected |
| `/opt/flink/conf/`, `/opt/flink/log/` | Entrypoint configuration and logs | Read and write |
| `/home/flink/` | CLI history and workspace | Private to Flink |

```dockerfile
FROM basis/flink-jvm:2.4.0
COPY --chmod=0644 connector.jar /opt/flink/lib/
COPY --chmod=0644 job.jar /opt/flink/usrlib/
```

The base pre-creates `usrlib` with mode 0755. Both copies leave the files
owned by root and readable by the Flink user. Dockerfile `RUN` instructions
inherit UID 9999. Fetch private artifacts in a separate stage using a build
secret, then copy only the JARs into the runtime image. The base omits curl
and wget.

## Use an included plugin

For example, the Flink 2.4.0 distribution includes the native S3 plugin.
Let Apache's entrypoint link it from `opt` when the container starts.

```dockerfile
FROM basis/flink-jvm:2.4.0
ENV ENABLE_BUILT_IN_PLUGINS=flink-s3-fs-native-2.4.0.jar
```

Use only trusted plugin names. The parent `plugins` directory has the sticky
bit and allows new entries, so the runtime can still load additional code.
Check the [release-specific filesystem guide](https://nightlies.apache.org/flink/flink-docs-release-2.4/docs/deployment/filesystems/s3/)
before migrating existing jobs.

## Run and troubleshoot

Java 17 is the default. Choose Java 21 with `-e JAVA_VERSION=21` on every
container in the cluster. The [launcher](../basis-java.sh) sets `JAVA_HOME`
and `PATH` and prints a version-specific warning for Java 21. It exits with
64 for unsupported selectors or 65 for ambiguous or missing distribution
JARs when resolving the warning.

```sh
docker run --rm -it basis/flink-jvm:2.4.0 bash
docker run --rm -e JAVA_VERSION=21 basis/flink-jvm:2.4.0 flink --version
docker exec -it jm basis-java bash
```

The last command targets a running container called `jm`. The wrapper is
needed because `docker exec` skips the entrypoint. Check `printenv JAVA_HOME
FLINK_HOME`, `ps` and `flink --version` to confirm the runtime. Keep
`env.java.home` unset. Apache's JVM options can emit warnings about the
absent `jdk.compiler` module with these headless JREs.
