# Apache Spark on Wolfi

`basis/spark-jvm-python3:4.1.4` and `basis/spark-jvm-python3:4.1.4-wolfi`
select the same image. The [Dockerfile](wolfi.Dockerfile) copies the installed
Spark distribution, PySpark, Scala 2.13, JARs and startup scripts from the
Apache Java 21 image pinned in [Bake](../../docker-bake.hcl). Wolfi provides
Python 3.12, Bash, tini and headless OpenJDK 17 and 21.

## Run locally

From the repository root in Bash, run

```sh
SPARK_VERSION=4.1.4 mise run test
docker run --rm basis/spark-jvm-python3:4.1.4 spark-submit --version
docker run --rm -it basis/spark-jvm-python3:4.1.4 pyspark --master 'local[2]'
docker run --rm -e JAVA_VERSION=21 basis/spark-jvm-python3:4.1.4 python3 -c 'import pyspark; print(pyspark.__version__)'
```

PowerShell users can set `$env:SPARK_VERSION = '4.1.4'` before the task
and run `Remove-Item Env:SPARK_VERSION` afterward.

Java 17 is the default. Set `JAVA_VERSION=21` on the driver and workers to
switch. When using Docker exec, start a shell with `basis-java bash`.
The smoke suite exercises PySpark SQL and Python worker processes offline.
The cluster suite submits Spark's Python Pi example to a standalone master
and worker on a private Docker network. Both suites run on both JREs.

## Extend the image

```dockerfile
FROM basis/spark-jvm-python3:4.1.4
COPY --chmod=0644 job.py /opt/spark/job.py
CMD ["spark-submit", "/opt/spark/job.py"]
```

Root owns the Spark distribution. Add JARs under `/opt/spark/jars/` during
the build. The [Iceberg example](../../examples/spark-iceberg/README.md)
pins a compatible connector. Ship the same dependencies on every worker.

Spark runs as UID and GID 9999. Its home directory, temporary files, logs,
`/opt/spark/work` and `/opt/spark/work-dir` are writable. The image includes
Bash and the upstream CLI for diagnostics.
