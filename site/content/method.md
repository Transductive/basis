+++
title = "Method"
template = "page.html"
+++

Start with the official upstream image for a release. Copy its distribution, startup scripts and licenses into Wolfi. Tighten file permissions, then test the build and compare both images with the same scanner. Repeat these checks regularly as packages and advisories change.

## What changes

We pin upstream and Wolfi images by digest. Wolfi supplies Bash and native packages. For Flink and Spark we preserve Apache’s JARs and install Java 17 and 21. Spark also includes Python 3. Each engine runs as UID and GID 9999. Root owns the launchers and libraries. The build removes setuid and setgid bits from regular files under `/usr`.

Changing the operating system can change the reported OS findings. Vulnerabilities in libraries shipped by upstream can remain in both images.

## When to rebuild

GitHub Actions checks Wolfi package versions every 15 minutes. A change triggers the full build, test and scan matrix. We also rebuild daily for fresh advisory data and when image inputs change on `main`. Documentation changes ship with the next publication.

Run `docker compose run --rm ops refresh` to compare your checkout and Wolfi package plans with the last deployment. This prints the decision and its reason without starting a build.

For local builds, `docker compose run --rm ops build` hashes the resolved build target, Dockerfile, package manifest, ignore rules and launcher. It checks both tags and compares the platform, ordered filesystem layer hashes and runtime configuration with the last successful build. A new provenance timestamp alone leaves that fingerprint unchanged.

An unchanged local build is reused for up to 24 hours. The next run refreshes Wolfi packages without cached layers. Use `docker compose run --rm ops rebuild` to force a refresh earlier. Upstream digest changes require updating the build definition.

## What we test

The Flink and Spark images run smoke and cluster tests on Java 17 and 21 with Linux capabilities dropped and privilege escalation disabled. Smoke tests cover permissions, command-line tools and local jobs. On a private network, Flink runs WordCount with a JobManager and TaskManager. Spark runs a Python job with a standalone master and worker.

## How we count

Trivy refreshes its vulnerability and Java databases once per run. Every pair uses the same database versions. We require both OS and Java inventories.

- Each CVE counts once per image at its highest reported severity, including unfixed findings.
- A CVE has a published fix when at least one affected package has a fix. OS and Java counts may overlap.
- The OS package table counts distinct CVEs per package. Multiple packages can match the same CVE. Matches describe the installed inventory. Assess runtime exposure separately.
- Zero means no matching CVEs were detected in identified packages. Shaded or bundled dependencies can be missed.

Each release report compares the IDs found only upstream, in both images and only in Basis. [OSV-Scanner](https://google.github.io/osv-scanner/usage/offline-mode/) uses downloaded databases locally. We count distinct advisory IDs separately because multiple advisories can refer to one CVE. OSV results are reused for up to 24 hours per image ID. Differences in inventories and advisory coverage can also change the counts.

## Size and publication

Docker size is local image size in decimal MB. Shared layers affect disk usage and registry transfers depend on compression. [Dive](https://github.com/wagoodman/dive) lists the layers and estimates wasted space. We verify their ordered hashes against Docker.

Run `docker compose run --rm ops site:refresh` without filters to build, test and scan all images before generating this site. The [snapshot](../scan.json) ties the results to the tested image IDs. Last built comes from the image creation time. A publication time appears only when a registry publication record matches the runtime fingerprint. Each scan has its own timestamp.
