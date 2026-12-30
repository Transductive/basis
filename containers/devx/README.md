# Run Basis tasks in containers

From a trusted Basis checkout, use Docker with the Compose plugin, Buildx
and a Linux engine. [Compose](../../compose.yaml) builds two targets from
the same [Wolfi Dockerfile](wolfi.Dockerfile).

| Service | Image | Tasks |
| --- | --- | --- |
| `dev` | `basis/dev:local` | List tasks, test Go, run ShellCheck, build and serve the site. |
| `ops` | `basis/ops:local` | Everything in dev, plus Docker CLI, Buildx and access to the host Docker socket. |

Both images run as the unprivileged `basis` user. Compose mounts the checkout
at `/workspace`, drops capabilities and disables privilege escalation. Each
service has a separate cache volume. The images trust mise configuration in
the checkout. Only use `ops` with code you trust to control the host Docker
engine. [Docker socket access](https://docs.docker.com/engine/security/) is
powerful even with capabilities dropped. The host daemon creates all engine
images, test containers and networks.

## Linux setup

Docker Desktop with Linux containers can use the defaults. On a native Linux
host, set the build user and socket group to match the host before building.
Use the same environment for subsequent Compose commands.

```sh
export BASIS_UID=$(id -u)
export BASIS_GID=$(id -g)
export BASIS_DOCKER_GID=$(stat -c %g /var/run/docker.sock)
```

For a different local socket, set `BASIS_DOCKER_SOCKET` to its absolute path
and use that path in the `stat` command. A remote TCP Docker context is outside
this Compose setup.

## Run tasks

```sh
docker compose build dev ops
docker compose run --rm dev
docker compose run --rm dev tool:test
docker compose run --rm dev shellcheck
docker compose run --rm dev site
docker compose run --rm -e SPARK_VERSION=4.1.4 ops plan
docker compose run --rm -e SPARK_VERSION=4.1.4 ops verify
docker compose run --rm -e FLINK_VERSION=2.4.0 ops audit
```

The entrypoint is `mise run`. Supply a task as the command or override
the entrypoint for an interactive shell with
`docker compose run --rm --entrypoint bash dev`. Rebuild both images after
changing tool pins in [mise.toml](../../mise.toml). For local development
only, `docker compose run --rm -p 127.0.0.1:1111:1111 dev site:serve -- --interface 0.0.0.0`
serves the checkout at <http://127.0.0.1:1111/>.

Use a single version filter per invocation. Compose does not automatically
forward your shell's version filters. Without a filter, tasks run against
the whole matrix. `docker compose run --rm ops site:refresh` builds, tests,
scans, checks image IDs and renders the complete site. Logs, build markers
and scan results are written to the checkout under `dist/`. Build outputs
and test summaries reflect the latest selection.

## GitHub Actions

Run Compose directly on a standard `ubuntu-24.04` runner. The `ops` service
talks to the runner's Docker daemon over the socket. No nested daemon or
privileged service is required. After checking out a trusted revision, a
single-release job can use the following Bash step.

```sh
BASIS_UID=$(id -u)
BASIS_GID=$(id -g)
BASIS_DOCKER_GID=$(stat -c %g /var/run/docker.sock)
export BASIS_UID BASIS_GID BASIS_DOCKER_GID
docker compose build ops
docker compose run --rm -T -e SPARK_VERSION=4.1.4 ops verify
docker compose run --rm -T -e SPARK_VERSION=4.1.4 ops audit
```

Check disk space before running both tasks. The scanners download databases
and the audit temporarily exports two Docker archives per release. Use
one release per job or a larger runner for the full matrix. Fresh hosted
runners have no previous local build or scan cache. The complete snapshot
task needs all tested images and reports on one engine. The
[site workflow](../../.github/workflows/pages.yml) uses native mise on the runner to reduce peak disk use and assembles the compact reports from each release before publishing.
