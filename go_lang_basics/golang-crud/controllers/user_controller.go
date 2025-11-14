package controllers

import (
	"encoding/json"
	"fmt"
	"golang-crud/config"
	"golang-crud/models"
	"net/http"
	"regexp"

	"reflect"

	"github.com/gorilla/mux"
)

func ValidateEmail(email string) bool {
	// Simple regex for email validation
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email) && email != ""
}

func ValidateName(name string) bool {
	// Name should only contain letters and spaces
	nameRegex := regexp.MustCompile(`^[A-Za-z\s]+$`)
	return nameRegex.MatchString(name) && name != ""
}

func CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	// parse request body to get user data
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// --- Basic validations ---
	if !(ValidateEmail(user.Email) && ValidateName(user.Name)) {
		http.Error(w, "Invalid name: only letters and spaces allowed", http.StatusBadRequest)
		return
	}

	// print user data to verify
	fmt.Printf("User Data: id: %v, name: %v, email: %v\n", user.ID, user.Name, user.Email)
	w.Write([]byte("collected user details!\n"))

	// insert user data into database
	db := config.GetDB()
	query := "INSERT INTO users (id, name, email) VALUES (?, ?, ?)"
	_, err := db.Exec(query, user.ID, user.Name, user.Email)
	if err != nil {
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "User created successfully"})
}

func GetUsersHandler(w http.ResponseWriter, r *http.Request) {
	// Get email parameter from URL
	email := mux.Vars(r)["email"]
	fmt.Printf("Fetching user with email: %s\n", email)

	// input validation
	if !ValidateEmail(email) {
		http.Error(w, "Invalid email format", http.StatusBadRequest)
		return
	}

	// Fetch user from database
	db := config.GetDB()
	var user models.User
	query := "SELECT id, name, email FROM users WHERE email = ?"
	err := db.QueryRow(query, email).Scan(&user.ID, &user.Name, &user.Email)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Send JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(user)
}

func UpdateUserHandler(w http.ResponseWriter, r *http.Request) {
	changes := mux.Vars(r)
	email := changes["email"]
	if !ValidateEmail(email) {
		http.Error(w, "Invalid email format", http.StatusBadRequest)
		return
	}

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Validate updates
	if len(updates) == 0 {
		http.Error(w, "No updates provided", http.StatusBadRequest)
		return
	}

	// check if provided fields are valid
	validKeys := make(map[string]bool)
	t := reflect.TypeOf(models.User{})
	for i := 0; i < t.NumField(); i++ {
		jsonTag := t.Field(i).Tag.Get("json")
		if jsonTag != "" {
			validKeys[jsonTag] = true
		}
	}

	// Check if all JSON keys are valid
	invalid_keys := []string{}
	for key := range updates {
		if !validKeys[key] {
			invalid_keys = append(invalid_keys, key)
		}
	}

	if len(invalid_keys) > 0 {
		http.Error(w, "Invalid fields: "+fmt.Sprint(invalid_keys), http.StatusBadRequest)
		return
	}

	if name, ok := updates["name"].(string); ok {
		if !ValidateName(name) {
			http.Error(w, "Invalid name format", http.StatusBadRequest)
			return
		}
	}

	if email, ok := updates["email"].(string); ok {
		if !ValidateEmail(email) {
			http.Error(w, "Invalid email format", http.StatusBadRequest)
			return
		}
	}

	// build the update query
	updateQuery := "UPDATE users SET "
	params := []interface{}{}
	i := 0
	for key, value := range updates {
		if i > 0 {
			updateQuery += ", "
		}
		updateQuery += fmt.Sprintf("%s = ?", key)
		params = append(params, value)
		i++
	}
	updateQuery += " WHERE email = ?"
	params = append(params, email)
	fmt.Printf("Update Query: %s\n", updateQuery)

	// execute the update
	db := config.GetDB()
	result, err := db.Exec(updateQuery, params...)
	if err != nil {
		http.Error(w, "Failed to update user", http.StatusInternalServerError)
		return
	}

	rowsAffected, err := result.RowsAffected()

	if err != nil || rowsAffected == 0 {
		http.Error(w, "User not found or no changes made", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "User updated successfully"})
}

func DeleteUserHandler(w http.ResponseWriter, r *http.Request) {
	// Get email parameter from URL
	email := mux.Vars(r)["email"]
	fmt.Printf("Deleting user with email: %s\n", email)

	// input validation
	if !ValidateEmail(email) {
		http.Error(w, "Invalid email format", http.StatusBadRequest)
		return
	}

	// Delete user from database
	db := config.GetDB()
	query := "DELETE FROM users WHERE email = ?"
	result, err := db.Exec(query, email)
	if err != nil {
		http.Error(w, "Failed to delete user", http.StatusInternalServerError)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil || rowsAffected == 0 {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Send JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "User deleted successfully"})
}
