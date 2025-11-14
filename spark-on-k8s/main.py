from pyspark.sql import SparkSession
from pyspark.sql.functions import col, rand, when, expr
import time


try:
    spark = SparkSession.builder.appName("scaling-test-pyspark").getOrCreate()

    print("Spark UI:", spark.sparkContext.uiWebUrl)

    # Generate synthetic data (~1 million rows)
    N = 1_000_000
    partitions = 200

    print(f"Creating {N:,} synthetic records...")
    df = (
        spark.range(0, N, 1, numPartitions=partitions)
        .withColumn("category", when((col("id") % 5 == 0), "A")
                    .when((col("id") % 5 == 1), "B")
                    .when((col("id") % 5 == 2), "C")
                    .when((col("id") % 5 == 3), "D")
                    .otherwise("E"))
        .withColumn("value", rand(seed=42) * 1000)
    )

    print("Schema:")
    df.printSchema()

    # Perform transformations to trigger shuffles
    print("Running heavy aggregations...")
    agg_df = (
        df.groupBy("category")
        .agg(expr("avg(value) as avg_value"),
            expr("max(value) as max_value"),
            expr("count(*) as count"))
    )

    print("Aggregation Results:")
    agg_df.show()

    # Write output to GCS (triggers actual job execution)
    output_path = "gs://pyspark-output-files/scaling_test_output"
    agg_df.coalesce(5).write.mode("overwrite").parquet(output_path)

    print("Job completed successfully!")
    print("Output written to:", output_path)
    time.sleep(600)  # Keep the driver alive for log access
except Exception as e:
    print(f"Pyspark job failed with following exception: {str(e)}")
    print(str(e))
    raise SystemExit(1)