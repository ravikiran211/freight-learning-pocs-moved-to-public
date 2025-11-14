FROM apache/spark:3.5.6-scala2.12-java17-python3-r-ubuntu
COPY main.py /app/my_job.py

COPY spark-3.5-bigquery-0.43.1.jar /opt/spark/jars/

COPY gcs-connector-hadoop3-latest.jar /opt/spark/jars/