# Basis

**Basis** is Transductive’s collection of hardened container images on Wolfi.
Each build copies the installed distribution and startup scripts from a
digest-pinned upstream image. We keep the upstream JARs and licenses, run
as an unprivileged user, then compare both images with the same scanner.

| Image | Runtime | Example |
| --- | --- | --- |
| [Apache Spark](containers/apache-spark/README.md) | Java 17 and 21, Scala 2.13, Python 3 | [Spark with Iceberg](examples/spark-iceberg/README.md) |
| [Apache Flink](containers/apache-flink/README.md) | Java 17 and 21, Scala 2.12 | [Flink with Iceberg](examples/iceberg/README.md) |

[Scan site](site/README.md) · [Contributing](CONTRIBUTING.md)

## Releases

[GitHub Actions](https://github.com/Transductive/basis/actions/workflows/pages.yml)
checks for Wolfi package updates every 15 minutes. Changes trigger
the full release matrix, with a daily refresh for new advisories. Changes to
image inputs on `main` and manual runs rebuild. Documentation ships with
the next publication. The [scan site](https://transductive.github.io/basis/)
updates after all images pass their tests and scans and the tag digests are verified.
A successful scan can have findings. Review the package breakdown before use.

| GHCR repository | Tags |
| --- | --- |
| `ghcr.io/transductive/basis/flink-jvm` | Version and version with `-wolfi` |
| `ghcr.io/transductive/basis/spark-jvm-python3` | Version and version with `-wolfi` |
| `ghcr.io/transductive/basis/dev` | `latest` |
| `ghcr.io/transductive/basis/ops` | `latest` |

Use release tags or immutable digests for downstream builds. Tags beginning
with `candidate-` are temporary staging references. The examples below use
the shorter local tags created by Bake.

## Image tags

Wolfi is the default. The plain version and its explicit Wolfi alias resolve
to the same local image. Upstream distributions are pinned per release.
Wolfi packages can change on rebuild.

| Repository | Included releases |
| --- | --- |
| `basis/spark-jvm-python3` | 4.1.4 |
| `basis/flink-jvm` | 2.4.0, 2.3.1, 2.3.0, 2.2.2, 2.2.1, 2.2.0, 2.1.3, 2.1.2, 2.1.1, 2.1.0, 2.0.2, 2.0.1, 2.0.0 |

```dockerfile
FROM basis/spark-jvm-python3:4.1.4
```

```dockerfile
FROM basis/flink-jvm:2.4.0
```

## Get started with Docker Compose

From a trusted checkout, build the [developer images](containers/devx/README.md)
with Docker Compose and a Linux engine. On native Linux, follow the guide's
user and socket group setup first. The images provide mise and the project tools.

```sh
docker compose build dev ops
docker compose run --rm dev tool:test
docker compose run --rm -e SPARK_VERSION=4.1.4 ops verify
```

Use `dev` for Go, ShellCheck and site tasks. Only `ops` mounts the host Docker
socket. It can control the engine, so review the checkout before running it.
For the tasks below, replace `mise run` with `docker compose run --rm dev` or
`docker compose run --rm ops`. Pass version selectors with `-e` before the service.

## Run mise on the host

Install [mise](https://mise.jdx.dev/) and Docker with Buildx and a Linux builder.
Build the images locally before using them. By default, [Bake](docker-bake.hcl)
selects the entire matrix. Start with one release to limit downloads and disk use.

To try one release from the repository root in Bash, run

```sh
mise install
SPARK_VERSION=4.1.4 mise run test
docker run --rm basis/spark-jvm-python3:4.1.4 spark-submit --version
```

In PowerShell, run

```powershell
mise install
$env:SPARK_VERSION = '4.1.4'
mise run test
docker run --rm basis/spark-jvm-python3:4.1.4 spark-submit --version
Remove-Item Env:SPARK_VERSION
```

For Flink, use `FLINK_VERSION=2.4.0` instead. Set one filter at a time.

Mise installs Go and runs the [Basis runner](tools/basis) from `dist/`.
The runner uses only the Go standard library and invokes Docker and the scanners
directly. The test task checks the Bash scripts and Dockerfile, builds once
and runs both suites on each JRE. The same version filter applies to builds,
scans and exports. Use `mise run plan` to see the selection.
The full matrix has been tested with Linux amd64 containers. Ensure the
builder can run amd64 images when working on a different architecture.

## Choose a Java runtime

Java 17 is the default. Set `JAVA_VERSION=21` at container startup to opt
into Java 21. The [Bash launcher](containers/basis-java.sh)
sets `JAVA_HOME` and `PATH` before handing control to Apache's entrypoint.
It rejects values other than `17` or `21` and prints a warning to stderr
for Java 21 on Flink. It reads the installed version from `lib/flink-dist-*.jar`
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

## Build an application image

Place the Dockerfile next to the application JAR and build with
`docker build -t local/my-job .`. Use the same image on the JobManager
and TaskManagers. [The Flink guide](containers/apache-flink/README.md)
covers shared libraries and isolated plugins.

```dockerfile
FROM basis/flink-jvm:2.4.0
COPY --chmod=0644 job.jar /opt/flink/usrlib/job.jar
```

## Tasks

[mise.toml](mise.toml) defines the developer commands. [Bake](docker-bake.hcl)
selects the Dockerfile and tags. Run `mise run` to list the tasks.

| Command | Purpose |
| --- | --- |
| `mise run plan` | Print the selected releases, upstream digests and tags. |
| `mise run fingerprint` | Print the commit, Wolfi package fingerprint and check time as JSON. |
| `mise run refresh` | Compare the checkout with the last deployment. Print the decision and save it in `dist/refresh.json` without building or publishing. |
| `mise run tool:test` | Run Go vet and unit tests without Docker. |
| `mise run tool:build` | Run the unit tests and build `dist/basis` (`basis.exe` on Windows). |
| `mise run shellcheck` | Lint the Bash launcher and smoke tests. |
| `mise run check` | Run ShellCheck and validate the Dockerfile and Bake configuration. |
| `mise run build` | Check inputs, skip unchanged images and load new builds. |
| `mise run rebuild` | Refresh Wolfi packages with a clean build. |
| `mise run test` | Run both test suites against the selected images. |
| `mise run test:smoke` | Verify permissions, CLI versions, SQL and local jobs offline. |
| `mise run test:cluster` | Run WordCount or PySpark Pi on a private cluster. |
| `mise run scan` | Compare Docker image sizes and CVEs against each pinned Apache image. |
| `mise run audit` | Compare layers with Dive and advisories with OSV-Scanner. |
| `mise run verify` | Build once, test both JREs and scan the same images. Write `dist/verification.md`. |
| `mise run export` | Write `dist/<repository>-<version>-wolfi.tar` for each selected release in OCI format. |
| `mise run site` | Build the Zola site from the committed scan snapshot. |
| `mise run site:serve` | Preview the site locally. |
| `mise run site:refresh` | Verify all images, update the public scan snapshot and build the site. |

Mise runs `tool:build` automatically for tests, scans and exports. Both
suites verify that the local tags resolve to the same image. They drop all
Linux capabilities and disable privilege escalation. The cluster test publishes
no ports and removes its containers and network when it finishes.
Each suite writes logs and a results CSV under `dist/tests/smoke/` or
`dist/tests/cluster/`. The cluster test checks the JVM running both services.

## Rebuild policy

The scheduled check covers all images, regardless of local release filters.
Each Dockerfile mounts its adjacent `wolfi.packages` during the build.
List one APK package name per line. The ops stage adds the packages in
`containers/devx/wolfi.ops.packages`. The Go tool simulates upgrades and
installation in each pinned Wolfi base and hashes the plans with SHA-256.
Run `mise run refresh` or `docker compose run --rm ops refresh` to see
whether CI would rebuild. The [publication record](https://transductive.github.io/basis/build-inputs.json)
updates only after successful deployment. Set `BASIS_SITE_URL` to compare
against another site. A missing record or failed probe requests a full build.

`mise run build` hashes each resolved Bake target, the selected Dockerfile,
package manifest, shared launcher and ignore rules. It checks both tags and a SHA-256
fingerprint of the platform, runtime configuration and ordered layer IDs.
A match skips Bake for that target. The first run after 24 hours refreshes
Wolfi packages without layer cache. Use `mise run rebuild` to force it.
Run these tasks from your own scheduler. Keep `dist/build/` and the local
Docker image store between runs to benefit from change detection.

## Compare images

`mise run scan` builds the local images and reads their upstream digests
from Bake. Mise provides Trivy for this task. The [scanner](tools/basis/scan.go)
refreshes the vulnerability and Java databases once, then scans every pair
locally using the same data. The first run downloads both databases.

The terminal table is saved to `dist/scan/comparison.md` and
`dist/scan/comparison.csv`. Each `dist/scan/<engine>-<version>/` contains a severity
breakdown and full Trivy reports in `upstream.json` and `wolfi.json`. Size is Docker's
local image size in decimal MB. Each CVE counts once at its highest reported
severity, including CVEs without fixes. A CVE counts as fixable if at least
one affected package has a published fix. OS and Java counts can overlap.

Trivy relies on vendor advisories and the packages it can identify. Bundled
or shaded Java dependencies may be missing from the inventory. A zero count
means no matches in this scan.

## Runtime permissions

- Both engines run as UID and GID 9999. Root owns the entrypoint, launchers and JARs.
  The build removes setuid and setgid bits from regular files under `/usr`.
- Flink can write configuration, logs and private CLI history. The sticky bit
  on `plugins` protects existing root-owned directories while allowing new links.
  Treat plugin inputs as trusted.
- Flink's JVM options reference `jdk.compiler`. The headless JRE reports
  warnings for these exports. Use a separate JDK to compile Java applications.

Both input images are pinned by digest. Wolfi's package repositories change
over time. To add a release, add its version and Apache Java 21 image digest to
`FLINK_RELEASES` or `SPARK_RELEASES` in Bake and check the new release's Java guidance. Bake derives
both tags. The build checks the installed distribution against the selected version.

## License

Basis code is available under [Apache-2.0](LICENSE). Spark, Flink, Wolfi packages
and other bundled components retain their respective licenses. The site
ships [DM Sans](site/static/fonts/dm-sans-OFL.txt) and
[IBM Plex Mono](site/static/fonts/plex-mono-OFL.txt) under the SIL Open Font License.
