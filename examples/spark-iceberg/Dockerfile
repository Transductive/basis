FROM basis/spark-jvm-python3:4.1.4
ADD --chmod=0644 --checksum=sha256:3123c3798af642dd537230923548e013ef41cc28b6626e5225808cf5670a0f82 \
    https://repo.maven.apache.org/maven2/org/apache/iceberg/iceberg-spark-runtime-4.1_2.13/1.12.0/iceberg-spark-runtime-4.1_2.13-1.12.0.jar \
    /opt/spark/jars/
COPY --chmod=0644 demo.py /opt/spark/demo.py
ENV SPARK_LOCAL_IP=127.0.0.1
CMD ["spark-submit", "--master", "local[2]", "/opt/spark/demo.py"]
