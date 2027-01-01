# Contributing to Basis

Choose either Docker Compose or a host installation of mise. Both use the
same Go runner. The project pins Zola, ShellCheck, Trivy, Dive and OSV-Scanner
on their respective tasks. See the [task reference](docs/tasks.md) for the full list.

## Get Started with Docker Compose

From a trusted checkout, build the [developer images](containers/devx/README.md)
with Docker Compose and a Linux engine. On native Linux, follow the guide's
user and socket group setup first. The images provide mise and the project tools.

```sh
docker compose build dev ops
docker compose run --rm dev tool:test
docker compose run --rm -e SPARK_VERSION=4.1.4 ops verify
```

Use `dev` for Go, ShellCheck and site tasks. Only `ops` mounts the host Docker
socket. It can control the engine, so review the checkout before running it.
For the tasks in the reference, replace `mise run` with `docker compose run --rm dev` or
`docker compose run --rm ops`. Pass version selectors with `-e` before the service.

## Run mise on the Host

Install [mise](https://mise.jdx.dev/) and Docker with Buildx and a Linux builder.
Build the images locally before using them. By default, [Bake](docker-bake.hcl)
selects the entire matrix. Start with one release to limit downloads and disk use.

To try one release from the repository root in Bash, run

```sh
mise install
SPARK_VERSION=4.1.4 mise run test
docker run --rm basis/spark-jvm-python3:4.1.4 spark-submit --version
```

In PowerShell, run

```powershell
mise install
$env:SPARK_VERSION = '4.1.4'
mise run test
docker run --rm basis/spark-jvm-python3:4.1.4 spark-submit --version
Remove-Item Env:SPARK_VERSION
```

For Flink, use `FLINK_VERSION=2.4.0` instead. Set one filter at a time.

Mise installs Go and runs the [Basis runner](tools/basis) from `dist/`.
The runner uses only the Go standard library and invokes Docker and the scanners
directly. The test task checks the Bash scripts and Dockerfile, builds once
and runs both suites on each JRE. The same version filter applies to builds,
scans and exports. Use `mise run plan` to see the selection.
The full matrix has been tested with Linux amd64 containers. Ensure the
builder can run amd64 images when working on a different architecture.

## Debugging in VS Code

Follow a scan report from a JSON file to the counts used on the website.
The test writes a temporary report, so it needs neither Docker nor Trivy.

1. Install the Go version in [mise.toml](mise.toml) on the host. Open the
   repository root in VS Code with the [Go extension](https://code.visualstudio.com/docs/languages/go).
   Check `go version` in the integrated terminal. If the editor cannot find
   Go, start it with `mise exec -- code .` from the repository root.
2. In [site.go](tools/basis/site.go), break on `data, err := os.ReadFile(path)`
   inside `publicImage`.
3. Open [main_test.go](tools/basis/main_test.go) and choose **Debug Test**
   above `TestPublicImage`. Allow the Go extension to install
   [Delve](https://github.com/golang/vscode-go/wiki/debugging) if prompted.
4. On the first hit, `id` is `"local"` and `mb` is `"100.0"`. Step over
   the read, then step into `summarize` to see how duplicate findings count.

To run the same test from the repository root, use
`go test ./tools/basis -run '^TestPublicImage$' -count=1`.

## Choose a Check

- `mise run tool:test` runs vet and Go tests without Docker.
- `mise run check` runs ShellCheck and validates each selected Dockerfile.
- `mise run test` loads the images once, then runs both suites on both JREs.
- `mise run verify` adds matching upstream scans and checks image IDs.
- `mise run site` builds the [scan site](site/README.md) from the saved data.

Use `FLINK_VERSION=2.4.0 mise run verify` or `SPARK_VERSION=4.1.4 mise run verify` for a faster iteration in Bash.
In PowerShell, set `$env:FLINK_VERSION = '2.4.0'` before the command. Remove
the filter before verifying the complete matrix. Review `dist/verification.md`
and individual logs under `dist/tests/`. Reports describe the selected run.

## Add an Engine Release

1. Confirm the upstream Flink Java 21 or Spark Scala 2.13 Java 21 Python 3 tag, digest and platforms.
   Add one version-to-digest entry in [Bake](docker-bake.hcl). Keep the version
   and OS-specific tags on the same image within the existing release lines.
2. Check Apache’s Java compatibility guidance and confirm Scala, CLI and plugin
   availability. Update the [release table](docs/deployment.md#image-tags).
3. Inspect `mise run plan`, then verify the new release. Check the source and
   local IDs, both JREs, package inventories, severity changes and image sizes.
4. Run `mise run site:refresh` without filters to verify the full matrix and
   refresh the public snapshot. Review the snapshot diff before committing.
   Export OCI archives with `mise run export` when needed.

Keep generated binaries, raw scans, archives and test logs under `dist/`.
Do not commit registry credentials or private build inputs.
[Report suspected vulnerabilities privately](SECURITY.md).

## Pull Requests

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
