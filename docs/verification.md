# Tests and Scan Reports

Each comparison pairs a Basis image with the Apache image that supplied its
engine. Open a release on the [scan site](https://transductive.github.io/basis/)
to see the inputs, package versions and findings for that build.

## What Runs before Publication

[GitHub Actions](https://github.com/Transductive/basis/actions/workflows/pages.yml)
checks for Wolfi package updates every 15 minutes. Changes trigger
the full release matrix, with a daily refresh for new advisories. Changes to
image inputs on `main` and manual runs rebuild. Documentation ships with
the next publication. The [scan site](https://transductive.github.io/basis/)
updates after all images pass their tests and scans and the tag digests are verified.
A successful scan can have findings. Review the package breakdown before use.

Mise runs `tool:build` automatically for tests, scans and exports. The smoke and cluster
suites verify that the local tags resolve to the same image. They drop all
Linux capabilities and disable privilege escalation. The cluster test publishes
no ports and removes its containers and network when it finishes.
Each suite writes logs and a results CSV under `dist/tests/smoke/` or
`dist/tests/cluster/`. The cluster test checks the JVM running both services.

## Compare Images

Start with the component named in a finding. A Wolfi package update can
replace the OpenJDK runtime in a Flink image. The same rebuild preserves
the JARs under `/opt/flink/lib`. If the affected code is in one of those
JARs, the finding can remain in both images until the Apache distribution
includes a fix.

`mise run scan` builds the local images and reads their upstream digests
from Bake. Mise provides Trivy for this task. The [scanner](../tools/basis/scan.go)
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

## Rebuild Policy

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

Both input images are pinned by digest. Wolfi's package repositories change
over time. To add a release, add its version and Apache Java 21 image digest to
`FLINK_RELEASES` or `SPARK_RELEASES` in Bake and check the new release's Java guidance. Bake derives
both tags. The build checks the installed distribution against the selected version.

---

Previous · [Deploying images](deployment.md)   |   [Contents](../README.md)   |   Next · [Task reference](tasks.md)
