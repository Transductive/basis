+++
title = "Usage"
template = "page.html"
+++

Run Basis from a checkout with Docker Compose and a Linux container engine. The developer images include [mise](https://mise.jdx.dev/) and the project tools. Compose mounts your checkout at `/workspace`, so generated files stay in your working tree.

## Get started

<details>
<summary>Native Linux setup</summary>

Set the user and socket group before building. Docker Desktop users can skip this step.

```sh
BASIS_UID=$(id -u)
BASIS_GID=$(id -g)
BASIS_DOCKER_GID=$(stat -c %g /var/run/docker.sock)
export BASIS_UID BASIS_GID BASIS_DOCKER_GID
```

</details>

From the repository root, build the two developer images and list the available tasks.

```sh
docker compose build dev ops
docker compose run --rm dev
```

Use **dev** for Go tests, ShellCheck and the site. It has no Docker socket. Use **ops** to build, test, export and scan images on your Docker engine. Only run `ops` from a trusted checkout. [Docker socket access](https://docs.docker.com/engine/security/) gives the container control of the engine.

## Build one release

Pick an [image family](../) and version. Start with one release to limit downloads. These commands work in Bash and PowerShell.

```sh
docker compose run --rm -e SPARK_VERSION=4.1.4 ops build
docker run --rm basis/spark-jvm-python3:4.1.4 spark-submit --version
```

For Flink, use the same task with its own version selector.

```sh
docker compose run --rm -e FLINK_VERSION=2.4.0 ops build
docker run --rm basis/flink-jvm:2.4.0 flink --version
```

Both engines default to Java 17. Add `-e JAVA_VERSION=21` before the image name in `docker run` to switch. The plain version and `-wolfi` tags point to the same local build.

## Test and compare

`verify` runs smoke and cluster tests on both JREs and compares Trivy results with the pinned upstream image. `audit` inspects layers with Dive and checks advisories with OSV-Scanner.

```sh
docker compose run --rm -e SPARK_VERSION=4.1.4 ops verify
docker compose run --rm -e SPARK_VERSION=4.1.4 ops audit
```

Open `dist/verification.md` for the results. Full reports are under `dist/scan/` and `dist/audit/`. Use `ops scan` for Trivy alone. Leave both version filters unset to process every release. See [Method](../method/) for the rebuild policy and how we count findings.

## Extend an image

Copy a release’s `FROM` line into your Dockerfile. Add code and dependencies during the build. The runtime user has read-only access to the shared libraries.

```dockerfile
FROM basis/spark-jvm-python3:4.1.4
COPY --chmod=0644 job.py /opt/spark/job.py
CMD ["spark-submit", "/opt/spark/job.py"]
```

For a complete example, build the Spark base above and run the included Iceberg job. It writes a row to a local table and reads it back.

```sh
docker build -t local/spark-iceberg examples/spark-iceberg
docker run --rm --network=none local/spark-iceberg
```

For Flink, put your job in `usrlib`, shared JARs in `lib` and isolated plugins under `plugins`.

```dockerfile
FROM basis/flink-jvm:2.4.0
COPY --chmod=0644 job.jar /opt/flink/usrlib/job.jar
```

## Work on Basis

Use `dev` to check the runner, lint the scripts or render the saved scan reports.

```sh
docker compose run --rm dev tool:test
docker compose run --rm dev shellcheck
docker compose run --rm dev site
```

Preview the site at `http://127.0.0.1:1111/` with the following command.

```sh
docker compose run --rm -p 127.0.0.1:1111:1111 dev site:serve -- --interface 0.0.0.0
```

To regenerate the entire site from fresh builds and scans, run `docker compose run --rm ops site:refresh`. This can take several minutes and several GB of storage. It writes `site/public/` locally. Publishing is a separate step.
