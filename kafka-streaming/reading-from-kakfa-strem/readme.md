**Create a kafka topic**
```bash
kafka-topics --create --topic devices-data --bootstrap-server lo
calhost:9092
```

**OUTPUT**
```bash
Created topic devices-data.
```

**To publish events through console**
```bash
kafka-console-producer --topic devices-data --bootstrap-server localhost:9092
```

**OUTPUT**
```bash
>{"eventId": "aa90011f-3967-496c-b94b-a0c8de19a3d3", "eventOffset": 10003, "eventPublisher": "device", "customerId": "CI00108", "data": {"devices": [{"deviceId": "D004", "temperature": 16, "measure": "C", "status": "SUCCESS"}]}, "eventTime": "2023-01-05 11:13:53.643364"}
>{"eventId": "1450324a-c546-4175-a6d8-ee58822e1d41", "eventOffset": 10038, "eventPublisher": "device", "customerId": "CI00101", "data": {"devices": [{"deviceId": "D004", "temperature": 20, "measure": "C", "status": "SUCCESS"}, {"deviceId": "D004", "temperature": 1, "measure": "C", "status": "SUCCESS"}, {"deviceId": "D002", "temperature": 21, "measure": "C", "status": "SUCCESS"}]}, "eventTime": "2023-01-05 11:13:53.650313"}
```