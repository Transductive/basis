# Basis

**Apache Flink on Wolfi, with Java 21 and Scala 2.12.** A Transductive project.

The [Dockerfile](containers/apache-flink/wolfi.Dockerfile) copies the installed
Flink 2.4.0 distribution and entrypoint from `apache/flink:2.4.0-java21`.
Wolfi supplies Bash, OpenJDK and the native libraries. The image includes
Apache's CLI, Scala JARs, optional connectors, examples and licenses.

## Get started

Install [mise](https://mise.jdx.dev/) and Docker with Buildx and a Linux builder.
From the repository root, run

```sh
mise install
mise run test
```

Mise installs the pinned PowerShell version for the test runner. The test task
checks the Dockerfile, builds once and runs both suites. The build loads two
local tags for the same image, `basis/flink-jvm:2.4.0-java21-wolfi` and
`basis/flink-jvm:s240-j21-wolfi`.

## Tasks

[mise.toml](mise.toml) defines the developer commands. [Bake](docker-bake.hcl)
selects the Dockerfile and tags. Run `mise run` to list the tasks.

| Command | Purpose |
| --- | --- |
| `mise run plan` | Print the resolved build target and tags. |
| `mise run check` | Validate the Dockerfile and Bake configuration. |
| `mise run build` | Check, build and load the image locally. |
| `mise run rebuild` | Refresh Wolfi packages with a clean build. |
| `mise run test` | Run both test suites against a fresh local build. |
| `mise run test:smoke` | Verify permissions, CLI versions, SQL and WordCount offline. |
| `mise run test:cluster` | Submit WordCount to a JobManager and TaskManager on a private network. |
| `mise run scan` | Compare Docker image sizes and CVEs against the pinned Apache image. |
| `mise run export` | Write `dist/flink-jvm.tar` for import into a compatible OCI runtime. |

Both tests verify that the local tags resolve to the same image. They drop all
Linux capabilities and disable privilege escalation. The cluster test publishes
no ports and removes its containers and network when it finishes.

## Compare images

`mise run scan` builds the local image and reads the upstream digest from the
Dockerfile. Mise provides Trivy for this task. The [scan script](tools/scan.ps1)
refreshes the vulnerability and Java databases once, then scans both images
locally using the same data. The first run downloads both databases.

The terminal table is saved to `dist/scan/comparison.md`. The full Trivy reports
are in `dist/scan/upstream.json` and `dist/scan/wolfi.json`. Size is Docker's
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
over time. Update the Apache reference and both Bake tags together when
upgrading Flink.
