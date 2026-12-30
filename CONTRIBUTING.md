# Contributing to Basis

Use [mise](https://mise.jdx.dev/) for repository tasks. Run `mise install`
from the repository root after reviewing the configuration. Docker tests
require a Linux builder with Buildx Bake. The Go runner uses the standard
library. Zola, ShellCheck and Trivy are pinned on their respective tasks.

## Choose a check

- `mise run tool:test` runs vet and Go tests without Docker.
- `mise run check` runs ShellCheck and validates each selected Dockerfile.
- `mise run test` loads the images once, then runs both suites on both JREs.
- `mise run verify` adds matching upstream scans and checks image IDs.
- `mise run site` builds the [scan site](site/README.md) from the saved data.

Use `FLINK_VERSION=2.4.0 mise run verify` for a faster iteration in Bash.
In PowerShell, set `$env:FLINK_VERSION = '2.4.0'` before the command. Remove
the filter before verifying the complete matrix. Review `dist/verification.md`
and individual logs under `dist/tests/`. Reports describe the selected run.

## Add a Flink release

1. Confirm the upstream `apache/flink:<version>-java21` tag, digest and platforms.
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
Do not commit registry credentials or private build inputs. For a suspected
security issue, share reproduction details privately with the maintainers.
