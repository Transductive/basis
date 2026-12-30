# Basis scan site

Run the following commands from the repository root. Mise supplies Zola.

| Task | Result |
| --- | --- |
| `mise run site` | Render the checked-in [scan snapshot](static/scan.json) into `site/public/`. No Docker required. |
| `mise run site:serve` | Preview the site at the local address printed by Zola. |
| `mise run site:refresh` | Run full verification, replace the public JSON and build the site. |

The snapshot includes the upstream reference, local image IDs, platform,
scan timestamps, database dates, severity counts and local sizes. The
[Go runner](../tools/basis/site.go) checks test and scan IDs against local
images before exporting a summary. It rejects filtered releases. Leave
`FLINK_VERSION` and `FLINK_RELEASES` unset for a refresh.

Review and commit `site/static/scan.json` to record a new result. Only the
contents of `site/public/` are intended for a static host at the domain root.
Raw Trivy JSON and test logs remain local. No task deploys the site.

The palette, typography and navigation follow Transductive’s Origin.
The fonts and their SIL Open Font License notices are under `static/fonts/`.
Data and navigation work without JavaScript. JavaScript adds clipboard
copying and automatically expands a release linked by its fragment.
