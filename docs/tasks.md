# Task reference

Start with [the contributor setup](../CONTRIBUTING.md). The commands below
run from the repository root. Select one release with `FLINK_VERSION` or
`SPARK_VERSION` before building the entire matrix.

[mise.toml](../mise.toml) defines the developer commands. [Bake](../docker-bake.hcl)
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

---

Previous · [Tests and scan reports](verification.md)   |   [Contents](../README.md)
