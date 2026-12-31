# Contributing to Basis

Use the [developer containers](containers/devx/README.md) to run the tasks
with Docker Compose. For a host [mise](https://mise.jdx.dev/) setup, run `mise install`
from the repository root after reviewing the configuration. Docker tests
require a Linux builder with Buildx Bake. The Go runner uses the standard
library. Zola, ShellCheck, Trivy, Dive and OSV-Scanner are pinned on their respective tasks.

## Pull requests

Open a pull request into `main` from a topic branch. Direct pushes to `main`
are blocked. Describe the affected images and the checks you ran.

The required `Basis checks`, `Exercise flink` and `Exercise spark` jobs run with
read-only permissions. They check the repository and verify one release per
engine on Linux. Resolve review conversations, pass CI and obtain approval
from [@MarquisC](https://github.com/MarquisC) before squash merging. Only
@MarquisC can override review or CI requirements through a pull request.
Documentation-only PRs keep these checks but skip Go and image builds.
Website edits run Zola against the checked-in snapshot. Changes to scan data
or publication inputs still require full checks. Docs and CI routing changes
ship with the next image publication without triggering a release themselves.

## Choose a check

- `mise run tool:test` runs vet and Go tests without Docker.
- `mise run check` runs ShellCheck and validates each selected Dockerfile.
- `mise run test` loads the images once, then runs both suites on both JREs.
- `mise run verify` adds matching upstream scans and checks image IDs.
- `mise run site` builds the [scan site](site/README.md) from the saved data.

Use `FLINK_VERSION=2.4.0 mise run verify` or `SPARK_VERSION=4.1.4 mise run verify` for a faster iteration in Bash.
In PowerShell, set `$env:FLINK_VERSION = '2.4.0'` before the command. Remove
the filter before verifying the complete matrix. Review `dist/verification.md`
and individual logs under `dist/tests/`. Reports describe the selected run.

## Add an engine release

1. Confirm the upstream Flink Java 21 or Spark Scala 2.13 Java 21 Python 3 tag, digest and platforms.
   Add one version-to-digest entry in [Bake](docker-bake.hcl). Keep the version
   and OS-specific tags on the same image within the existing release lines.
2. Check Apache’s Java compatibility guidance and confirm Scala, CLI and plugin
   availability. Update the [release table](README.md#image-tags).
3. Inspect `mise run plan`, then verify the new release. Check the source and
   local IDs, both JREs, package inventories, severity changes and image sizes.
4. Run `mise run site:refresh` without filters to verify the full matrix and
   refresh the public snapshot. Review the snapshot diff before committing.
   Export OCI archives with `mise run export` when needed.

Keep generated binaries, raw scans, archives and test logs under `dist/`.
Do not commit registry credentials or private build inputs.
[Report suspected vulnerabilities privately](SECURITY.md).
