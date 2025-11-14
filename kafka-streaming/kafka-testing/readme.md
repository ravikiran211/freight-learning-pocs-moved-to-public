# 🐳 Kafka Cluster with Docker Compose

This guide walks you through setting up a Kafka cluster with 3 brokers using Docker Compose, and how to interact with it using the Kafka CLI.

## 🚀 Step 1: Start Kafka Cluster

1. Open Docker Desktop.
2. Open a terminal and navigate to the folder containing the `docker-compose.yaml` file.
3. Run the command:

   ```bash
   docker compose up
   ```

   This starts a Kafka cluster with:
   - 1 Zookeeper
   - 3 Kafka brokers

## 🔌 Step 2: Access Kafka Brokers

To enter a Kafka container:

1. Find the container ID with:

   ```bash
   docker ps
   ```

2. Use the container ID to access it:

   ```bash
   docker exec -it <container-id> /bin/bash
   ```

## 📁 Step 3: Kafka Topic Operations

### 🔍 List Existing Topics

```bash
kafka-topics --list --bootstrap-server localhost:29092
```

### ➕ Create a New Topic

```bash
kafka-topics --create --topic test-topic --bootstrap-server localhost:29092
```
**Example Output:**
```
Created topic test-topic
```

### 📄 Describe a Topic

```bash
kafka-topics --describe --topic test-topic --bootstrap-server localhost:29092
```
**Example output:**
```
Topic: test-topic       TopicId: cmiWGsOFTwC9rW-05svGWA PartitionCount: 1       ReplicationFactor: 1      Configs: 
        Topic: test-topic       Partition: 0    Leader: 2       Replicas: 2     Isr: 2
```

### ⚙️ Create a Topic with Partitions & Replication

```bash
kafka-topics --create --topic test-topic-1 --partitions 3 --replication-factor 2 --bootstrap-server localhost:29092
```
**Example Output:**
```
Created topic test-topic-1.
```

```bash
kafka-topics --describe --topic test-topic-1 --bootstrap-server localhost:29092
```

**Example Output:**
```
Topic: test-topic-1     TopicId: ks15eYSKRUqFetlyFzTsQw PartitionCount: 3       ReplicationFactor: 2      Configs: 
        Topic: test-topic-1     Partition: 0    Leader: 1       Replicas: 1,2   Isr: 1,2
        Topic: test-topic-1     Partition: 1    Leader: 2       Replicas: 2,3   Isr: 2,3
        Topic: test-topic-1     Partition: 2    Leader: 3       Replicas: 3,1   Isr: 3,1
```

## 📊 Step 4: View Offsets

To check current offsets for each partition:

```bash
kafka-get-offsets --topic test-topic-1 --bootstrap-server localhost:29092
```

**Example Output:**
```
test-topic-1:0:0
test-topic-1:1:0
test-topic-1:2:0
```

## 📨 Step 5: Produce Messages

```bash
kafka-console-producer --topic test-topic-1 --bootstrap-server localhost:29092
```

Example input:

```
> Hi
> this is 2nd msg
> kafka is awesome
```

## 📥 Step 6: Consume Messages

Open another terminal and enter the broker again:

```bash
docker exec -it <container-id> /bin/bash
```

Then run:

```bash
kafka-console-consumer --topic test-topic-1 --bootstrap-server localhost:29092 --offset earliest --partition 1
```

Example output:

```
Hi
this is 2nd msg
kafka is awesome
new trail
```

## 🎯 Step 7: Read From a Specific Offset

```bash
kafka-console-consumer --topic test-topic-1 --bootstrap-server localhost:29092 --partition 0 --offset 1
```

Example output:

```
apple
lion
```

^C to exit after consuming messages.
