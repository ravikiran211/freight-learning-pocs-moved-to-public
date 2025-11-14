# 📚 Spark on GKE Setup & Deployment

This guide outlines the steps for setting up **Workload Identity** for a Spark job on **Google Kubernetes Engine (GKE)**, configuring **Artifact Registry** for Docker image storage, and deploying a custom PySpark image.

## 🔑 Workload Identity Configuration

This section configures the link between your **Kubernetes Service Account (KSA)** and the **Google Cloud Service Account (GSA)** to allow the Spark job to access Google Cloud resources securely.

| Entity Type | Name/Identifier | Description |
| :--- | :--- | :--- |
| **KSA** Name | `spark-testing` | The Kubernetes Service Account for the Spark job. |
| **KSA** Namespace | `default` | The Kubernetes Namespace where the KSA lives. |
| **GSA** Email | `<gcp-project-id>-compute@developer.gserviceaccount.com` | The Google Service Account to be impersonated. |
| **GCP Project** ID | `<gcp-project-id>` | Your GCP Project ID. |

### 1. Link KSA to GSA

Annotate the Kubernetes Service Account with the GSA email.

```bash
kubectl annotate serviceaccount \
  spark-testing \
  iam.gke.io/gcp-service-account=<gcp-project-id>-compute@developer.gserviceaccount.com \
  -n default
```

### 2. Grant KSA Impersonation Role to GSA
Grant the GSA the roles/iam.workloadIdentityUser role, allowing the KSA to act as the GSA.

```bash
gcloud iam service-accounts add-iam-policy-binding \
  <gcp-project-id>-compute@developer.gserviceaccount.com \
  --member="serviceAccount:<gcp-project-id>.svc.id.goog[default/spark-testing]" \
  --role="roles/iam.workloadIdentityUser"
```

### 3. Grant Artifact Registry Reader Role (GSA)
Ensure the GSA can pull the Docker image from Artifact Registry by granting the necessary reader permission at the project level.

```bash
gcloud projects add-iam-policy-binding <gcp-project-id> \
  --member="serviceAccount:<gcp-project-id>-compute@developer.gserviceaccount.com" \
  --role="roles/artifactregistry.reader"
```

### 4. Configure RBAC for Pod Creation (KSA)
Grant the KSA the edit ClusterRole to allow it to create the driver and executor pods for the Spark job.

```bash
kubectl create rolebinding spark-testing-edit \
  --clusterrole=edit \
  --serviceaccount=default:spark-testing \
  --namespace=default
```

### 📦 Artifact Registry Setup & Docker Image
This section covers setting up your Docker repository and pushing the custom Spark image.

### 🧭 Step 1: Enable Artifact Registry (if not already)
```bash
gcloud services enable artifactregistry.googleapis.com
```

### 🧭 Step 2: Create a Docker repository
Create the Docker repository in the specified region.

```bash
gcloud artifacts repositories create docker-testing \
  --repository-format=docker \
  --location=asia-south1 \
  --description="Docker repo for Spark on GKE"
```

Check it exists:
```bash
gcloud artifacts repositories list
```

### 🧩 Step 3: Configure Docker Authentication
Configure Docker to use GKE credentials for authentication with Artifact Registry.

```bash
gcloud auth configure-docker asia-south1-docker.pkg.dev
```

Note: If Docker image pulling from gcr.io (Google Container Registry) fails, authenticate Docker with GCR as well:

```bash
gcloud auth configure-docker gcr.io
```

### 🧱 Step 4: Build and Push your Docker image

Build the image:

```bash
docker build -t asia-south1-docker.pkg.dev/<gcp-project-id>/docker-testing/pyspark-gke:latest .
```

Push to Artifact Registry:

```bash
docker push asia-south1-docker.pkg.dev/<gcp-project-id>/docker-testing/pyspark-gke:latest
```

To rebuild the docker image for linux platform:

```bash
docker buildx build \
  --platform linux/amd64 \
  -t asia-south1-docker.pkg.dev/<gcp-project-id>/docker-testing/pyspark-gke:latest \
  --push .
```

### ⚙️ Job Monitoring
Commands to check the status of your Spark job pods and view logs.

To get spark jobs (pods):

```bash
kubectl get pods -n default
```

To see logs (replace the pod name):

```bash
kubectl logs my-job-py-ac126a9a62fb43e7-driver -n default
```

### 📈 Spark History Server
For accessing the Spark History Server, you should check the local project directory specified below:

```bash
/Users/ravikiranvemparala/Desktop/projects/docker-files/spark-history-server
```