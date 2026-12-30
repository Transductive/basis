+++
title = "Method"
template = "page.html"
+++

Each row compares a Basis image with the exact Apache Flink Java 21 image used to build it. Basis copies the Flink installation and entrypoint into Wolfi and includes both Java 17 and 21.

## How we count

The scanner refreshes Trivy’s vulnerability and Java databases once per run. Every image in that run uses the same database versions. A scan fails if either the OS or Java inventory is missing.

- Each CVE counts once per image, at its highest reported severity. Unfixed findings are included.
- A fix is counted if at least one affected package has a published fix.
- OS and Java counts may overlap. Other advisory identifiers are excluded from the CVE count.
- Zero means Trivy found no matching CVEs in the packages it identified. Shaded or bundled dependencies can be missed.

Package inventories and vendor advisories differ between distributions. The results describe the scanned images on the recorded date and may change as databases and packages change.

## What we test

On Java 17 and 21, the smoke suite exercises permissions, the CLI, Scala, SQL and a local WordCount job. The cluster suite starts a JobManager and a TaskManager on a private network, checks both JVMs and runs WordCount. Every test drops Linux capabilities and disables privilege escalation.

## Size and evidence

Size is Docker’s local image size in decimal MB. Shared layers affect actual disk usage. Registry transfers depend on compression and cached layers.

The [scan snapshot](/scan.json) includes image IDs, source digests, timestamps and database versions. To reproduce the comparison from the repository, run `mise run verify` with no release filter. Inspect `dist/verification.md` and `dist/scan/` for the test logs and full Trivy results.
