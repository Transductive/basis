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
Only deploy `site/public/` to the web root after this step. No task pushes
images, schedules builds or deploys the site.

The palette, typography and navigation follow Transductive’s Origin.
Fonts and SIL Open Font License notices live under `static/fonts/`.
