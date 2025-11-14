package routes

import (
	"golang-crud/controllers"

	"github.com/gorilla/mux"
)

func RegisterUserRoutes(router *mux.Router) {
	router.HandleFunc("/user", controllers.CreateUserHandler).Methods("POST")
	router.HandleFunc("/user/{email}", controllers.GetUsersHandler).Methods("GET")
	router.HandleFunc("/user/{email}", controllers.UpdateUserHandler).Methods("PUT")
	router.HandleFunc("/user/{email}", controllers.DeleteUserHandler).Methods("DELETE")
}
