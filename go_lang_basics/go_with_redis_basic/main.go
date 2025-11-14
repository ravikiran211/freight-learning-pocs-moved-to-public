package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
)

func main() {
	fmt.Println("Hello, Go with Redis!")

	// create a Redis client
	client := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // no password set
		DB:       0,  // use default DB
	})

	ping, err := client.Ping(context.Background()).Result()
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println("Redis Ping Response:", ping)

	type Person struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		Age        int    `json:"age"`
		Occupation string `json:"occupation"`
	}

	raviUUID := uuid.NewString()
	json_string, err := json.Marshal(Person{
		ID:         raviUUID,
		Name:       "Ravi",
		Age:        28,
		Occupation: "Data Engineer",
	})

	if err != nil {
		fmt.Println("Error in JSON Marshalling:", err.Error())
		return
	}

	// set a value in redis instance
	raviKey := fmt.Sprintf("person:%s", raviUUID)
	err = client.Set(context.Background(), raviKey, json_string, 0).Err()
	if err != nil {
		fmt.Printf("Error setting value: %s", err.Error())
		return
	}
	fmt.Println("Value set successfully")
	// get a value from redis instance
	val, err := client.Get(context.Background(), raviKey).Result()
	if err != nil {
		fmt.Printf("Error getting value: %s", err.Error())
		return
	}
	fmt.Println("Value retrieved from Redis:", val)
}
