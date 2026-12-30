# Basis

**Apache Flink on Wolfi, with Java 17, Java 21 and Scala 2.12.** A Transductive project.

The [Dockerfile](containers/apache-flink/wolfi.Dockerfile) copies the installed
distribution and entrypoint from the matching `apache/flink:<version>-java21`.
Wolfi supplies Bash, both OpenJDK runtimes and the native libraries. The image includes
Apache's CLI, Scala JARs, optional connectors, examples and licenses.

## Get started

Install [mise](https://mise.jdx.dev/) and Docker with Buildx and a Linux builder.
By default, [Bake](docker-bake.hcl) selects all 13 releases from 2.0.0 through
2.4.0. Each release gets two local tags for the same image, for example
`basis/flink-jvm:2.1.3-wolfi` and `basis/flink-jvm:s213-wolfi`.

To try one release from the repository root in Bash, run

```sh
mise install
FLINK_VERSION=2.1.3 mise run test
```

In PowerShell, run

```powershell
mise install
$env:FLINK_VERSION = '2.1.3'
mise run test
Remove-Item Env:FLINK_VERSION
```

Mise installs Go and runs the [Basis runner](tools/basis) from `dist/`.
The runner uses only the Go standard library and invokes Docker and Trivy
directly. The test task checks the Bash scripts and Dockerfile, builds once
and runs both suites on each JRE. The same version filter applies to builds,
scans and exports. Use `mise run plan` to see the selection.
The full matrix has been tested on Linux amd64.

## Choose a Java runtime

Java 17 is the default. Set `JAVA_VERSION=21` at container startup to opt
into Java 21. The [Bash launcher](containers/apache-flink/basis-java.sh)
sets `JAVA_HOME` and `PATH` before handing control to Apache's entrypoint.
It rejects values other than `17` or `21` and prints a warning to stderr
for Java 21. It reads the installed version from `lib/flink-dist-*.jar`
and links to the matching minor release's Java guidance, for example
[Flink 2.0](https://nightlies.apache.org/flink/flink-docs-release-2.0/docs/deployment/java_compatibility/#java-21)
or [Flink 2.4](https://nightlies.apache.org/flink/flink-docs-release-2.4/docs/deployment/java_compatibility/#java-21).

```sh
docker run --rm basis/flink-jvm:2.4.0-wolfi java -version
docker run --rm -e JAVA_VERSION=21 basis/flink-jvm:2.4.0-wolfi java -version
```

Set the same value for JobManagers and TaskManagers. Recreate the containers
to change the runtime. For commands in a running container, use
`docker exec <container> basis-java flink --version` because Docker exec skips
the entrypoint. Leave Flink's `env.java.home` unset to use the selected JRE.

## Inspect a running container

For a container named `jm`, run `docker exec -it jm basis-java bash` to open
a shell with the selected JRE. Use `printenv JAVA_HOME FLINK_HOME`, `ps` or `flink --version`
to inspect the runtime. Bash and the Flink CLI run as the unprivileged Flink user.

The image omits curl and wget. To inspect a trusted job JAR, download it on
the host, verify its checksum against the publisher's digest, then run

```sh
docker cp job.jar jm:/home/flink/job.jar
docker exec jm basis-java flink info /home/flink/job.jar
```

Make sure the JAR is readable by UID 9999. For repeatable deployments, mount
job JARs read-only or copy them into a derived image. Keep shared connectors
consistent across the JobManager and TaskManagers. The installed `lib` and
`opt` directories are read-only to the Flink user.

## Tasks

[mise.toml](mise.toml) defines the developer commands. [Bake](docker-bake.hcl)
selects the Dockerfile and tags. Run `mise run` to list the tasks.

| Command | Purpose |
| --- | --- |
| `mise run plan` | Print the selected releases, upstream digests and tags. |
| `mise run tool:test` | Run the Go unit tests without Docker. |
| `mise run tool:build` | Run the unit tests and build `dist/basis` (`basis.exe` on Windows). |
| `mise run shellcheck` | Lint the Bash launcher and smoke tests. |
| `mise run check` | Run ShellCheck and validate the Dockerfile and Bake configuration. |
| `mise run build` | Check, build and load the images locally. |
| `mise run rebuild` | Refresh Wolfi packages with a clean build. |
| `mise run test` | Run both test suites against a fresh local build. |
| `mise run test:smoke` | Verify permissions, CLI versions, SQL and WordCount offline. |
| `mise run test:cluster` | Submit WordCount to a JobManager and TaskManager on a private network. |
| `mise run scan` | Compare Docker image sizes and CVEs against each pinned Apache image. |
| `mise run verify` | Build once, test both JREs and scan the same images. Write `dist/verification.md`. |
| `mise run export` | Write `dist/flink-jvm-<version>-wolfi.tar` for each selected release in OCI format. |

Mise runs `tool:build` automatically for tests, scans and exports. Both
suites verify that the local tags resolve to the same image. They drop all
Linux capabilities and disable privilege escalation. The cluster test publishes
no ports and removes its containers and network when it finishes.
Each suite writes logs and a results CSV under `dist/tests/smoke/` or
`dist/tests/cluster/`. The cluster test checks the JVM running both services.

## Compare images

`mise run scan` builds the local images and reads their upstream digests
from Bake. Mise provides Trivy for this task. The [scanner](tools/basis/scan.go)
refreshes the vulnerability and Java databases once, then scans every pair
locally using the same data. The first run downloads both databases.

The terminal table is saved to `dist/scan/comparison.md` and
`dist/scan/comparison.csv`. Each `dist/scan/<version>/` contains a severity
breakdown and full Trivy reports in `upstream.json` and `wolfi.json`. Size is Docker's
local image size in decimal MB. Each CVE counts once at its highest reported
severity, including CVEs without fixes. A CVE counts as fixable if at least
one affected package has a published fix. OS and Java counts can overlap.

Trivy relies on vendor advisories and the packages it can identify. Bundled
or shaded Java dependencies may be missing from the inventory. A zero count
means no matches in this scan.

## Runtime permissions

- Flink runs as UID and GID 9999. Root owns the entrypoint, launchers and JARs.
  The build removes setuid and setgid bits from regular files under `/usr`.
- Flink can write configuration, logs and private CLI history. The sticky bit
  on `plugins` protects existing root-owned directories while allowing new links.
  Treat plugin inputs as trusted.
- Apache's JVM options reference `jdk.compiler`. The headless JRE reports
  warnings for these exports. Use a separate JDK to compile Java applications.

Both input images are pinned by digest. Wolfi's package repositories change
over time. To add a release, add its version and Apache Java 21 image digest to
`FLINK_RELEASES` in Bake and check the new release's Java guidance. Bake derives
both tags. The build checks the installed distribution against the selected version.
