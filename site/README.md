# Basis scan site

Run the following commands from the repository root. Mise provides Zola.

| Task | Result |
| --- | --- |
| `mise run site` | Render the checked-in [scan snapshot](static/scan.json) and [reports](static/reports) into `site/public/` without Docker. |
| `mise run site:serve` | Preview the site locally. |
| `mise run site:refresh` | Build selected images, run all tests and scanners, check image IDs, update the public data and render the site. |

## Navigation

The root lists image families in the snapshot. Each family has a Markdown
page named after its engine, for example [spark.md](content/spark.md).
The page title and description supply the name and runtime details.
The [family template](templates/family.html) shows only releases of that
engine. Its first release supplies the latest tag. JavaScript adds clipboard
buttons, ID search and forwarding for old links such as `/#flink-2.0.1`.

## Refresh the data

Clear the `FLINK_VERSION`, `SPARK_VERSION`, `FLINK_RELEASES` and `SPARK_RELEASES`
overrides first. The [runner](../tools/basis/site.go) rejects partial snapshots
and verifies the test logs and Trivy results against the local Docker IDs.

`mise run audit` exports temporary Docker archives and runs Dive and OSV-Scanner
locally. Allow several GB for archives, databases and raw reports. Dive results
are cached by image ID. OSV results expire after 24 hours. The report generator
checks layer hashes against Docker and extracts distinct advisory IDs. We keep
full reports, temporary archives and test logs outside the site under `dist/`.

Review and commit `static/scan.json`, `static/reports/` and `content/reports/`
together. The public data includes timestamps, source digests, image IDs,
runtime fingerprints, scanner data and local sizes.

## Record publication

Building an image does not publish it. After a successful registry push, the
publishing job can write [publications.json](publications.json). Key each
record by its versioned Basis tag. Use the built image's `Content` value from
`dist/build/<engine>-<version>.json`, the registry manifest digest from the
push result and the actual publication time in RFC 3339 format.

```json
{
  "basis/spark-jvm-python3:4.1.4": {
    "Content": "sha256:<runtime fingerprint>",
    "Digest": "sha256:<registry manifest digest>",
    "Published": "2026-12-30T12:00:00Z"
  }
}
```

On the same runner after full verification and audit, use
`mise run --skip-deps site:refresh` to incorporate the receipts and recheck
the local image IDs without another build. Stale or absent records show
“No publication recorded”. Invalid matching records fail the export.
Only deploy `site/public/` to the web root after this step. No local mise task pushes
images, schedules builds or deploys the site.

The palette, typography and navigation follow Transductive’s Origin.
Fonts and SIL Open Font License notices live under `static/fonts/`.

## GitHub Pages

[Release Basis](../.github/workflows/pages.yml) checks every 15 minutes,
at minutes 7, 22, 37 and 52 of each hour.
The planning job calls `mise run refresh` to simulate Wolfi upgrades and
package installation in the pinned base. The deployed `build-inputs.json`
records the commit, package fingerprint, check time, decision, reason and
latest image build time. A matching scheduled check skips all builds,
uploads and deployment. Missing data or a failed probe triggers a full run.
The refresh day starts at 04:00 UTC so the first check after that refreshes
the scans. Changes to image inputs and manual runs on `main` rebuild.
Website-only changes are checked with Zola and ship with the next publication.

Each matrix job uses one release selected by Bake. It checks both JREs, scans both images and
stages a GHCR candidate after verifying the image IDs. Only compact public
data and registry digests are retained as compressed one-day artifacts.
Each pair carries its own scanner database timestamps.

The publication job assembles all expected reports, builds a preview and
checks the current main commit before promoting the staged digests. It
verifies the version and Wolfi tags, adds the resulting registry receipts
and renders the final site. If promotion is interrupted, some tags may have
moved. The prior site stays live until a complete run passes. Rerun failed
jobs before artifacts expire or dispatch a fresh run. Only the final deploy
job has Pages write access. The generated reports stay out of Git.

The intended custom domain is `https://basis.transductive.io`. The build
uses the current URL from GitHub Pages to support the project path as well.

1. In **Settings → Pages**, select **GitHub Actions** as the source.
   Check the deployment URL from the release run.
2. [Verify the domain](https://docs.github.com/en/pages/configuring-a-custom-domain-for-your-github-pages-site/verifying-your-custom-domain-for-github-pages)
   in the owning GitHub organization with GitHub's TXT challenge if needed.
   Save `basis.transductive.io` under the repository's **Pages → Custom domain**
   before pointing DNS at GitHub.
3. For a repository owned by **Transductive**, add a DNS-only CNAME in the
   Cloudflare `transductive.io` zone with name `basis` and target
   `transductive.github.io`. Use the actual owner's Pages hostname if ownership
   changes. Omit the repository path. Leave the other records untouched.
4. Once GitHub validates DNS and issues a certificate, enable **Enforce HTTPS**.
   Run the workflow again to regenerate canonical URLs, assets and the sitemap.
   Check the homepage, one release report, `/scan.json` and `/sitemap.xml`.

Custom [GitHub Pages domains](https://docs.github.com/en/pages/configuring-a-custom-domain-for-your-github-pages-site/managing-a-custom-domain-for-your-github-pages-site)
are configured in repository settings. The Actions publishing method ignores
a checked-in CNAME file. This workflow makes no DNS changes.
