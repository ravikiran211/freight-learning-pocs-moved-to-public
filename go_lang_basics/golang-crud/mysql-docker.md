```
version: "3.9"

services:
  mysql:
    image: mysql:8.0
    container_name: bookstore-db
    restart: always
    environment:
      MYSQL_ROOT_PASSWORD: password
      MYSQL_DATABASE: bookstore
    ports:
      - "3306:3306"
    volumes:
      - ./data:/var/lib/mysql
```
- store above file in docker-compose.yml

- ```docker compose up -d```
// This builds (if needed) and starts your MySQL container in detached mode (runs in the background).

- ```docker exec -it bookstore-db mysql -u root -p```
// This uses the MySQL client inside the container.
You’ll be prompted for the root password (password in this example).

- ```docker stop bookstore-db```
// Stops the container but keeps all its data and configuration.

- ```docker compose down```
// Stops and removes the container (and its network).
🧨 Be careful: this will delete the running container —
but not your database files if you used a named volume like ./data:/var/lib/mysql.
