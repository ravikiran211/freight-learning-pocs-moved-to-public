from airflow import DAG
from airflow.providers.google.cloud.operators.kubernetes_engine import GKEStartPodOperator
from datetime import datetime

with DAG(
    dag_id="spark_on_gke",
    start_date=datetime(2024, 1, 1),
    schedule_interval=None,
    catchup=False,
) as dag:

    spark_job = GKEStartPodOperator(
        task_id="spark_pi_job",
        project_id="<gcp-project-id>",
        location="asia-south1",
        cluster_name="autopilot-cluster-pyspark-testing",
        namespace="default",
        service_account_name="spark-testing",
        name="spark-pi-driver",
        image="asia-south1-docker.pkg.dev/<gcp-project-id>/docker-testing/pyspark-gke:latest",
        cmds=["/opt/spark/bin/spark-submit"],
        arguments=[
            "--master", "k8s://https://kubernetes.default.svc",
            "--deploy-mode", "cluster",
            "--conf", "spark.kubernetes.container.image=asia-south1-docker.pkg.dev/<gcp-project-id>/docker-testing/pyspark-gke:latest",
            "--conf", "spark.kubernetes.namespace=default",
            "--conf", "spark.kubernetes.authenticate.driver.serviceAccountName=spark-testing",
            
            # === Scaling and Performance ===
            "--conf", "spark.dynamicAllocation.enabled=true",
            "--conf", "spark.dynamicAllocation.minExecutors=2",
            "--conf", "spark.dynamicAllocation.maxExecutors=10",
            "--conf", "spark.dynamicAllocation.initialExecutors=2",

            "--conf", "spark.executor.memory=8g",
            "--conf", "spark.executor.memoryOverhead=2g",
            "--conf", "spark.executor.cores=2",
            "--conf", "spark.driver.memory=4g",
            "--conf", "spark.driver.memoryOverhead=2g",
            "--conf", "spark.driver.cores=2",
            "--conf", "spark.sql.shuffle.partitions=200",

            # === Enable event logging ===
            "--conf", "spark.eventLog.enabled=true",
            "--conf", "spark.eventLog.dir=gs://pyspark-history-logs/",
            "--conf", "spark.history.fs.logDirectory=gs://pyspark-history-logs/",
            "--conf", "spark.hadoop.google.cloud.auth.service.account.enable=true",
            "--conf", "spark.hadoop.google.cloud.auth.service.account.project.id=<gcp-project-id>",
            "--conf", "spark.hadoop.fs.gs.project.id=<gcp-project-id>",
            
            # === To access driver and executor logs after job completion ===
            "--conf", "spark.kubernetes.driver.log.dirs=gs://pyspark-driver-logs/",
            "--conf", "spark.kubernetes.executor.log.dirs=gs://pyspark-executor-logs/",
            
            # === Other configurations ===
            "--conf", "spark.kubernetes.submission.waitAppCompletion=true",
            "--conf", "spark.kubernetes.container.image.pullPolicy=Always",
            "--conf", "spark.kubernetes.executor.podNamePrefix=my-job-py-{{ ts_nodash | lower }}",
            "--conf", "spark.kubernetes.submit.waitAppCompletion=true",

            # === Job application file ===
            "local:///app/my_job.py"
        ],
        get_logs=True
    )
