FROM basis/flink-jvm:2.3.1 AS iceberg

ARG MAVEN=https://repo.maven.apache.org/maven2/org/apache

# Iceberg 1.12.0 for Flink 2.3.x
ADD --chmod=0644 --checksum=sha256:c79bbee8792b1115c321e4be99fab3fb36db0bf8fa2bba24b481e6da14416de3 \
    ${MAVEN}/iceberg/iceberg-flink-runtime-2.3/1.12.0/iceberg-flink-runtime-2.3-1.12.0.jar \
    /opt/flink/lib/

# Hadoop client for the example's Hadoop catalog
ADD --chmod=0644 --checksum=sha256:cc59446ec9ebaceae56fdb8d8c21477766dc5d426325642151c796bec5c4e6b7 \
    ${MAVEN}/hadoop/hadoop-client-api/3.5.0/hadoop-client-api-3.5.0.jar \
    /opt/flink/lib/
ADD --chmod=0644 --checksum=sha256:b7db3e60c5df1cd37c2995b3e0142e57487260706834e5325bbe0a5e683eedf1 \
    ${MAVEN}/hadoop/hadoop-client-runtime/3.5.0/hadoop-client-runtime-3.5.0.jar \
    /opt/flink/lib/

# Run an offline SQL round trip with the default target.
FROM iceberg AS demo
COPY --chmod=0644 demo.sql /opt/flink/usrlib/demo.sql
CMD ["sql-client.sh", "-f", "/opt/flink/usrlib/demo.sql"]
