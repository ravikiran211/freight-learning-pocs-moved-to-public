package main

import (
	"golang-crud/config"
	"golang-crud/routes"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	// Initialize the database connection
	config.Connect()

	// Set up the router and register routes
	router := mux.NewRouter()
	routes.RegisterUserRoutes(router)
	log.Println("Server running on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", router))

}
