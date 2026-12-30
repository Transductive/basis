"""Exercise Iceberg with a local Hadoop catalog and no external services."""
from pyspark.sql import SparkSession

spark = (
    SparkSession.builder.appName("basis-iceberg")
    .config("spark.ui.enabled", "false")
    .config("spark.sql.catalog.demo", "org.apache.iceberg.spark.SparkCatalog")
    .config("spark.sql.catalog.demo.type", "hadoop")
    .config("spark.sql.catalog.demo.warehouse", "file:///tmp/warehouse")
    .getOrCreate()
)
try:
    spark.sql("CREATE NAMESPACE IF NOT EXISTS demo.basis")
    spark.sql("CREATE OR REPLACE TABLE demo.basis.sample (id INT) USING iceberg")
    spark.sql("INSERT INTO demo.basis.sample VALUES (42)")
    rows = spark.sql("SELECT id FROM demo.basis.sample").collect()
    assert [row.id for row in rows] == [42], rows
    print("Iceberg round trip returned 42")
finally:
    spark.stop()
